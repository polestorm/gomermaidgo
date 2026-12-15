package layered_test

import (
	"testing"

	"github.com/polestorm/gomermaidgo/internal/er"
	"github.com/polestorm/gomermaidgo/internal/flowchart"
	"github.com/polestorm/gomermaidgo/internal/graph"
	"github.com/polestorm/gomermaidgo/internal/layered"
	"github.com/polestorm/gomermaidgo/internal/scene"
)

// Podpisy kilku pętli własnych jednego pola nie nachodzą na siebie ani na pole.
//
// REQ: LAY-034
func TestSelfLoopLabels(t *testing.T) {
	sources := map[string]func(string) (*graph.Graph, error){
		"flowchart TD\nA -->|x| A\nA -->|yy| A\nA -->|dwie<br>linie| A\nA --> A\nA --> B": flowchart.Parse,
		"flowchart LR\nA -->|x| A\nA -->|yy| A\nA -->|dwie<br>linie| A\nA --> B":          flowchart.Parse,
		"erDiagram\nA ||--o{ A : x\nA ||--o{ A : y\nA }o--o{ A : z\nA ||--o{ B : ma":      er.Parse,
		"erDiagram\nA ||--o{ A : x\nA ||--o{ A : y\nA {\n int id PK\n}\nA ||--o{ B : ma":  er.Parse,
		"flowchart TD\nA[Jeden wiersz] -->|pierwsza| A\nA -->|druga| A\nA -->|trzecia| A": flowchart.Parse,
	}
	for src, parse := range sources {
		g, err := parse(src)
		if err != nil {
			t.Fatal(err)
		}
		sc := layered.Layout(g, layered.Options{Measure: func(s string, size float64) float64 { return float64(len([]rune(s))) * size * 0.55 }, FontSize: 16})
		var labels []scene.Box
		var node scene.Box
		for _, it := range sc.Items {
			switch {
			case it.Role == "edge-label":
				labels = append(labels, it.Bounds())
			case it.Role == "node" && node == (scene.Box{}):
				node = it.Bounds()
			}
		}
		for i, a := range labels {
			if overlap(a, node) {
				t.Errorf("%q: label %d overlaps the node", src, i)
			}
			for _, b := range labels[i+1:] {
				if overlap(a, b) {
					t.Errorf("%q: loop labels overlap: %v and %v", src, a, b)
				}
			}
		}
	}
}

func overlap(a, b scene.Box) bool {
	return a.X0 < b.X1 && b.X0 < a.X1 && a.Y0 < b.Y1 && b.Y0 < a.Y1
}
