package layered

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/gomermaidgo/internal/c4"
	"github.com/polestorm/gomermaidgo/internal/class"
	"github.com/polestorm/gomermaidgo/internal/er"
	"github.com/polestorm/gomermaidgo/internal/flowchart"
	"github.com/polestorm/gomermaidgo/internal/font"
	"github.com/polestorm/gomermaidgo/internal/graph"
	"github.com/polestorm/gomermaidgo/internal/requirement"
	"github.com/polestorm/gomermaidgo/internal/scene"
	"github.com/polestorm/gomermaidgo/internal/state"
	"github.com/polestorm/gomermaidgo/internal/usecase"
)

func parse(t *testing.T, path string) *graph.Graph {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var g *graph.Graph
	if strings.Contains(path, "/flowchart/") {
		g, err = flowchart.Parse(string(src))
	} else if strings.Contains(path, "/er/") {
		g, err = er.Parse(string(src))
	} else if strings.Contains(path, "/class/") {
		g, err = class.Parse(string(src))
	} else if strings.Contains(path, "/requirement/") {
		g, err = requirement.Parse(string(src))
	} else if strings.Contains(path, "/usecase/") {
		g, err = usecase.Parse(string(src))
	} else if strings.Contains(path, "/c4/") {
		g, err = c4.Parse(string(src))
	} else {
		g, err = state.Parse(string(src))
	}
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return g
}

// corpusScenes rozmieszcza każdy plik korpusu w czterech kierunkach.
func corpusScenes(t *testing.T) map[string]*scene.Scene {
	t.Helper()
	out := map[string]*scene.Scene{}
	for _, dir := range []string{"flowchart", "state", "er", "class", "requirement", "c4"} {
		files, _ := filepath.Glob("../../testdata/corpus/" + dir + "/*.mmd")
		if len(files) == 0 {
			t.Fatalf("no corpus files for %s", dir)
		}
		if dir == "er" {
			// Duży diagram z prawdziwej dokumentacji: jedyny, w którym działa limit szerokości warstwy.
			files = append(files, "testdata/er/wide-er.mmd")
		}
		for _, f := range files {
			for _, d := range []graph.Direction{graph.TopBottom, graph.BottomTop, graph.LeftRight, graph.RightLeft} {
				g := parse(t, f)
				g.Direction = d
				out[dir+"/"+filepath.Base(f)+" "+string(d)] = Layout(g, Options{Measure: font.ApproxTextWidth, FontSize: 16})
			}
			// LAY-036: układ zwarty spełnia te same reguły.
			for _, d := range []graph.Direction{graph.TopBottom, graph.LeftRight} {
				g := parse(t, f)
				g.Direction = d
				out[dir+"/"+filepath.Base(f)+" "+string(d)+" compact"] = Layout(g, Options{Measure: font.ApproxTextWidth, FontSize: 16, Compact: true})
			}
		}
	}
	return out
}

// corpusNames zwraca pliki korpusu jednego typu jako ścieżki względem katalogu korpusu.
func corpusNames(t *testing.T, dir string) []string {
	t.Helper()
	files, _ := filepath.Glob("../../testdata/corpus/" + dir + "/*.mmd")
	if len(files) == 0 {
		t.Fatalf("no corpus files for %s", dir)
	}
	for i, f := range files {
		files[i] = dir + "/" + filepath.Base(f)
	}
	return files
}

func overlap(a, b scene.Box) bool {
	const eps = 0.5
	return a.X0 < b.X1-eps && b.X0 < a.X1-eps && a.Y0 < b.Y1-eps && b.Y0 < a.Y1-eps
}

func inside(a, b scene.Box) bool {
	const eps = 0.5
	return a.X0 >= b.X0-eps && a.Y0 >= b.Y0-eps && a.X1 <= b.X1+eps && a.Y1 <= b.Y1+eps
}

func byRole(sc *scene.Scene, roles ...string) []scene.Item {
	var out []scene.Item
	for _, it := range sc.Items {
		for _, r := range roles {
			if it.Role == r {
				out = append(out, it)
			}
		}
	}
	return out
}

// REQ: FLOW-013 STATE-011
// Kształty węzłów i notatek nie nachodzą na siebie w żadnym kierunku układu.
func TestNodesDoNotOverlap(t *testing.T) {
	for name, sc := range corpusScenes(t) {
		nodes := byRole(sc, "node", "note")
		for i := range nodes {
			for j := i + 1; j < len(nodes); j++ {
				if overlap(nodes[i].Bounds(), nodes[j].Bounds()) {
					t.Errorf("%s: two node shapes overlap: %+v and %+v", name, nodes[i].Bounds(), nodes[j].Bounds())
				}
			}
		}
	}
}

// REQ: FLOW-013 STATE-011
// Ramki podgrafów są rozłączne albo zagnieżdżone, a każdy węzeł leży w ramce w całości albo poza nią.
func TestClustersAreNestedOrDisjoint(t *testing.T) {
	for name, sc := range corpusScenes(t) {
		clusters := byRole(sc, "cluster")
		for i := range clusters {
			a := clusters[i].Bounds()
			for j := i + 1; j < len(clusters); j++ {
				b := clusters[j].Bounds()
				if overlap(a, b) && !inside(a, b) && !inside(b, a) {
					t.Errorf("%s: cluster frames intersect", name)
				}
			}
			for _, n := range byRole(sc, "node", "note") {
				if b := n.Bounds(); overlap(a, b) && !inside(b, a) {
					t.Errorf("%s: a node crosses a cluster frame", name)
				}
			}
			for _, title := range byRole(sc, "cluster-title") {
				if b := title.Bounds(); overlap(a, b) && !inside(b, a) {
					t.Errorf("%s: cluster title %q crosses a cluster frame", name, title.Text)
				}
			}
		}
	}
}

// REQ: FLOW-013 STATE-011
// Etykiety krawędzi nie nachodzą na węzły ani na siebie, a etykieta węzła mieści się w polu węzła.
func TestLabelsDoNotCollide(t *testing.T) {
	for name, sc := range corpusScenes(t) {
		labels := byRole(sc, "edge-label-background")
		nodes := byRole(sc, "node", "note")
		for i, lb := range labels {
			for _, n := range nodes {
				if overlap(lb.Bounds(), n.Bounds()) {
					t.Errorf("%s: an edge label overlaps a node", name)
				}
			}
			for j := i + 1; j < len(labels); j++ {
				if overlap(lb.Bounds(), labels[j].Bounds()) {
					t.Errorf("%s: two edge labels overlap", name)
				}
			}
		}
		for _, text := range byRole(sc, "node-label", "note-label") {
			held := false
			for _, n := range nodes {
				if inside(text.Bounds(), n.Bounds()) {
					held = true
					break
				}
			}
			if !held {
				t.Errorf("%s: node label %q is not inside any node shape", name, text.Text)
			}
		}
	}
}

// cubic zwraca punkt krzywej Béziera trzeciego stopnia.
func cubic(a, c1, c2, b scene.Point, t float64) scene.Point {
	u := 1 - t
	return scene.Point{
		X: u*u*u*a.X + 3*u*u*t*c1.X + 3*u*t*t*c2.X + t*t*t*b.X,
		Y: u*u*u*a.Y + 3*u*u*t*c1.Y + 3*u*t*t*c2.Y + t*t*t*b.Y,
	}
}

// REQ: FLOW-014
// Żadna krawędź nie przechodzi przez węzeł inny niż jej własne końce.
func TestEdgesDoNotCrossNodes(t *testing.T) {
	near := func(p scene.Point, b scene.Box) bool {
		const reach = 14 // koniec krawędzi bywa skrócony o grot
		return p.X >= b.X0-reach && p.X <= b.X1+reach && p.Y >= b.Y0-reach && p.Y <= b.Y1+reach
	}
	for name, sc := range corpusScenes(t) {
		nodes := byRole(sc, "node", "note")
		for _, e := range byRole(sc, "edge") {
			var samples []scene.Point
			at := e.Segments[0].To
			for _, sg := range e.Segments[1:] {
				for k := 1; k <= 24; k++ {
					f := float64(k) / 24
					if sg.Cmd == 'C' {
						samples = append(samples, cubic(at, sg.C1, sg.C2, sg.To, f))
					} else {
						samples = append(samples, scene.Point{X: at.X + (sg.To.X-at.X)*f, Y: at.Y + (sg.To.Y-at.Y)*f})
					}
				}
				at = sg.To
			}
			first, last := e.Segments[0].To, at
			for _, n := range nodes {
				b := n.Bounds()
				if near(first, b) || near(last, b) {
					continue
				}
				for _, p := range samples {
					if p.X > b.X0+2 && p.X < b.X1-2 && p.Y > b.Y0+2 && p.Y < b.Y1-2 {
						t.Errorf("%s: an edge passes through a node at (%.0f, %.0f)", name, p.X, p.Y)
						break
					}
				}
			}
		}
	}
}

// REQ: FLOW-013
// Każda krawędź ze źródła, poza niewidocznymi, ma dokładnie jedną ścieżkę na rysunku.
func TestEveryEdgeIsDrawn(t *testing.T) {
	files, _ := filepath.Glob("../../testdata/corpus/flowchart/*.mmd")
	for _, f := range files {
		g := parse(t, f)
		want := 0
		for _, e := range g.Edges {
			if e.Style != graph.Invisible {
				want++
			}
		}
		sc := Layout(g, Options{Measure: font.ApproxTextWidth, FontSize: 16})
		if got := len(byRole(sc, "edge")); got != want {
			t.Errorf("%s: %d edge paths, want %d", f, got, want)
		}
	}
}

// REQ: FLOW-013
// Pętla własna, krawędzie wielokrotne i cykl nie psują układu.
func TestLoopsAndCycles(t *testing.T) {
	g, err := flowchart.Parse("flowchart TD\nA --> A\nA -->|raz| B\nA -->|dwa| B\nB --> C\nC --> A\nC -->|sam do siebie| C")
	if err != nil {
		t.Fatal(err)
	}
	sc := Layout(g, Options{Measure: font.ApproxTextWidth, FontSize: 16})
	if got := len(byRole(sc, "edge")); got != 6 {
		t.Errorf("%d edge paths, want 6", got)
	}
	nodes := byRole(sc, "node")
	for i := range nodes {
		for j := i + 1; j < len(nodes); j++ {
			if overlap(nodes[i].Bounds(), nodes[j].Bounds()) {
				t.Error("nodes overlap")
			}
		}
	}
}

// REQ: FLOW-011
// Graf na granicy limitów rozmieszcza się w rozsądnym czasie.
func TestLargeGraphFinishes(t *testing.T) {
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for i := 0; i < graph.MaxNodes-1; i++ {
		fmt.Fprintf(&b, "n%d --> n%d\n", i, i+1)
		if i%3 == 0 && i+7 < graph.MaxNodes {
			fmt.Fprintf(&b, "n%d -->|skok| n%d\n", i, i+7)
		}
	}
	g, err := flowchart.Parse(b.String())
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	Layout(g, Options{Measure: font.ApproxTextWidth, FontSize: 16})
	if d := time.Since(start); d > 20*time.Second {
		t.Errorf("layout of %d nodes took %s", len(g.Nodes), d)
	}
}

// REQ: FLOW-020
func TestNetworkSimplex(t *testing.T) {
	// Łańcuch a→b→c→d oraz s→t→d: najdłuższa ścieżka stawia s i t na górze i zostawia krawędź
	// t→d o długości 2; najkrótsza suma długości ma t tuż nad d.
	edges := [][3]int{{0, 1, 1}, {1, 2, 1}, {2, 3, 1}, {4, 5, 1}, {5, 3, 1}}
	rank := []int{0, 1, 2, 3, 0, 1}
	networkSimplex(6, edges, rank)
	total := 0
	for _, e := range edges {
		length := rank[e[1]] - rank[e[0]]
		if length < e[2] {
			t.Fatalf("edge %v is shorter than its minimum: ranks %v", e, rank)
		}
		total += length
	}
	if total != 5 || rank[0] != 0 {
		t.Errorf("total length %d (want 5), ranks %v", total, rank)
	}
	// Dwie części niepołączone: każda zaczyna od zera; długości minimalne większe niż 1 zostają.
	edges = [][3]int{{0, 1, 2}, {2, 3, 1}, {3, 4, 1}, {2, 4, 1}}
	rank = []int{0, 2, 0, 1, 2}
	networkSimplex(5, edges, rank)
	if rank[0] != 0 || rank[1] != 2 || rank[2] != 0 || rank[4] != 2 {
		t.Errorf("ranks %v", rank)
	}
}

// Ten sam plik daje zawsze ten sam rysunek: rozpychanie sąsiadów przy wyrównaniu środkowej gałęzi
// zależało od kolejności przeglądania mapy i co kilka uruchomień dawało inny układ (wejście z fuzzingu
// z kampanii na 612bd90, sprawdzanej przebiegami starego i nowego kodu na pamięci podręcznej fuzzera).
func TestLayoutIsDeterministic(t *testing.T) {
	src := "flowchart\nA-.-0--x1\nA-.-0\nA--2--xAc&1&A~~~1"
	var first []byte
	for i := 0; i < 30; i++ {
		g, err := flowchart.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		got := Layout(g, Options{Measure: font.ApproxTextWidth, FontSize: 16}).SVG()
		if i == 0 {
			first = got
		} else if !bytes.Equal(got, first) {
			t.Fatalf("render %d differs from the first", i)
		}
	}
}
