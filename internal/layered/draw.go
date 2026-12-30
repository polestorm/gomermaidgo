package layered

import (
	"cmp"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/polestorm/gomermaidgo/internal/graph"
	"github.com/polestorm/gomermaidgo/internal/scene"
)

// Kolory rysunku. Wygląd jest stały i własny; nie naśladuje motywów Mermaid.
const (
	colorText       = "#1b1f24"
	colorLine       = "#3b4754"
	colorNodeFill   = "#eef2f7"
	colorNodeStroke = "#55657a"
	colorNoteFill   = "#fff6c2"
	colorNoteStroke = "#b59a1b"
	colorFrame      = "#8a94a3"
	colorSolid      = "#3b4754"
	colorRegion     = "#f1f4f8"
)

const shapeNote graph.Shape = "note"

func (l *layouter) wrapLimit(shape graph.Shape) float64 {
	limit := l.u(l.baseWrap())
	if shape == graph.Rhombus || shape == graph.Circle || shape == graph.DoubleCircle {
		limit = l.u(l.baseWrap() * 0.75)
	}
	return limit * l.narrow()
}

// narrow zwraca mnożnik szerokości pól przy dopasowaniu do strony (1, gdy go nie ma).
func (l *layouter) narrow() float64 {
	if l.fit <= 0 {
		return 1
	}
	return l.fit
}

// nodeSize zwraca rzeczywisty rozmiar kształtu mieszczącego podany tekst.
func (l *layouter) nodeSize(shape graph.Shape, text []string) (w, h float64) {
	tw, th := l.textSize(text)
	// Pole jest wyraźnie większe od tekstu: napis ma wokół siebie powietrze, a pola o różnej
	// długości tekstu nie różnią się tak mocno szerokością.
	// Pola są płaskie: szerokość co najmniej trzykrotnie większa od wysokości pola z jedną linią
	// tekstu, więc krótkie napisy dają pola tej samej szerokości i schemat wygląda równo.
	padX, padY := l.u(28), l.u(12)
	minW := l.u(140)
	if f := l.narrow(); f < 1 {
		// Dopasowanie do strony: mniejsze marginesy i najmniejsza szerokość, żeby pola mogły się zwęzić.
		padX, minW = l.u(28)*math.Max(f, 0.5), l.u(140)*math.Max(f, 0.4)
	}
	w, h = math.Max(tw+2*padX, minW), math.Max(th+2*padY, l.u(44))
	switch shape {
	case graph.Stadium:
		w += h / 2
	case graph.Subroutine:
		w += l.u(16)
	case graph.Cylinder:
		h += l.u(14)
	case graph.Document, graph.LinedDocument:
		h += l.u(10) // miejsce na falę dolnego boku
		if shape == graph.LinedDocument {
			w += l.u(10)
		}
	case graph.Collapsed:
		h += l.u(22) // kreska i trzy kropki pod tytułem
	case graph.UseCase:
		// Elipsa opisana na prostokącie tekstu z marginesem: półosie √2 razy większe.
		w, h = math.Max(math.Sqrt2*(tw+l.u(20)), l.u(120)), math.Max(math.Sqrt2*(th+l.u(8)), l.u(52))
	case graph.Actor:
		w, h = math.Max(tw+l.u(8), l.u(48)), l.u(50)+th+l.u(4)
	case graph.Circle, graph.DoubleCircle:
		d := math.Max(math.Hypot(tw, th)+l.u(16), l.u(44))
		if shape == graph.DoubleCircle {
			d += l.u(10)
		}
		w, h = d, d
	case graph.Rhombus:
		// Romb o szerokości s·tw i wysokości t·th mieści tekst, gdy 1/s + 1/t = 1;
		// s = 1 + √(th/tw) daje najmniejszą sumę szerokości i wysokości.
		tw, th = math.Max(tw, l.u(20))+l.u(12), th+l.u(8)
		s := 1 + math.Sqrt(th/tw)
		w, h = tw*s, th*s/(s-1)
	case graph.Hexagon, graph.LoopLimit:
		w += h / 2
	case graph.Parallelogram, graph.ParallelogramAlt, graph.Trapezoid, graph.TrapezoidAlt:
		w += 2 * h / 3
	case graph.Asymmetric:
		w += h / 4
	case graph.StateStart:
		return l.u(16), l.u(16)
	case graph.StateEnd:
		return l.u(20), l.u(20)
	case graph.Choice:
		return l.u(30), l.u(30)
	case graph.Fork, graph.Join:
		// Belka leży w poprzek kierunku diagramu.
		if l.vertical {
			return l.u(72), l.u(8)
		}
		return l.u(8), l.u(72)
	case shapeNote:
		return tw + 2*l.u(10), th + 2*l.u(8)
	}
	return math.Round(w), math.Round(h)
}

// textBlock rysuje linie tekstu wyśrodkowane w punkcie (cx, cy).
func (l *layouter) textBlock(lines []string, cx, cy float64, role string) {
	top := cy - float64(len(lines))*l.lh/2
	for k, s := range lines {
		if s == "" {
			continue
		}
		y := top + float64(k)*l.lh + l.lh/2 + 0.35*l.fs
		if graph.HasMarks(s) {
			// Linia z wyróżnieniami: fragmenty w różnych stylach stoją jeden za drugim.
			segs := graph.Segments(s)
			if len(segs) == 1 {
				// One style for the whole line: anchored in the middle, so that a viewer that draws
				// the style narrower or wider than measured keeps the text centred.
				r := segs[0]
				l.sc.Add(scene.Item{Kind: scene.Text, Layer: scene.LayerLabel, Role: role, X: cx, Y: y, W: l.runWidth(r), H: l.lh,
					Text: strings.TrimSpace(r.Text), Anchor: "middle", Bold: r.Bold, Italic: r.Italic, Fill: colorText})
				continue
			}
			x := cx - l.width(s)/2
			for _, r := range segs {
				w := l.runWidth(r)
				l.sc.Add(scene.Item{Kind: scene.Text, Layer: scene.LayerLabel, Role: role, X: x, Y: y, W: w, H: l.lh,
					Text: strings.TrimRight(r.Text, " \t"), Anchor: "start", Bold: r.Bold, Italic: r.Italic, Fill: colorText})
				x += w
			}
			continue
		}
		l.sc.Add(scene.Item{Kind: scene.Text, Layer: scene.LayerLabel, Role: role, X: cx,
			Y: y, W: l.width(s), H: l.lh, Text: s, Anchor: "middle", Fill: colorText})
	}
}

// rect zwraca rzeczywisty prostokąt pola o środku (x, y) i rozmiarze (w, h) w osiach umownych.
func (l *layouter) rect(x, y, w, h float64) (cx, cy, rw, rh float64) {
	p := l.point(x, y)
	rw, rh = l.abstract(w, h)
	return p.X, p.Y, rw, rh
}

func (l *layouter) draw() {
	l.rooms, l.roomOf = nil, nil // położenia mogły się zmienić od poprzedniego rysowania
	l.spreadPorts()
	if l.lanes != nil {
		l.drawLanes()
	}
	l.prepareRoutes()
	l.drawLevel(l.levels[""])
}

// portRange zwraca szerokość odcinka krawędzi pola, na którym wolno zaczepiać krawędzie.
// Kształty zbiegające się w wierzchołek mają jeden punkt zaczepienia.
func (l *layouter) portRange(it *item) float64 {
	w := it.nodeW()
	if it.kind == kindCluster {
		return w - 2*l.u(20)
	}
	switch it.node.Shape {
	case graph.Rhombus, graph.Choice:
		// Krawędzie wychodzą z boków przy wierzchołku, każda w swoim miejscu: widać, która
		// odpowiedź dokąd prowadzi.
		return w * 0.45
	case graph.Circle, graph.DoubleCircle, graph.UseCase:
		return w * 0.5
	case graph.Actor:
		return l.u(24)
	case graph.StateStart, graph.StateEnd:
		return 0
	case graph.Stadium:
		return w - it.h
	case graph.Hexagon, graph.LoopLimit:
		return w - it.h/2 - 2*l.u(6)
	case graph.Parallelogram, graph.ParallelogramAlt, graph.Trapezoid, graph.TrapezoidAlt:
		return w - 2*it.h/3 - 2*l.u(6)
	}
	return w - 2*l.u(8)
}

// spreadPorts rozsuwa punkty zaczepienia krawędzi wychodzących z jednego boku pola, w kolejności
// położenia ich drugich końców, żeby krawędzie nie zaczynały się w jednym punkcie i nie krzyżowały
// tuż przy polu.
func (l *layouter) spreadPorts() {
	type end struct {
		e     *ledge
		upper bool    // koniec przy dolnym boku górnego pola
		key   float64 // położenie następnego punktu krawędzi
	}
	l.sideBypasses()
	bottom, top := map[*item][]end{}, map[*item][]end{}
	var order []*item
	seen := map[*item]bool{}
	note := func(it *item) {
		if !seen[it] {
			seen[it] = true
			order = append(order, it)
		}
	}
	for _, s := range append([]string{""}, l.subgraphIDs()...) {
		for _, e := range l.levels[s].edges {
			if e.e.Style == graph.Invisible || e.flat {
				continue
			}
			next, prev := e.v.nodeX(), e.u.nodeX()
			// Koniec w podgrafie: liczy się punkt na jego ramce, nie środek ramki.
			if e.lowerCont != nil {
				next = e.lowerCont.u.x
			}
			if e.upperCont != nil {
				prev = e.upperCont.v.x
			}
			if len(e.chain) > 0 {
				next, prev = e.chain[0].x, e.chain[len(e.chain)-1].x
			}
			// Koniec prowadzony dalej we wnętrzu podgrafu albo leżący na ramce nie zaczepia się o pole.
			if e.upperCont == nil && e.u.kind != kindPort && e.sideEntry == 0 {
				bottom[e.u] = append(bottom[e.u], end{e, true, next})
				note(e.u)
			}
			if e.lowerCont == nil && e.v.kind != kindPort && e.sideEntry == 0 {
				top[e.v] = append(top[e.v], end{e, false, prev})
				note(e.v)
			}
		}
	}
	// straighten przesuwa punkt zaczepienia w oś następnego punktu krawędzi, jeśli ten leży
	// w zasięgu boku pola: krawędź biegnie wtedy prosto, bez drobnego uskoku. Kolejność punktów
	// na boku i odstęp między nimi zostają zachowane.
	straighten := func(it *item, ends []end) {
		usable := l.portRange(it)
		if usable <= 0 {
			return
		}
		get := func(en end) float64 {
			if en.upper {
				return en.e.upperPort
			}
			return en.e.lowerPort
		}
		for i, en := range ends {
			var target float64
			switch {
			case len(en.e.chain) > 0 && en.upper:
				target = en.e.chain[0].x
			case len(en.e.chain) > 0:
				target = en.e.chain[len(en.e.chain)-1].x
			case en.upper && en.e.lowerCont != nil:
				target = en.e.lowerCont.u.x
			case !en.upper && en.e.upperCont != nil:
				target = en.e.upperCont.v.x
			case en.upper && en.e.v.kind == kindPort:
				target = en.e.v.x
			case !en.upper && en.e.u.kind == kindPort:
				target = en.e.u.x
			case en.upper && en.e.lowerCont == nil && en.e.v.kind == kindNode:
				target = en.e.v.nodeX() + en.e.lowerPort
			case !en.upper && en.e.upperCont == nil && en.e.u.kind == kindNode:
				target = en.e.u.nodeX() + en.e.upperPort
			default:
				continue
			}
			off := target - it.nodeX()
			if math.Abs(off) > usable/2 {
				continue
			}
			// Jedyna krawędź wchodząca do pola od góry trafia w środek jego boku. Przesunięcie zostaje
			// tylko wtedy, gdy jest drobne: krawędź biegnie wtedy prosto, a uskok byłby gorszy niż
			// zaczepienie odrobinę obok środka.
			// Wyjątek: krawędzie z belki rozwidlenia albo złączenia biegną z niej pionowo, jak w UML.
			if !en.upper && len(ends) == 1 && it.kind == kindNode && math.Abs(off) >= l.u(12) && !bar(en.e.u) {
				continue
			}
			// Jedyna krawędź wychodząca z boku pola też zostaje w środku boku, jeśli przesunięcie
			// i tak nie wyprostuje jej do końca: uskok będzie dalej, a krawędź nie zacznie się z brzegu.
			if en.upper && len(ends) == 1 && it.kind == kindNode && math.Abs(off) > l.u(4) && !bar(en.e.u) && !bar(en.e.v) &&
				len(en.e.chain) > 0 && !l.straightThrough(en.e, target) {
				continue
			}
			set := func(en end, v float64) {
				if en.upper {
					en.e.upperPort = v
				} else {
					en.e.lowerPort = v
				}
			}
			// Punkty gęsto obok siebie (np. przy aktorze): przy drobnej różnicy cała grupa układa się
			// na nowo wokół prostowanej krawędzi.
			if d := off - get(en); len(ends) > 1 && math.Abs(d) <= l.u(6) &&
				((i > 0 && off < get(ends[i-1])+l.u(10)) || (i+1 < len(ends) && off > get(ends[i+1])-l.u(10))) {
				// Odstęp zostaje, a gdy grupa nie mieści się w zasięgu boku, zmniejsza się, nie mniej
				// niż do u(4).
				k := float64(len(ends))
				step := (get(ends[len(ends)-1]) - get(ends[0])) / (k - 1)
				if i > 0 {
					step = math.Min(step, (off+usable/2)/float64(i))
				}
				if i+1 < len(ends) {
					step = math.Min(step, (usable/2-off)/float64(len(ends)-1-i))
				}
				if step >= l.u(4) {
					for j, o := range ends {
						set(o, off+float64(j-i)*step)
					}
					continue
				}
			}
			// Sąsiedni punkt, który stoi na drodze, odsuwa się, jeśli ma dokąd; inaczej uskok zostaje.
			if i > 0 && off < get(ends[i-1])+l.u(10) {
				if i > 1 || off-l.u(14) < -usable/2 {
					continue
				}
				set(ends[i-1], off-l.u(14))
			}
			if i+1 < len(ends) && off > get(ends[i+1])-l.u(10) {
				if i+2 < len(ends) || off+l.u(14) > usable/2 {
					continue
				}
				set(ends[i+1], off+l.u(14))
			}
			set(en, off)
		}
	}
	assign := func(it *item, ends []end) {
		k := len(ends)
		if k < 2 {
			return
		}
		usable := l.portRange(it)
		if usable <= 0 {
			return
		}
		sort.SliceStable(ends, func(a, b int) bool { return ends[a].key < ends[b].key })
		step := math.Min(l.u(40), usable/float64(k))
		for i, en := range ends {
			off := (float64(i) - float64(k-1)/2) * step
			if en.upper {
				en.e.upperPort = off
			} else {
				en.e.lowerPort = off
			}
		}
	}
	// Romb decyzji: gdy jedna gałąź biegnie prosto w dół, pozostałe wychodzą z bocznych wierzchołków,
	// jak w klasycznym schemacie blokowym: główny przebieg idzie osią, odgałęzienie w bok.
	if !l.o.CurvedEdges {
		for _, it := range order {
			bottom[it] = sideExitsOf(l, it, bottom[it], func(en end) (*ledge, float64) { return en.e, en.key })
		}
	}
	for _, it := range order {
		assign(it, bottom[it])
		assign(it, top[it])
	}
	// Dwa przebiegi: przy krawędzi bez punktów pośrednich jeden koniec ustawia się względem drugiego.
	for pass := 0; pass < 2; pass++ {
		for _, it := range order {
			straighten(it, bottom[it])
			straighten(it, top[it])
		}
	}
}

// sideExitsOf wybiera spośród krawędzi wychodzących z dolnego boku rombu te, które wyjdą z bocznych
// wierzchołków, oznacza je i zwraca pozostałe. Warunki: jedna z krawędzi biegnie prosto w osi pola;
// krawędź boczna skręca poza obrysem pola; w rzędzie pola nic nie stoi na jej drodze; z każdego
// wierzchołka wychodzi najwyżej jedna krawędź.
func sideExitsOf[E any](l *layouter, it *item, ends []E, of func(E) (*ledge, float64)) []E {
	if it.kind != kindNode || (it.node.Shape != graph.Rhombus && it.node.Shape != graph.Choice) || len(ends) < 2 {
		return ends
	}
	axis := it.nodeX()
	straight := false
	for _, en := range ends {
		if _, key := of(en); math.Abs(key-axis) < l.u(3) {
			straight = true
		}
	}
	if !straight {
		return ends
	}
	var row []*item
	first, _ := of(ends[0])
	for _, r := range first.lv.ranks {
		for _, o := range r {
			if o == it {
				row = r
			}
		}
	}
	half := it.nodeW() / 2
	used := map[float64]bool{}
	kept := ends[:0:0]
	for _, en := range ends {
		e, key := of(en)
		side := 1.0
		if key < axis {
			side = -1
		}
		free := !e.rev && (e.e.StartHead == graph.NoHead || e.e.StartHead == "") && !used[side] &&
			math.Abs(key-axis) > half+l.u(16)
		if free {
			lo, hi := math.Min(key, axis+side*half)-l.u(12), math.Max(key, axis+side*half)+l.u(12)
			for _, o := range row {
				if o != it && o.x+o.w/2 > lo && o.x-o.w/2 < hi {
					free = false
				}
			}
		}
		if !free {
			kept = append(kept, en)
			continue
		}
		used[side] = true
		e.sideExit = side
	}
	return kept
}

// sideBypasses (LAY-032) wybiera krawędzie, które obchodzą pola bokiem: długa krawędź, której punkty
// pośrednie stoją w jednej osi poza bokami obu jej pól, po tej samej stronie, wychodzi z boku pola
// górnego, biegnie prosto wzdłuż osi warstw i wchodzi w bok pola dolnego. Ma wtedy dwa załamania
// zamiast czterech (w dół, w bok, w dół, w bok, w dół). Oś odsuwa się od boków pól tak, żeby przed
// grotem został kawałek prostej, jeśli punkty pośrednie mają tam miejsce w swoich warstwach i torze.
// Warunki: krawędź bez etykiet, bez zakończenia na początku, między dwoma polami jednego poziomu;
// w rzędach obu pól nic nie stoi między bokiem pola a osią; bok jest wolny (bez krawędzi w poprzek,
// pętli własnej ani innego obejścia).
func (l *layouter) sideBypasses() {
	if l.o.CurvedEdges {
		return
	}
	used := map[*item]map[float64]bool{}
	take := func(it *item, side float64) {
		if used[it] == nil {
			used[it] = map[float64]bool{}
		}
		used[it][side] = true
	}
	for _, s := range append([]string{""}, l.subgraphIDs()...) {
		lv := l.levels[s]
		for _, e := range lv.edges {
			if e.flat && e.e.Style != graph.Invisible {
				dir := 1.0
				if e.v.x < e.u.x {
					dir = -1
				}
				take(e.u, dir)
				take(e.v, -dir)
			}
		}
		for it := range lv.loops {
			take(it, 1)
		}
		for _, e := range lv.edges {
			side, x, ok := l.bypass(lv, e)
			if !ok || used[e.u][side] || used[e.v][side] {
				continue
			}
			take(e.u, side)
			take(e.v, side)
			for _, d := range e.chain {
				d.x, d.textShift = x, 0
				l.touch(d)
			}
			e.sideExit, e.sideEntry = side, side
		}
	}
}

// bypass mówi, czy krawędź e może obejść swoje pola bokiem (sideBypasses), z której strony i w jakiej osi.
func (l *layouter) bypass(lv *level, e *ledge) (side, x float64, ok bool) {
	if e.e.Style == graph.Invisible || e.flat || e.part || e.rev || e.label != nil || len(e.chain) == 0 ||
		e.upperCont != nil || e.lowerCont != nil || e.u.kind != kindNode || e.v.kind != kindNode || e.sideExit != 0 ||
		(e.e.StartHead != "" && e.e.StartHead != graph.NoHead) || e.e.StartLabel != "" || e.e.EndLabel != "" {
		return 0, 0, false
	}
	for _, it := range []*item{e.u, e.v} {
		switch it.node.Shape {
		case graph.StateStart, graph.StateEnd, graph.Rhombus, graph.Choice:
			return 0, 0, false
		}
		if bar(it) {
			return 0, 0, false
		}
	}
	// Strona obejścia: tam, gdzie stoi pierwszy punkt pośredni. Któryś punkt musi stać poza bokami
	// obu pól: inaczej krawędź może biec pod polem górnym (LAY-028) i obejście niczego nie skraca.
	side = 1.0
	if e.chain[0].x < e.u.nodeX() {
		side = -1
	}
	edge := func(it *item) float64 { return it.nodeX() + side*it.nodeW()/2 }
	far := edge(e.u)
	if side*(edge(e.v)-far) > 0 {
		far = edge(e.v)
	}
	x = math.NaN()
	for _, d := range e.chain {
		if side*(d.x-far) > 0 && (math.IsNaN(x) || side*(d.x-x) < 0) {
			x = d.x // oś najbliżej pól spośród punktów stojących poza nimi
		}
	}
	if math.IsNaN(x) {
		return 0, 0, false
	}
	// Przed grotem kawałek prostej za narożnikiem: oś co najmniej u(24) od dalszego boku.
	if want := far + side*l.u(24); side*(want-x) > 0 {
		x = want
	}
	// Oś nie wychodzi poza zawartość poziomu ani poza tor.
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, row := range lv.ranks {
		for _, it := range row {
			lo, hi = math.Min(lo, it.x-it.w/2), math.Max(hi, it.x+it.w/2)
		}
	}
	if x < lo || x > hi {
		return 0, 0, false
	}
	for _, d := range e.chain {
		dlo, dhi := l.dummyRoom(lv, d)
		if l.lanes != nil && lv == l.levels[""] {
			ln := l.lanes[d.lane]
			dlo, dhi = math.Max(dlo, ln.lo+l.u(4)), math.Min(dhi, ln.hi-l.u(4))
		}
		if x < dlo || x > dhi {
			return 0, 0, false
		}
	}
	// W rzędach obu pól odcinek w poprzek od boku do osi nie przechodzi przez inne pole ani linię.
	for _, it := range []*item{e.u, e.v} {
		a, b := math.Min(edge(it), x)-l.u(10), math.Max(edge(it), x)+l.u(10)
		for _, o := range lv.ranks[it.rank] {
			if o != it && o.x+o.w/2 > a && o.x-o.w/2 < b {
				return 0, 0, false
			}
		}
	}
	return side, x, true
}

func (l *layouter) subgraphIDs() []string {
	ids := make([]string, len(l.g.Subgraphs))
	for i, s := range l.g.Subgraphs {
		ids[i] = s.ID
	}
	return ids
}

func (l *layouter) drawLevel(lv *level) {
	defer l.enter(lv)()
	if chainBlock(lv) {
		l.drawLevelContent(lv)
		l.drawChain(lv)
		return
	}
	if lv.sub != nil {
		cx, cy, w, h := l.rect(lv.offsetX+lv.w/2, lv.offsetY+lv.h/2, lv.w, lv.h)
		if l.o.boxes != nil {
			l.o.boxes[lv.sub.ID] = scene.Box{X0: cx - w/2, Y0: cy - h/2, X1: cx + w/2, Y1: cy + h/2}
		}
		from := len(l.sc.Items)
		frame := scene.Item{Kind: scene.Rect, Layer: scene.LayerBackground, Role: "cluster",
			X: cx - w/2, Y: cy - h/2, W: w, H: h, RX: l.u(4), Stroke: colorFrame, StrokeWidth: 1}
		if lv.sub.Region {
			// Region współbieżny: osobne pole z lekko przyciemnionym tłem i przerywanym obrysem.
			// Obrys przerywany zostaje: na wydruku samo tło bywa niewidoczne.
			frame.Fill, frame.RX, frame.Role, frame.Dash = colorRegion, l.u(6), "region", "5 4"
			defer func(prev string) { l.bg = prev }(l.bg)
			l.bg = colorRegion
		}
		paint := lv.sub.Paint
		// Tryb kolorowy: ramka podgrafu dostaje jasne tło i obrys w kolejnym kolorze serii, od drugiego:
		// pierwszy (niebieski) mają pola, więc pole nie ginie na tle ramki. Kolor ze źródła wygrywa.
		if l.o.Colors && !l.o.painted && !lv.sub.Region && !l.titleStrip(lv) && (paint.Fill == "" || paint.Fill == "none") {
			// Kolor nie może być kolorem żadnego pola stojącego bezpośrednio w ramce: kolejny z serii.
			used := map[string]bool{}
			for _, it := range lv.items {
				if it.kind == kindNode {
					fill, _ := l.tone(it.node.Shape)
					used[fill] = true
				}
			}
			k := l.subgraphIndex(lv.sub.ID) + 1
			for used[scene.Distinct(k).Fill] {
				k++
			}
			tone := scene.Distinct(k)
			frame.Fill, frame.Stroke = tone.Fill, tone.Stroke
			defer func(prev string) { l.bg = prev }(l.bg)
			l.bg = frame.Fill
		}
		if paint.Fill != "" && paint.Fill != "none" {
			// Wnętrze ramki ma własne tło: podkłady etykiet w środku biorą jego kolor.
			frame.Fill = paint.Fill
			defer func(prev string) { l.bg = prev }(l.bg)
			l.bg = paint.Fill
		}
		strip := l.titleStrip(lv)
		if strip {
			frame.RX = l.u(8)
		}
		l.sc.Add(frame)
		defer func() { l.repaint(from, from+1, paint, colorFrame) }()
		if strip {
			// Stan złożony: tytuł w pasku z lekkim tłem, oddzielonym linią od wnętrza.
			_, th := l.textSize(lv.titleLines)
			x0, y0, sh := cx-w/2, cy-h/2, th+2*l.u(6)
			if frame.Fill == "" {
				l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerBackground, Role: "cluster-title-strip", X: x0, Y: y0, W: w, H: sh, RX: frame.RX, Fill: colorNodeFill})
				l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerBackground, Role: "cluster-title-strip", X: x0, Y: y0 + sh/2, W: w, H: sh / 2, Fill: colorNodeFill})
			}
			l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerBackground, Role: "cluster-title-rule", X: x0, Y: y0 + sh, X2: x0 + w, Y2: y0 + sh, Stroke: colorFrame, StrokeWidth: 1})
			// Pasek u dołu, bez tekstu: duża ramka stanu jest rozpoznawalna także od spodu.
			// Jest niższy od promienia narożnika, więc jego dolne rogi idą łukiem obrysu.
			x1, y1, fh, r := x0+w, y0+h, l.u(footStrip), frame.RX
			dx := math.Sqrt(r*r - (r-fh)*(r-fh))
			if frame.Fill == "" {
				// Punkty kontrolne łuku: styczne w obu końcach, długość dla kąta łuku.
				k := 4.0 / 3 * math.Tan(math.Acos((r-fh)/r)/4) * r
				tx, ty := (r-fh)/r, dx/r // styczna w górnym końcu łuku, w stronę dołu
				l.sc.Add(scene.Item{Kind: scene.Path, Layer: scene.LayerBackground, Role: "cluster-foot-strip", Fill: colorNodeFill,
					Segments: []scene.Segment{
						{Cmd: 'M', To: scene.Point{X: x0 + r - dx, Y: y1 - fh}},
						{Cmd: 'C', C1: scene.Point{X: x0 + r - dx + k*tx, Y: y1 - fh + k*ty}, C2: scene.Point{X: x0 + r - k, Y: y1}, To: scene.Point{X: x0 + r, Y: y1}},
						{Cmd: 'L', To: scene.Point{X: x1 - r, Y: y1}},
						{Cmd: 'C', C1: scene.Point{X: x1 - r + k, Y: y1}, C2: scene.Point{X: x1 - r + dx - k*tx, Y: y1 - fh + k*ty}, To: scene.Point{X: x1 - r + dx, Y: y1 - fh}},
						{Cmd: 'L', To: scene.Point{X: x0 + r - dx, Y: y1 - fh}},
					}})
			}
			l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerBackground, Role: "cluster-title-rule", X: x0 + r - dx, Y: y1 - fh, X2: x1 - r + dx, Y2: y1 - fh, Stroke: colorFrame, StrokeWidth: 1})
			// Obrys jeszcze raz, na wierzchu: pasek zakrył jego wewnętrzną połowę.
			outline := frame
			outline.Fill, outline.Role = "", "cluster-outline"
			at := len(l.sc.Items)
			l.sc.Add(outline)
			defer func() {
				l.repaint(at-1, at+1, graph.Paint{Stroke: paint.Stroke, StrokeWidth: paint.StrokeWidth, Dash: paint.Dash}, "")
			}()
			defer func(at int) { l.repaint(at, at+len(lv.titleLines), graph.Paint{Color: paint.Color}, "") }(len(l.sc.Items))
			l.textBlock(lv.titleLines, cx, y0+sh/2, "cluster-title")
		} else {
			l.drawFrameTitle(lv, cx, cy, w, h, paint)
		}
	}
	l.drawLevelContent(lv)
}

// drawFrameTitle rysuje tytuł zwykłej ramki: przy lewej górnej krawędzi, z podkładem w kolorze tła.
func (l *layouter) drawFrameTitle(lv *level, cx, cy, w, h float64, paint graph.Paint) {
	{
		if len(lv.titleLines) == 0 {
			return // ramka bez tytułu (region) nie dostaje pustego podkładu
		}
		defer func(at int) { l.repaint(at, at+1+len(lv.titleLines), graph.Paint{Color: paint.Color}, "") }(len(l.sc.Items))
		// Tytuł ma podkład w kolorze tła: krawędź wchodząca do ramki znika pod nim, zamiast go przekreślać.
		tw, th := l.textSize(lv.titleLines)
		tx, ty := cx-w/2+l.u(12)+tw/2, cy-h/2+l.u(6)+th/2
		l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerLabelBackground, Role: "cluster-title-background",
			X: tx - tw/2 - l.u(4), Y: ty - th/2, W: tw + 2*l.u(4), H: th, Fill: l.labelBackground(), Knockout: l.labelBackground() == ""})
		l.textBlock(lv.titleLines, tx, ty, "cluster-title")
	}
}

// drawLevelContent rysuje wnętrze poziomu: pola, podgrafy i krawędzie.
func (l *layouter) drawLevelContent(lv *level) {
	for _, row := range lv.ranks {
		for _, it := range row {
			switch it.kind {
			case kindCluster:
				l.drawLevel(it.child)
			case kindNode:
				cx, cy, w, h := l.rect(it.nodeX(), it.y, it.nodeW(), it.h)
				if l.o.boxes != nil {
					l.o.boxes[it.node.ID] = scene.Box{X0: cx - w/2, Y0: cy - h/2, X1: cx + w/2, Y1: cy + h/2}
				}
				from := len(l.sc.Items)
				if it.node.Shape == graph.Entity || it.node.Shape == graph.Class || it.node.Shape == graph.Requirement {
					if it.node.Shape != graph.Entity {
						l.drawClass(it.node, cx, cy, w, h)
					} else {
						l.drawEntity(it.node, cx, cy, w, h)
					}
					l.repaint(from, len(l.sc.Items), it.node.Paint, "")
					if l.o.Shadows {
						l.sc.AddShadows(from, l.u(3), "node")
					}
				} else {
					l.drawNode(it.node.Shape, it.text, cx, cy, w, h, it.node.Paint, it.node.Variant, it.node.Business)
				}
				if ln := it.node.Link; ln.Href != "" {
					l.sc.Links = append(l.sc.Links, scene.Link{Box: scene.Box{X0: cx - w/2, Y0: cy - h/2, X1: cx + w/2, Y1: cy + h/2},
						Href: ln.Href, Title: ln.Title, Target: ln.Target, KeepColor: it.node.Paint.Color != ""})
					// W tabeli encji i klasy odsyłaczem wygląda tylko nagłówek, nie atrybuty ani składowe
					// (ER-006, CLS-011); klikalne jest całe pole.
					table := it.node.Shape == graph.Entity || it.node.Shape == graph.Class || it.node.Shape == graph.Requirement
					for i := from; i < len(l.sc.Items); i++ {
						if l.sc.Items[i].Kind == scene.Text && (!table || l.sc.Items[i].Role == "node-label") {
							l.sc.Items[i].Link = len(l.sc.Links)
						}
					}
				}
				if a := it.anchor; a != nil {
					// Łącznik notatki: krótka linia kropkowana między bokami pola i notatki.
					from := l.point(a.nodeX()+it.anchorSide*a.nodeW()/2, it.y)
					to := l.point(it.x-it.anchorSide*it.w/2, it.y)
					l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerLifeline, Role: "note-link",
						X: from.X, Y: from.Y, X2: to.X, Y2: to.Y, Stroke: colorNoteStroke, StrokeWidth: 1.5, Dash: "3 3"})
				}
				places, _, _ := l.loopPlaces(it, lv.loops[it])
				for i, e := range lv.loops[it] {
					l.drawLoop(it, e, places[i])
				}
			}
		}
	}
	for _, r := range lv.routes {
		l.drawEdge(r)
	}
}

// prepareRoutes wyznacza przebieg krawędzi wszystkich poziomów, zanim cokolwiek zostanie narysowane:
// najpierw przebieg każdej krawędzi i przydział torów odcinkom poprzecznym na jej poziomie, potem
// mostki wspólnie dla wszystkich poziomów o tych samych osiach, bo krawędź prowadzona w głąb
// podgrafu krzyżuje się też z krawędziami tego podgrafu. Kolejność jest kolejnością rysowania:
// zawartość podgrafu przed krawędziami poziomu, w którym leży.
func (l *layouter) prepareRoutes() {
	type frame struct {
		vertical, flip bool
		ox, oy         float64
	}
	groups := map[frame][]*edgeRoute{}
	var frames []frame
	var visit func(lv *level)
	visit = func(lv *level) {
		for _, row := range lv.ranks {
			for _, it := range row {
				if it.kind == kindCluster {
					visit(it.child)
				}
			}
		}
		defer l.enter(lv)()
		if lv.vertical && !l.o.CurvedEdges {
			l.routesWithLabels(lv)
		} else {
			lv.routes = l.routes(lv)
			if !l.o.CurvedEdges {
				l.assignTracks(lv.routes)
			}
		}
		if !l.o.CurvedEdges {
			l.dropJogs(lv)
		}
		f := frame{lv.vertical, lv.flip, lv.ox, lv.oy}
		if _, ok := groups[f]; !ok {
			frames = append(frames, f)
		}
		groups[f] = append(groups[f], lv.routes...)
	}
	visit(l.levels[""])
	if !l.o.CurvedEdges {
		for _, f := range frames {
			l.findHops(groups[f])
		}
	}
}

// routes zwraca przebiegi krawędzi jednego poziomu, przygotowane do rysowania.
func (l *layouter) routes(lv *level) []*edgeRoute {
	var routes []*edgeRoute
	// Najpierw przebiegi wszystkich krawędzi poziomu: wyrównanie przejść przez ramki musi znać
	// przejścia pozostałych krawędzi przez te same ramki.
	all := map[*ledge][]routePoint{}
	inside := func(e *ledge) bool { return chainBlock(lv) && e.u.kind == kindNode && e.v.kind == kindNode }
	// LAY-028: punkty pośrednie wszystkich krawędzi poziomu wyrównywane kilka razy: przesunięcie jednej
	// krawędzi zwalnia miejsce dla sąsiedniej.
	for pass := 0; pass < 3; pass++ {
		for _, e := range lv.edges {
			if !e.part && !e.flat && e.e.Style != graph.Invisible && !inside(e) {
				l.alignChain(e)
			}
		}
	}
	for _, e := range lv.edges {
		if !e.part && e.e.Style != graph.Invisible && !inside(e) {
			all[e] = l.route(e)
		}
	}
	for _, e := range lv.edges {
		if e.part || e.e.Style == graph.Invisible || inside(e) {
			continue
		}
		// Dwa przebiegi: po wyrównaniu przejścia przez ramkę odcinek przed nim może dołączyć do niego.
		l.snapCrossings(all[e])
		l.snapCrossings(all[e])
	}
	for _, e := range lv.edges {
		if e.part || e.e.Style == graph.Invisible || inside(e) {
			continue
		}
		topHead, bottomHead := e.e.StartHead, e.e.EndHead
		if e.rev {
			topHead, bottomHead = bottomHead, topHead
		}
		pts := withoutTurnBacks(all[e])
		// Różnice położeń poniżej progu to zaokrąglenia: odcinek ma być dokładnie prosty, nie skośny.
		for i := 1; i < len(pts); i++ {
			if math.Abs(pts[i].x-pts[i-1].x) < straightTolerance {
				pts[i].x = pts[i-1].x
			}
		}
		r := &edgeRoute{e: e, topHead: topHead, bottomHead: bottomHead}
		first := e
		for first.upperCont != nil {
			first = first.upperCont
		}
		if !e.flat {
			l.alignEndRuns(pts, first.sideExit == 0, e.sideEntry == 0)
		}
		r.side = first.sideExit != 0
		r.sideIn = e.sideEntry != 0
		last := len(pts) - 1
		r.top, r.bottom = pts[0], pts[last]
		if e.flat {
			r.flat = true
			dir := 1.0
			if pts[last].x < pts[0].x {
				dir = -1
			}
			pts[0].x += dir * l.headLength(topHead)
			pts[last].x -= dir * l.headLength(bottomHead)
			r.pts = pts
			routes = append(routes, r)
			continue
		}
		pts[0].y += l.headLength(topHead)
		if r.sideIn {
			dir := 1.0
			if pts[last].x < pts[last-1].x {
				dir = -1
			}
			pts[last].x -= dir * l.headLength(bottomHead)
		} else {
			pts[last].y -= l.headLength(bottomHead)
		}
		// Punkty pośrednie leżące na jednej prostej z sąsiadami są zbędne, a punkt, który po
		// skróceniu końca o grot znalazł się za nim, cofałby linię.
		kept := pts[:1]
		for i := 1; i < last; i++ {
			prev, next := kept[len(kept)-1], pts[i+1]
			if prev.x == pts[i].x && pts[i].x == next.x && !(r.side && i == 1) {
				continue
			}
			kept = append(kept, pts[i])
		}
		r.pts = append(kept, pts[last])
		routes = append(routes, r)
	}
	return routes
}

// alignEndRuns usuwa drobny uskok tuż przy polu: gdy ostatni (albo pierwszy) odcinek wzdłuż osi
// warstw biegnie obok punktu zaczepienia, który rozsunięcie zaczepów odsunęło od środka pola, a przed
// nim krawędź i tak skręca, ten odcinek przesuwa się w oś zaczepu. Krawędź skręca wtedy raz zamiast
// dwóch razy. Przesuwa się tylko odcinek złożony z punktów ruchomych (przejścia przez ramkę i punkty
// pośrednie) w ich zakresie, bez mijania innego przejścia przez tę samą ramkę.
func (l *layouter) alignEndRuns(pts []routePoint, top, bottom bool) {
	n := len(pts)
	if n < 4 {
		return
	}
	try := func(end, near, step int) {
		px, rx := pts[end].x, pts[near].x
		if d := math.Abs(px - rx); d < straightTolerance || d >= l.u(16) {
			return
		}
		k := near
		for k+step != end && k+step >= 0 && k+step < n && pts[k+step].x == rx {
			k += step
		}
		if k+step < 0 || k+step >= n || pts[k+step].x == rx {
			return // przed odcinkiem nie ma skrętu: przesunięcie nie usunęłoby załamania
		}
		lo, hi := math.Min(px, rx)-l.u(6), math.Max(px, rx)+l.u(6)
		for m := near; ; m += step {
			b, free := l.free[pts[m]]
			if !free || px < b[0] || px > b[1] {
				return
			}
			if l.frameCross[pts[m]] {
				for q := range l.frameCross {
					if math.Abs(q.y-pts[m].y) < 0.5 && q.x != rx && q.x > lo && q.x < hi {
						return
					}
				}
			}
			if m == k {
				break
			}
		}
		for m := near; ; m += step {
			pts[m].x = px
			if m == k {
				break
			}
		}
	}
	if bottom {
		try(n-1, n-2, -1)
	}
	if top {
		try(0, 1, 1)
	}
}

// tone zwraca kolory węzła w trybie kolorowym: kolor mówi, czym węzeł jest w procesie.
func (l *layouter) tone(shape graph.Shape) (fill, stroke string) {
	if l.o.painted {
		return "#ffffff", colorNodeStroke
	}
	if !l.o.Colors {
		return colorNodeFill, colorNodeStroke
	}
	t := scene.Palette[0] // krok
	switch shape {
	case graph.Rhombus, graph.Hexagon, graph.Choice:
		t = scene.Palette[2] // decyzja
	case graph.Stadium, graph.Circle, graph.DoubleCircle, graph.UseCase:
		t = scene.Palette[1] // początek, koniec, przypadek użycia
	case graph.Cylinder, graph.Subroutine, graph.Document, graph.LinedDocument:
		t = scene.Palette[3] // dane, podproces, dokument
	case graph.Parallelogram, graph.ParallelogramAlt, graph.Trapezoid, graph.TrapezoidAlt, graph.Asymmetric:
		t = scene.Palette[5] // wejście, wyjście, czynność ręczna
	}
	return t.Fill, t.Stroke
}

// repaint nakłada wygląd narzucony przez źródło na kształty sceny o numerach od from do to:
// wypełnienie zastępuje wypełnienie domyślne, obrys zastępuje kolor stroke, kolor tekstu
// dotyczy tekstów. Kształty w kolorze pełnym (groty, stan początkowy) zmieniają się z obrysem.
func (l *layouter) repaint(from, to int, p graph.Paint, stroke string) {
	if p.IsZero() {
		return
	}
	for i := from; i < to && i < len(l.sc.Items); i++ {
		it := &l.sc.Items[i]
		if it.Kind == scene.Text {
			if p.Color != "" {
				it.Fill = p.Color
			}
			continue
		}
		if strings.HasSuffix(it.Role, "-background") {
			continue
		}
		if p.Stroke != "" && stroke != "" && it.Fill == stroke {
			it.Fill = p.Stroke
		} else if p.Fill != "" && it.Fill != "" && it.Fill != colorSolid {
			it.Fill = p.Fill
			if p.Fill == "none" {
				it.Fill = ""
			}
		}
		if it.Stroke == "" {
			continue
		}
		if p.Stroke != "" {
			it.Stroke = p.Stroke
		}
		if p.StrokeWidth != 0 {
			it.StrokeWidth = p.StrokeWidth
		}
		if p.Dash != "" {
			it.Dash = p.Dash
		}
	}
}

// entityColumns zwraca szerokości kolumn tabeli atrybutów encji i wysokości nagłówka oraz wiersza.
func (l *layouter) entityColumns(n *graph.Node) (cols [4]float64, head, row float64) {
	for _, r := range n.Table {
		for c := range cols {
			if r[c] != "" {
				cols[c] = math.Max(cols[c], l.width(r[c])+2*l.u(10))
			}
		}
	}
	_, th := l.textSize(n.Label)
	return cols, th + 2*l.u(10), l.lh + l.u(10)
}

// entitySize zwraca rozmiar encji: nagłówek z nazwą i tabela atrybutów.
func (l *layouter) entitySize(n *graph.Node) (w, h float64) {
	cols, head, row := l.entityColumns(n)
	tw, _ := l.textSize(n.Label)
	w = math.Max(tw+2*l.u(24), l.u(120))
	w = math.Max(w, cols[0]+cols[1]+cols[2]+cols[3])
	return math.Round(w), head + float64(len(n.Table))*row
}

// drawEntity rysuje encję: ramka, nagłówek z nazwą, wiersze atrybutów rozdzielone liniami.
func (l *layouter) drawEntity(n *graph.Node, cx, cy, w, h float64) {
	fill, stroke := l.tone(graph.Entity)
	cols, head, row := l.entityColumns(n)
	x0, y0 := cx-w/2, cy-h/2
	body := "#ffffff"
	if len(n.Table) == 0 {
		body = fill
	}
	l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerShape, Role: "node", X: x0, Y: y0, W: w, H: h, Fill: body, Stroke: stroke, StrokeWidth: 1.5})
	if len(n.Table) > 0 {
		l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerShape, Role: "node-detail", X: x0, Y: y0, W: w, H: head, Fill: fill, Stroke: stroke, StrokeWidth: 1.5})
	}
	ty := y0 + head/2
	if len(n.Table) == 0 {
		ty += math.Max(h-head, 0) / 2 // encja bez atrybutów wyższa niż nagłówek (pętle własne): nazwa w środku
	}
	l.textBlock(n.Label, cx, ty, "node-label")
	for i, r := range n.Table {
		top := y0 + head + float64(i)*row
		if i > 0 {
			l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerShape, Role: "node-detail", X: x0, Y: top, X2: x0 + w, Y2: top, Stroke: colorFrame, StrokeWidth: 1})
		}
		x := x0
		for c, cell := range r {
			if cell != "" {
				l.sc.Add(scene.Item{Kind: scene.Text, Layer: scene.LayerLabel, Role: "attribute", X: x + l.u(10),
					Y: top + row/2 + 0.35*l.fs, W: l.width(cell), H: l.lh, Text: cell, Anchor: "start", Fill: colorText})
			}
			x += cols[c]
		}
	}
}

// classParts zwraca wymiary części klasy: nagłówka z adnotacją i nazwą, wiersza składowej
// oraz przedziałów atrybutów i metod (0, gdy klasa nie ma żadnych składowych).
func (l *layouter) classParts(n *graph.Node) (head, row, attrs, methods float64) {
	lines := float64(len(n.Label))
	if n.Annotation != "" {
		lines++
	}
	head, row = lines*l.lh+2*l.u(8), l.lh+l.u(2)
	if len(n.Members) == 0 {
		return head, row, 0, 0
	}
	count := [2]float64{}
	for _, m := range n.Members {
		if m.Method {
			count[1]++
		} else {
			count[0]++
		}
	}
	// Pusty przedział zostaje jako wąski pasek: widać, że klasa nie ma atrybutów albo metod.
	part := func(k float64) float64 { return math.Max(k*row+2*l.u(5), l.u(12)) }
	if n.Shape == graph.Requirement {
		return head, row, part(count[0]), 0 // wymaganie ma jeden przedział pól
	}
	return head, row, part(count[0]), part(count[1])
}

// boldWidth mierzy tekst odmianą pogrubioną.
func (l *layouter) boldWidth(s string) float64 {
	return l.width(string(graph.MarkBold) + s + string(graph.MarkBold))
}

// classSize zwraca rozmiar klasy: nagłówek i przedziały składowych.
func (l *layouter) classSize(n *graph.Node) (w, h float64) {
	head, _, attrs, methods := l.classParts(n)
	for _, s := range n.Label {
		w = math.Max(w, l.boldWidth(s))
	}
	if n.Annotation != "" {
		w = math.Max(w, l.width("«"+n.Annotation+"»"))
	}
	for _, m := range n.Members {
		w = math.Max(w, l.width(m.Text))
	}
	return math.Round(math.Max(w+2*l.u(12), l.u(120))), head + attrs + methods
}

// drawClass rysuje klasę: nagłówek z adnotacją i pogrubioną nazwą, pod nim atrybuty i metody
// w osobnych przedziałach. Składowa statyczna jest podkreślona, abstrakcyjna pochylona.
func (l *layouter) drawClass(n *graph.Node, cx, cy, w, h float64) {
	fill, stroke := l.tone(graph.Class)
	head, row, attrs, methods := l.classParts(n)
	x0, y0 := cx-w/2, cy-h/2
	body := "#ffffff"
	if len(n.Members) == 0 {
		body = fill
	}
	l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerShape, Role: "node", X: x0, Y: y0, W: w, H: h, Fill: body, Stroke: stroke, StrokeWidth: 1.5})
	if len(n.Members) > 0 {
		l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerShape, Role: "node-detail", X: x0, Y: y0, W: w, H: head, Fill: fill, Stroke: stroke, StrokeWidth: 1.5})
		if methods > 0 {
			l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerShape, Role: "node-detail", X: x0, Y: y0 + head + attrs, X2: x0 + w, Y2: y0 + head + attrs, Stroke: stroke, StrokeWidth: 1})
		}
	}
	top := y0 + l.u(8)
	if len(n.Members) == 0 {
		top += math.Max(h-head, 0) / 2 // klasa bez składowych wyższa niż nagłówek: nazwa w środku
	}
	if n.Annotation != "" {
		s := "«" + n.Annotation + "»"
		l.sc.Add(scene.Item{Kind: scene.Text, Layer: scene.LayerLabel, Role: "stereotype", X: cx, Y: top + l.lh/2 + 0.35*l.fs,
			W: l.width(s), H: l.lh, Text: s, Anchor: "middle", Fill: colorText})
		top += l.lh
	}
	for _, s := range n.Label {
		l.sc.Add(scene.Item{Kind: scene.Text, Layer: scene.LayerLabel, Role: "node-label", X: cx, Y: top + l.lh/2 + 0.35*l.fs,
			W: l.boldWidth(s), H: l.lh, Text: s, Anchor: "middle", Bold: true, Fill: colorText})
		top += l.lh
	}
	next := [2]float64{y0 + head + l.u(5), y0 + head + attrs + l.u(5)}
	for _, m := range n.Members {
		k := 0
		if m.Method {
			k = 1
		}
		mid, x := next[k]+row/2, x0+l.u(12)
		next[k] += row
		plain, italic := graph.Plain(m.Text), graph.HasMarks(m.Text)
		tw := l.width(m.Text)
		l.sc.Add(scene.Item{Kind: scene.Text, Layer: scene.LayerLabel, Role: "member", X: x, Y: mid + 0.35*l.fs,
			W: tw, H: l.lh, Text: plain, Anchor: "start", Italic: italic, Fill: colorText})
		if m.Static {
			l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerLabel, Role: "member-underline", X: x, Y: mid + 0.35*l.fs + l.u(3),
				X2: x + tw, Y2: mid + 0.35*l.fs + l.u(3), Stroke: colorText, StrokeWidth: 1})
		}
	}
}

func (l *layouter) drawNode(shape graph.Shape, text []string, cx, cy, w, h float64, paint graph.Paint, variant string, business bool) {
	colorNodeFill, colorNodeStroke := l.tone(shape)
	from := len(l.sc.Items)
	defer func() {
		l.repaint(from, len(l.sc.Items), paint, "")
		if l.o.Shadows && shape != graph.StateStart && shape != graph.StateEnd && shape != graph.Fork && shape != graph.Join {
			l.sc.AddShadows(from, l.u(3), "node", "note")
		}
	}()
	x0, y0, x1, y1 := cx-w/2, cy-h/2, cx+w/2, cy+h/2
	box := func(rx float64, fill, stroke string) {
		l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerShape, Role: "node", X: x0, Y: y0, W: w, H: h, RX: rx,
			Fill: fill, Stroke: stroke, StrokeWidth: 1.5})
	}
	poly := func(pts ...scene.Point) {
		l.sc.Add(scene.Item{Kind: scene.Polygon, Layer: scene.LayerShape, Role: "node", Points: pts,
			Fill: colorNodeFill, Stroke: colorNodeStroke, StrokeWidth: 1.5})
	}
	line := func(ax, ay, bx, by float64) {
		l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerShape, Role: "node-detail", X: ax, Y: ay, X2: bx, Y2: by,
			Stroke: colorNodeStroke, StrokeWidth: 1.5})
	}
	circles := 0
	circle := func(r float64, fill, stroke string) {
		role := "node"
		if circles++; circles > 1 {
			role = "node-detail" // wewnętrzny okrąg podwójnego koła i stanu końcowego
		}
		l.sc.Add(scene.Item{Kind: scene.Circle, Layer: scene.LayerShape, Role: role, X: cx, Y: cy, R: r,
			Fill: fill, Stroke: stroke, StrokeWidth: 1.5})
	}
	pt := func(x, y float64) scene.Point { return scene.Point{X: x, Y: y} }
	textX := cx

	switch shape {
	case graph.Round:
		box(l.u(8), colorNodeFill, colorNodeStroke)
	case graph.Stadium:
		box(h/2, colorNodeFill, colorNodeStroke)
	case graph.Subroutine:
		box(0, colorNodeFill, colorNodeStroke)
		line(x0+l.u(8), y0, x0+l.u(8), y1)
		line(x1-l.u(8), y0, x1-l.u(8), y1)
	case graph.Cylinder:
		cap := l.u(14)
		ellipse := func(y float64) {
			l.sc.Add(scene.Item{Kind: scene.Ellipse, Layer: scene.LayerShape, Role: "node-detail", X: cx, Y: y, W: w, H: cap,
				Fill: colorNodeFill, Stroke: colorNodeStroke, StrokeWidth: 1.5})
		}
		ellipse(y1 - cap/2)
		l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerShape, Role: "node", X: x0, Y: y0 + cap/2, W: w, H: h - cap, Fill: colorNodeFill})
		line(x0, y0+cap/2, x0, y1-cap/2)
		line(x1, y0+cap/2, x1, y1-cap/2)
		ellipse(y0 + cap/2)
		// Środek tekstu w widocznej części korpusu: od dolnego brzegu górnej pokrywy do dołu walca.
		cy += cap / 2
	case graph.Collapsed:
		// Zwinięty kontener: zaokrąglone pole z tytułem, pod nim przerywana kreska i trzy kropki —
		// znak, że zawartość jest ukryta.
		box(l.u(8), colorNodeFill, colorNodeStroke)
		ly := y1 - l.u(22)
		l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerShape, Role: "node-detail", X: x0 + l.u(10), Y: ly, X2: x1 - l.u(10), Y2: ly,
			Stroke: colorNodeStroke, StrokeWidth: 1, Dash: "3 3"})
		for k := -1; k <= 1; k++ {
			l.sc.Add(scene.Item{Kind: scene.Circle, Layer: scene.LayerShape, Role: "node-detail", X: cx + float64(k)*l.u(9), Y: y1 - l.u(11), R: l.u(2),
				Fill: colorNodeStroke})
		}
		cy -= l.u(11)
	case graph.Document, graph.LinedDocument:
		// Dokument: górne boki proste, dolny falisty; w połowie szerokości fala przecina dolną
		// krawędź pola (tam dochodzą krawędzie), z lewej schodzi niżej, z prawej wyżej.
		a := l.u(5)
		yb := y1 - 2*a
		l.sc.Add(scene.Item{Kind: scene.Path, Layer: scene.LayerShape, Role: "node", Fill: colorNodeFill, Stroke: colorNodeStroke, StrokeWidth: 1.5,
			Segments: []scene.Segment{{Cmd: 'M', To: pt(x0, y0)}, {Cmd: 'L', To: pt(x1, y0)}, {Cmd: 'L', To: pt(x1, yb)},
				{Cmd: 'C', C1: pt(x1-0.35*w, yb-2.5*a), C2: pt(x0+0.35*w, yb+2.5*a), To: pt(x0, yb)}, {Cmd: 'L', To: pt(x0, y0)}}})
		cy -= a
		if shape == graph.LinedDocument {
			// Kreska przy lewym boku, do fali (przy lewym końcu fala leży tuż pod yb).
			line(x0+l.u(8), y0, x0+l.u(8), yb+0.25*a)
			textX += l.u(4)
		}
	case graph.Circle:
		circle(w/2, colorNodeFill, colorNodeStroke)
	case graph.UseCase:
		l.sc.Add(scene.Item{Kind: scene.Ellipse, Layer: scene.LayerShape, Role: "node", X: cx, Y: cy, W: w, H: h,
			Fill: colorNodeFill, Stroke: colorNodeStroke, StrokeWidth: 1.5})
		if business {
			// Przypadek użycia biznesowy: ukośna kreska przy prawym dolnym brzegu elipsy.
			at := func(deg float64) (float64, float64) {
				a := deg * math.Pi / 180
				return cx + w/2*math.Cos(a), cy + h/2*math.Sin(a)
			}
			ax, ay := at(8)
			bx, by := at(72)
			line(ax, ay, bx, by)
		}
	case graph.Actor:
		// Postać: głowa, tułów, ręce i nogi; podpis pod postacią. Odmiana „hollow” to postać
		// obrysowana konturem; aktor biznesowy ma ukośną kreskę przez dół głowy.
		r := l.u(8)
		hy := y0 + r + 1
		l.sc.Add(scene.Item{Kind: scene.Circle, Layer: scene.LayerShape, Role: "node", X: cx, Y: hy, R: r,
			Fill: colorNodeFill, Stroke: colorNodeStroke, StrokeWidth: 1.5})
		top := hy + r
		if variant == "hollow" {
			p := func(x, y float64) scene.Point { return pt(cx+l.u(x), top+l.u(y)) }
			poly(p(-4, 0), p(4, 0), p(4, 4), p(14, 4), p(14, 10), p(4, 10), p(4, 17), p(12, 30), p(7, 33), p(0, 22),
				p(-7, 33), p(-12, 30), p(-4, 17), p(-4, 10), p(-14, 10), p(-14, 4), p(-4, 4))
		} else {
			line(cx, top, cx, top+l.u(18))
			line(cx-l.u(14), top+l.u(7), cx+l.u(14), top+l.u(7))
			line(cx, top+l.u(18), cx-l.u(11), top+l.u(32))
			line(cx, top+l.u(18), cx+l.u(11), top+l.u(32))
		}
		if business {
			a1, a2 := 0.0, 120*math.Pi/180
			line(cx+r*math.Cos(a1), hy+r*math.Sin(a1), cx+r*math.Cos(a2), hy+r*math.Sin(a2))
		}
		_, th := l.textSize(text)
		cy = y0 + l.u(50) + th/2
	case graph.DoubleCircle:
		circle(w/2, colorNodeFill, colorNodeStroke)
		circle(w/2-l.u(5), "", colorNodeStroke)
	case graph.Asymmetric:
		poly(pt(x0, y0), pt(x1, y0), pt(x1, y1), pt(x0, y1), pt(x0+h/4, cy))
		textX += h / 8
	case graph.Rhombus, graph.Choice:
		poly(pt(cx, y0), pt(x1, cy), pt(cx, y1), pt(x0, cy))
	case graph.Hexagon:
		m := h / 4
		poly(pt(x0+m, y0), pt(x1-m, y0), pt(x1, cy), pt(x1-m, y1), pt(x0+m, y1), pt(x0, cy))
	case graph.LoopLimit:
		m := h / 4
		poly(pt(x0+m, y0), pt(x1-m, y0), pt(x1, y0+m), pt(x1, y1), pt(x0, y1), pt(x0, y0+m))
	case graph.Parallelogram:
		m := h / 3
		poly(pt(x0+m, y0), pt(x1, y0), pt(x1-m, y1), pt(x0, y1))
	case graph.ParallelogramAlt:
		m := h / 3
		poly(pt(x0, y0), pt(x1-m, y0), pt(x1, y1), pt(x0+m, y1))
	case graph.Trapezoid:
		m := h / 3
		poly(pt(x0+m, y0), pt(x1-m, y0), pt(x1, y1), pt(x0, y1))
	case graph.TrapezoidAlt:
		m := h / 3
		poly(pt(x0, y0), pt(x1, y0), pt(x1-m, y1), pt(x0+m, y1))
	case graph.StateStart:
		circle(w/2, colorSolid, "")
	case graph.StateEnd:
		circle(w/2, "", colorSolid)
		circle(w/2-l.u(4), colorSolid, "")
	case graph.Fork, graph.Join:
		box(l.u(2), colorSolid, "")
	case shapeNote:
		l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerShape, Role: "note", X: x0, Y: y0, W: w, H: h,
			Fill: colorNoteFill, Stroke: colorNoteStroke, StrokeWidth: 1})
	default:
		box(0, colorNodeFill, colorNodeStroke)
	}
	role := "node-label"
	if shape == shapeNote {
		role = "note-label"
	}
	l.textBlock(text, textX, cy, role)
}

func (l *layouter) strokeOf(e *graph.Edge) (width float64, dash string) {
	switch e.Style {
	case graph.Thick:
		return 3, ""
	case graph.Dotted:
		return 1.5, "3 3"
	}
	return 1.5, ""
}

// headAt rysuje zakończenie krawędzi w punkcie (x, y) osi umownych, skierowane wzdłuż (dx, dy),
// i zwraca, o ile trzeba skrócić linię, żeby nie wystawała spod zakończenia.
func (l *layouter) headAt(h graph.Head, x, y, dx, dy float64) float64 {
	// (px, py) to kierunek prostopadły.
	px, py := -dy, dx
	at := func(along, across float64) scene.Point { return l.point(x-dx*along+px*across, y-dy*along+py*across) }
	switch h {
	case graph.ArrowHead:
		a, hw := l.u(12), l.u(6)
		l.sc.Add(scene.Item{Kind: scene.Polygon, Layer: scene.LayerActivation, Role: "arrowhead",
			Points: []scene.Point{at(0, 0), at(a, hw), at(a, -hw)}, Fill: colorLine})
		return a * 0.7
	case graph.CircleHead:
		r := l.u(4.5)
		c := at(r, 0)
		l.sc.Add(scene.Item{Kind: scene.Circle, Layer: scene.LayerActivation, Role: "arrowhead", X: c.X, Y: c.Y, R: r,
			Fill: "#ffffff", Stroke: colorLine, StrokeWidth: 1.5})
		return 2 * r
	case graph.OnlyOne, graph.ZeroOrOne, graph.OneOrMore, graph.ZeroOrMore:
		// Liczność związku: przy polu „jeden” (kreska) albo „wiele” (kurza stopka), dalej
		// „co najmniej jeden” (kreska) albo „zero” (kółko). Linia dochodzi do samego pola.
		stroke := func(a, b scene.Point) {
			l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerActivation, Role: "arrowhead",
				X: a.X, Y: a.Y, X2: b.X, Y2: b.Y, Stroke: colorLine, StrokeWidth: 1.5})
		}
		hw := l.u(6)
		outer := l.u(7)
		if h == graph.OneOrMore || h == graph.ZeroOrMore {
			foot := l.u(11)
			stroke(at(foot, 0), at(0, hw))
			stroke(at(foot, 0), at(0, -hw))
			outer = foot + l.u(5)
		} else {
			stroke(at(l.u(7), hw), at(l.u(7), -hw))
			outer = l.u(13)
		}
		if h == graph.ZeroOrOne || h == graph.ZeroOrMore {
			r := l.u(4.5)
			c := at(outer+r-l.u(1), 0)
			l.sc.Add(scene.Item{Kind: scene.Circle, Layer: scene.LayerActivation, Role: "arrowhead", X: c.X, Y: c.Y, R: r,
				Fill: l.labelBackground(), Stroke: colorLine, StrokeWidth: 1.5})
		} else {
			stroke(at(outer, hw), at(outer, -hw))
		}
		return 0
	case graph.Triangle:
		// Dziedziczenie i realizacja: pusty trójkąt, linia kończy się na jego podstawie.
		a, hw := l.u(14), l.u(7.5)
		l.sc.Add(scene.Item{Kind: scene.Polygon, Layer: scene.LayerActivation, Role: "arrowhead",
			Points: []scene.Point{at(0, 0), at(a, hw), at(a, -hw)}, Fill: l.labelBackground(), Stroke: colorLine, StrokeWidth: 1.5})
		return a
	case graph.DiamondFilled, graph.DiamondHollow:
		// Kompozycja (pełny romb) i agregacja (pusty): linia kończy się na dalszym wierzchołku.
		a, hw := l.u(18), l.u(5.5)
		fill := colorLine
		if h == graph.DiamondHollow {
			fill = l.labelBackground()
		}
		l.sc.Add(scene.Item{Kind: scene.Polygon, Layer: scene.LayerActivation, Role: "arrowhead",
			Points: []scene.Point{at(0, 0), at(a/2, hw), at(a, 0), at(a/2, -hw)}, Fill: fill, Stroke: colorLine, StrokeWidth: 1.5})
		return a
	case graph.OpenArrow:
		// Asocjacja skierowana i zależność: otwarty grot z dwóch kresek, linia dochodzi do pola.
		a, hw := l.u(11), l.u(6)
		for _, side := range []float64{-1, 1} {
			p, q := at(0, 0), at(a, side*hw)
			l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerActivation, Role: "arrowhead",
				X: p.X, Y: p.Y, X2: q.X, Y2: q.Y, Stroke: colorLine, StrokeWidth: 1.5})
		}
		return 0
	case graph.CrossHead:
		// Krzyżyk stoi tuż przy polu, a linia kończy się w jego środku.
		r := l.u(5)
		for _, s := range []float64{-1, 1} {
			a, b := at(l.u(8)-r, s*r), at(l.u(8)+r, -s*r)
			l.sc.Add(scene.Item{Kind: scene.Line, Layer: scene.LayerActivation, Role: "arrowhead",
				X: a.X, Y: a.Y, X2: b.X, Y2: b.Y, Stroke: colorLine, StrokeWidth: 1.5})
		}
	}
	return 0
}

func (l *layouter) labelBackground() string {
	if l.bg != "" {
		return l.bg
	}
	return "" // tło rysunku: podkład scene.Item.Knockout
}

// drawLabel rysuje etykietę krawędzi z podkładem w kolorze tła.
func (l *layouter) drawLabel(lines []string, x, y float64) {
	p := l.point(x, y)
	tw, th := l.textSize(lines)
	l.sc.Add(scene.Item{Kind: scene.Rect, Layer: scene.LayerLabelBackground, Role: "edge-label-background",
		X: p.X - tw/2 - l.u(4), Y: p.Y - th/2, W: tw + 2*l.u(4), H: th, Fill: l.labelBackground(), Knockout: l.labelBackground() == ""})
	l.textBlock(lines, p.X, p.Y, "edge-label")
}

type routePoint struct{ x, y float64 }

// straightTolerance: odcinek, którego końce różnią się w poprzek o mniej, jest rysowany jako prosty.
// Różnice rzędu piksela biorą się z zaokrągleń położeń i dawałyby widoczny, bezsensowny uskok.
const straightTolerance = 2.5

// inset mówi, o ile brzeg kształtu jest bliżej środka pola niż krawędź jego prostokąta
// w miejscu przesuniętym o off od osi: romb i koło zwężają się ku bokom.
func inset(it *item, off float64) float64 {
	if it.kind != kindNode || off == 0 {
		return 0
	}
	half := it.nodeW() / 2
	switch it.node.Shape {
	case graph.Rhombus, graph.Choice:
		return it.h / 2 * math.Min(math.Abs(off)/half, 1)
	case graph.Circle, graph.DoubleCircle:
		r := it.h / 2
		return r - math.Sqrt(math.Max(r*r-off*off, 0))
	case graph.UseCase:
		k := math.Min(math.Abs(off)/half, 1)
		return it.h / 2 * (1 - math.Sqrt(1-k*k))
	}
	return 0
}

// route zwraca punkty krawędzi od górnego końca do dolnego. Koniec leżący głębiej, w podgrafie,
// jest prowadzony odcinkiem z układu tego podgrafu: od pola do punktu na ramce albo odwrotnie.
func (l *layouter) route(e *ledge) []routePoint {
	if e.flat {
		// LAY-027: od boku pola do boku pola, w poprzek, na wysokości środków obu pól.
		dir := 1.0
		if e.v.x < e.u.x {
			dir = -1
		}
		return []routePoint{{e.u.nodeX() + dir*e.u.nodeW()/2, e.u.y}, {e.v.nodeX() - dir*e.v.nodeW()/2, e.v.y}}
	}
	l.alignChain(e)
	var pts []routePoint
	switch {
	case e.upperCont != nil:
		pts = l.route(e.upperCont)
	case e.u.kind == kindPort:
		border := e.lv.offsetY
		pts = append(pts, l.crossing(e.lv, routePoint{e.u.x, border}))
		if e.u.y-border > 0.5 {
			pts = append(pts, l.crossing(e.lv, routePoint{e.u.x, e.u.y}))
		}
	case e.sideExit != 0:
		// Początek w bocznym wierzchołku; drugi punkt, pod miejscem skrętu, dopisuje koniec funkcji.
		pts = append(pts, routePoint{e.u.nodeX() + e.sideExit*e.u.nodeW()/2, e.u.y})
	default:
		x := e.u.nodeX() + e.upperPort
		pts = append(pts, routePoint{x, e.u.y + e.u.h/2 - inset(e.u, e.upperPort)})
		// Pole niższe niż jego warstwa: krawędź biegnie prosto do granicy warstwy, żeby nie skręcać
		// obok wyższych sąsiadów.
		if (e.u.band-e.u.h)/2 > l.u(12) {
			pts = append(pts, routePoint{x, e.u.y + e.u.band/2})
		}
	}
	for _, d := range e.chain {
		lo, hi := l.dummyRoom(e.lv, d)
		if d.band > 0 {
			pts = append(pts, l.movable(routePoint{d.x, d.y - d.band/2}, lo, hi), l.movable(routePoint{d.x, d.y + d.band/2}, lo, hi))
		} else {
			pts = append(pts, l.movable(routePoint{d.x, d.y}, lo, hi))
		}
	}
	switch {
	case e.sideEntry != 0:
		// LAY-032: wejście w bok pola, na wysokości jego środka.
		pts = append(pts, routePoint{pts[len(pts)-1].x, e.v.y}, routePoint{e.v.nodeX() + e.sideEntry*e.v.nodeW()/2, e.v.y})
	case e.lowerCont != nil:
		pts = append(pts, l.route(e.lowerCont)...)
	case e.v.kind == kindPort:
		border := e.lv.offsetY + e.lv.h
		if border-e.v.y > 0.5 {
			pts = append(pts, l.crossing(e.lv, routePoint{e.v.x, e.v.y}))
		}
		pts = append(pts, l.crossing(e.lv, routePoint{e.v.x, border}))
	default:
		x := e.v.nodeX() + e.lowerPort
		// Tylko gdy między granicą warstwy a polem mieści się grot; inaczej skrócenie o grot cofnęłoby
		// koniec krawędzi za ten punkt.
		if (e.v.band-e.v.h)/2 > l.u(12) {
			pts = append(pts, routePoint{x, e.v.y - e.v.band/2})
		}
		pts = append(pts, routePoint{x, e.v.y - e.v.h/2 + inset(e.v, e.lowerPort)})
	}
	if e.sideExit != 0 && e.upperCont == nil && len(pts) > 1 {
		turn := routePoint{pts[1].x, e.u.y + math.Max(e.u.band, e.u.h)/2}
		pts = append(pts[:1], append([]routePoint{turn}, pts[1:]...)...)
	}
	return pts
}

// drawEdge rysuje krawędź: w paśmie warstwy biegnie prosto, między pasmami łagodnym łukiem.
// edgeRoute to przebieg jednej krawędzi przygotowany do rysowania.
type edgeRoute struct {
	e                   *ledge
	pts                 []routePoint // punkty przebiegu, skrócone o zakończenia
	top, bottom         routePoint   // końce przy polach, przed skróceniem
	topHead, bottomHead graph.Head
	track               map[int]float64   // położenie odcinka poprzecznego dla odcinka o danym numerze
	hops                map[int][]float64 // miejsca na odcinku poprzecznym, w których krawędź przeskakuje nad inną
	// runHops: to samo dla odcinków wzdłuż osi warstw; klucz to numer odcinka i jego część
	// (0: przed odcinkiem poprzecznym albo cały odcinek prosty, 1: za odcinkiem poprzecznym).
	runHops map[[2]int][]float64
	side    bool // pierwszy odcinek wychodzi w poprzek z bocznego wierzchołka rombu
	sideIn  bool // LAY-032: ostatni odcinek wchodzi w poprzek w bok pola
	flat    bool // LAY-027: cała krawędź to jeden odcinek w poprzek, w jednej warstwie
	// labelAt: środek etykiety postawionej na odcinku poziomym (LAY-031); nil, gdy etykieta stoi
	// w swojej warstwie.
	labelAt  *routePoint
	labelJog int // numer odcinka z zakrętem, na którego części poziomej stoi etykieta; −1: inny odcinek
	order    int // kolejność rysowania: krawędź późniejsza przeskakuje nad wcześniejszą
}

// findHops wyznacza przecięcia krawędzi łamanych: odcinek poprzeczny jednej krawędzi z odcinkiem
// biegnącym wzdłuż osi warstw innej. W takim miejscu odcinek poprzeczny dostaje półokrągły mostek,
// jak na rysunku technicznym, żeby przecięcia nie pomylić z połączeniem.
func (l *layouter) findHops(routes []*edgeRoute) {
	type along struct {
		r         *edgeRoute
		key       [2]int
		x, y0, y1 float64
	}
	var runs []along
	for k, r := range routes {
		r.order, r.hops, r.runHops = k, map[int][]float64{}, map[[2]int][]float64{}
		for i := 0; i+1 < len(r.pts); i++ {
			a, b := r.pts[i], r.pts[i+1]
			if mid, ok := r.track[i]; ok {
				runs = append(runs, along{r, [2]int{i, 0}, a.x, a.y, mid}, along{r, [2]int{i, 1}, b.x, mid, b.y})
			} else {
				runs = append(runs, along{r, [2]int{i, 0}, a.x, a.y, b.y})
			}
		}
	}
	h, corner := l.u(6), l.u(8)
	// Odcinki wzdłuż osi posortowane po x: odcinek poprzeczny przegląda tylko te w swoim zasięgu, a nie
	// wszystkie (wejście z fuzzingu: tysiące odcinków, kwadrat ich liczby). Kolejność dopisywania
	// mostków nie ma znaczenia, bo thin je sortuje. Odcinki z x równym NaN (nieporównywalne) są
	// sprawdzane zawsze, jak dotąd.
	var odd []along
	sorted := runs[:0:0]
	for _, v := range runs {
		if v.x != v.x {
			odd = append(odd, v)
		} else {
			sorted = append(sorted, v)
		}
	}
	sort.SliceStable(sorted, func(i, k int) bool { return sorted[i].x < sorted[k].x })
	for _, r := range routes {
		for i := 0; i+1 < len(r.pts); i++ {
			mid, ok := r.track[i]
			if !ok {
				continue
			}
			lo, hi := math.Min(r.pts[i].x, r.pts[i+1].x), math.Max(r.pts[i].x, r.pts[i+1].x)
			check := func(v along) {
				// Mostek potrzebuje miejsca: z dala od narożników obu krawędzi.
				if v.r == r || v.x < lo+corner+h || v.x > hi-corner-h || mid < v.y0+corner+h || mid > v.y1-corner-h {
					return
				}
				if r.order > v.r.order {
					r.hops[i] = append(r.hops[i], v.x)
				} else {
					v.r.runHops[v.key] = append(v.r.runHops[v.key], mid)
				}
			}
			from := lo + corner + h
			if from != from {
				// Zasięg nieporównywalny: jak dotąd, każdy odcinek.
				for _, v := range sorted {
					check(v)
				}
			} else {
				for k := sort.Search(len(sorted), func(k int) bool { return sorted[k].x >= from }); k < len(sorted) && !(sorted[k].x > hi-corner-h); k++ {
					check(sorted[k])
				}
			}
			for _, v := range odd {
				check(v)
			}
		}
	}
	// Mostki w kolejności wzdłuż odcinka; zbyt bliskie siebie zlewają się w jeden.
	thin := func(at []float64) []float64 {
		sort.Float64s(at)
		kept := at[:0]
		for _, x := range at {
			if len(kept) == 0 || x-kept[len(kept)-1] > 2*h+l.u(2) {
				kept = append(kept, x)
			}
		}
		return kept
	}
	for _, r := range routes {
		for i, at := range r.hops {
			r.hops[i] = thin(at)
		}
		for k, at := range r.runHops {
			r.runHops[k] = thin(at)
		}
	}
}

// headLength mówi, o ile zakończenie skraca linię krawędzi.
func (l *layouter) headLength(h graph.Head) float64 {
	switch h {
	case graph.ArrowHead:
		return l.u(12) * 0.7
	case graph.CircleHead:
		return l.u(9)
	case graph.CrossHead:
		return l.u(8) // linia kończy się w środku krzyżyka
	case graph.Triangle:
		return l.u(14)
	case graph.DiamondFilled, graph.DiamondHollow:
		return l.u(18)
	}
	return 0
}

// headReach zwraca, jak daleko od pola sięga rysunek grotu albo znacznika liczności h (headAt).
func (l *layouter) headReach(h graph.Head) float64 {
	switch h {
	case graph.ArrowHead:
		return l.u(12)
	case graph.CircleHead:
		return l.u(9)
	case graph.CrossHead, graph.OnlyOne:
		return l.u(13)
	case graph.ZeroOrOne:
		return l.u(21)
	case graph.OneOrMore:
		return l.u(16)
	case graph.ZeroOrMore:
		return l.u(24)
	case graph.Triangle:
		return l.u(14)
	case graph.DiamondFilled, graph.DiamondHollow:
		return l.u(18)
	case graph.OpenArrow:
		return l.u(11)
	}
	return 0
}

// headPad zwraca zapas toru odcinka poprzecznego od punktu, w którym linia zaczyna się przy grocie h:
// za rysunkiem grotu mieści się narożnik (u(8)) albo mostek (u(6)) i jeszcze kawałek prostej linii,
// żeby zakręt nie zlewał się z kreskami znacznika liczności ani z otwartym grotem. Najmniej u(18),
// jak dotąd przy grotach, które linia kończy w swoim wnętrzu.
func (l *layouter) headPad(h graph.Head) float64 {
	if h == "" || h == graph.NoHead {
		return l.u(7)
	}
	return math.Max(l.u(18), l.headReach(h)-l.headLength(h)+l.u(14))
}

// assignTracks rozdziela odcinki poprzeczne krawędzi łamanych na tory. Odcinki leżące w tym samym
// odstępie między warstwami, których zakresy się pokrywają, dostają różne tory, w kolejności,
// która nie dodaje przecięć: przy biegu w stronę +x krawędź zaczynająca się wcześniej skręca
// później (bliżej następnej warstwy), przy biegu w stronę −x odwrotnie.
func (l *layouter) assignTracks(routes []*edgeRoute) {
	type jog struct {
		r      *edgeRoute
		seg    int
		a, b   routePoint
		lo, hi float64
		track  int
		// Zapas od końców odcinka: przy grocie większy, żeby między narożnikiem a grotem został
		// kawałek prostej linii, a grot nie siedział tuż przy zakręcie.
		padA, padB float64
	}
	var jogs []*jog
	for _, r := range routes {
		r.track = map[int]float64{}
		if r.flat {
			r.track[0] = r.pts[0].y // odcinek poprzeczny na wysokości pól, poza odstępem warstw
			continue
		}
		for i := 0; i+1 < len(r.pts); i++ {
			a, b := r.pts[i], r.pts[i+1]
			if i == 0 && r.side {
				r.track[0] = a.y // odcinek poprzeczny na wysokości wierzchołka, poza odstępem warstw
				continue
			}
			if i+2 == len(r.pts) && r.sideIn {
				r.track[i] = b.y // odcinek poprzeczny na wysokości środka pola, poza odstępem warstw
				continue
			}
			if math.Abs(a.x-b.x) >= straightTolerance {
				j := &jog{r: r, seg: i, a: a, b: b, lo: math.Min(a.x, b.x) - l.u(5), hi: math.Max(a.x, b.x) + l.u(5), padA: l.u(7), padB: l.u(7)}
				if i == 0 {
					j.padA = l.headPad(r.topHead)
				}
				if i+2 == len(r.pts) {
					j.padB = l.headPad(r.bottomHead)
				}
				jogs = append(jogs, j)
			}
		}
	}
	// Groty krawędzi, które przy polu biegną prosto w poprzek odstępu warstw: odcinek poprzeczny innej
	// krawędzi przechodzący przez taką linię trzyma się z dala od grotu tak samo jak od własnego.
	type mark struct {
		r    *edgeRoute
		x, y float64
		pad  float64
		top  bool
	}
	var marks []mark
	for _, r := range routes {
		n := len(r.pts)
		if r.flat || n < 2 {
			continue
		}
		if a, b := r.pts[0], r.pts[1]; !r.side && math.Abs(a.x-b.x) < straightTolerance && r.topHead != "" && r.topHead != graph.NoHead {
			marks = append(marks, mark{r, a.x, a.y, l.headPad(r.topHead), true})
		}
		if a, b := r.pts[n-2], r.pts[n-1]; !r.sideIn && math.Abs(a.x-b.x) < straightTolerance && r.bottomHead != "" && r.bottomHead != graph.NoHead {
			marks = append(marks, mark{r, b.x, b.y, l.headPad(r.bottomHead), false})
		}
	}
	sort.SliceStable(jogs, func(i, k int) bool { return jogs[i].a.y < jogs[k].a.y })
	for start := 0; start < len(jogs); {
		// Grupa odcinków z jednego odstępu między warstwami: ich zakresy wzdłuż osi warstw się pokrywają.
		end, maxA, minB := start+1, jogs[start].a.y, jogs[start].b.y
		for end < len(jogs) && jogs[end].a.y < minB-1 {
			maxA, minB = math.Max(maxA, jogs[end].a.y), math.Min(minB, jogs[end].b.y)
			end++
		}
		group := append([]*jog(nil), jogs[start:end]...)
		start = end
		sort.SliceStable(group, func(i, k int) bool {
			p, q := group[i], group[k]
			pr, qr := p.b.x > p.a.x, q.b.x > q.a.x
			switch {
			case pr != qr:
				return pr
			case pr && p.a.x != q.a.x:
				return p.a.x < q.a.x
			case pr:
				return p.b.x < q.b.x
			case p.a.x != q.a.x:
				return p.a.x > q.a.x
			}
			return p.b.x > q.b.x
		})
		tracks := 1
		for i, j := range group {
			for _, prev := range group[:i] {
				m := l.u(5)
				if (prev.b.x > prev.a.x) != (j.b.x > j.a.x) {
					m = 0 // odcinki rozchodzące się w przeciwne strony mogą leżeć na jednej wysokości
				}
				if prev.lo+l.u(5)-m < j.hi-l.u(5)+m && j.lo+l.u(5)-m < prev.hi-l.u(5)+m {
					j.track = max(j.track, prev.track+1)
				}
			}
			tracks = max(tracks, j.track+1)
		}
		// Odcinek, który zaczyna się w osi, w której inny się kończy, biegnie wyżej od niego: inaczej
		// zejście jednej krawędzi i dojście drugiej leżą na sobie i wyglądają jak połączenie pól.
		for round := 0; round < 2*len(group); round++ {
			changed := false
			for _, p := range group {
				for _, q := range group {
					if p != q && math.Abs(p.a.x-q.b.x) < straightTolerance && p.track <= q.track {
						p.track = q.track + 1
						changed = true
					}
				}
			}
			for i, j := range group {
				for _, prev := range group[:i] {
					m := l.u(5)
					if (prev.b.x > prev.a.x) != (j.b.x > j.a.x) {
						m = 0
					}
					if prev.lo+l.u(5)-m < j.hi-l.u(5)+m && j.lo+l.u(5)-m < prev.hi-l.u(5)+m && j.track == prev.track {
						j.track++
						changed = true
					}
				}
			}
			if !changed {
				break
			}
		}
		// Numery torów bez luk: podnoszenie toru wyżej od innego może zostawić tor, na którym nic
		// nie biegnie, a wtedy zajęte tory stoją niepotrzebnie blisko siebie.
		used := map[int]bool{}
		for _, j := range group {
			used[j.track] = true
		}
		var numbers []int
		for n := range used {
			numbers = append(numbers, n)
		}
		sort.Ints(numbers)
		dense := map[int]int{}
		for i, n := range numbers {
			dense[n] = i
		}
		for _, j := range group {
			j.track = dense[j.track]
		}
		tracks = len(numbers)
		lo, hi := maxA+l.u(7), minB-l.u(7)
		for _, j := range group {
			lo, hi = math.Max(lo, j.a.y+j.padA), math.Min(hi, j.b.y-j.padB)
		}
		for _, m := range marks {
			// Grot przy polu z tego odstępu, na linii, którą przecina któryś z odcinków grupy.
			if m.y < maxA-l.u(30) || m.y > minB+l.u(30) || (m.top && m.y > maxA+1) || (!m.top && m.y < minB-1) {
				continue
			}
			for _, j := range group {
				if j.r != m.r && m.x > math.Min(j.a.x, j.b.x) && m.x < math.Max(j.a.x, j.b.x) {
					if m.top {
						lo = math.Max(lo, m.y+m.pad)
					} else {
						hi = math.Min(hi, m.y-m.pad)
					}
					break
				}
			}
		}
		// Odcinki biegnące w przeciwne strony, których zakresy się pokrywają, przecinają się z zejściem
		// drugiej krawędzi: górny tor odsuwa się od pól tak, żeby przecięcie leżało dalej od nich niż
		// mostek z narożnikiem (LAY-003), o ile tory mają przy tym między sobą tyle samo miejsca.
		if tracks > 1 {
			crossing := false
			for _, p := range group {
				for _, q := range group {
					pr, qr := p.b.x > p.a.x, q.b.x > q.a.x
					if pr && !qr && p.lo+l.u(5) < q.hi-l.u(5) && q.lo+l.u(5) < p.hi-l.u(5) {
						crossing = true
					}
				}
			}
			if bridge := maxA + l.u(14); crossing && bridge > lo && hi-bridge >= float64(tracks-1)*l.u(14) {
				lo = bridge
			}
		}
		if hi < lo {
			// Za mało miejsca na zapasy przy narożnikach i grotach: tory zajmują cały odstęp, żeby
			// odcinki różnych krawędzi nie wypadły na jednej wysokości.
			lo, hi = maxA+l.u(3), minB-l.u(3)
			if hi < lo || tracks == 1 {
				lo, hi = (maxA+minB)/2, (maxA+minB)/2
			}
		}
		step := 0.0
		if tracks > 1 {
			// Tory są na tyle daleko od siebie, żeby mostek zmieścił się obok narożnika sąsiedniej krawędzi.
			step = math.Min(l.u(20), (hi-lo)/float64(tracks-1))
		}
		for _, j := range group {
			// Tor zerowy leży najbliżej następnej warstwy.
			j.r.track[j.seg] = (lo+hi)/2 + (float64(tracks-1)/2-float64(j.track))*step
		}
	}
}

// drawEdge rysuje krawędź: w paśmie warstwy biegnie prosto; między pasmami skręca dwoma kątami
// prostymi z zaokrąglonymi narożnikami albo, na życzenie, łagodnym łukiem.
func (l *layouter) drawEdge(route *edgeRoute) {
	r := route
	e, pts := r.e, r.pts
	from := len(l.sc.Items)
	defer func() { l.repaint(from, len(l.sc.Items), e.e.Paint, colorLine) }()
	if r.flat {
		l.drawFlatEdge(r)
		return
	}
	l.headAt(r.topHead, r.top.x, r.top.y, 0, -1)
	if r.sideIn {
		dir := 1.0
		if r.bottom.x < pts[len(pts)-2].x {
			dir = -1
		}
		l.headAt(r.bottomHead, r.bottom.x, r.bottom.y, dir, 0)
	} else {
		l.headAt(r.bottomHead, r.bottom.x, r.bottom.y, 0, 1)
	}
	// Opisy przy końcach (liczność): obok linii, tuż przy polu.
	topLabel, bottomLabel := e.e.StartLabel, e.e.EndLabel
	if e.rev {
		topLabel, bottomLabel = bottomLabel, topLabel
	}
	for _, end := range []struct {
		text string
		at   routePoint
		dir  float64
	}{{topLabel, r.top, 1}, {bottomLabel, r.bottom, -1}} {
		if end.text == "" {
			continue
		}
		w := l.width(end.text)
		p := l.point(end.at.x+l.u(8)+w/2, end.at.y+end.dir*l.u(13))
		if !l.vertical {
			p = l.point(end.at.x+l.u(13), end.at.y+end.dir*(l.u(8)+w/2))
		}
		l.sc.Add(scene.Item{Kind: scene.Text, Layer: scene.LayerLabel, Role: "edge-end-label", X: p.X, Y: p.Y + 0.35*l.fs,
			W: w, H: l.lh, Text: end.text, Anchor: "middle", Fill: colorText})
	}

	segments := []scene.Segment{{Cmd: 'M', To: l.point(pts[0].x, pts[0].y)}}
	// run prowadzi krawędź wzdłuż osi warstw do punktu (x, y), z mostkami nad krawędziami
	// narysowanymi wcześniej, które w tym miejscu biegną w poprzek.
	run := func(x, y float64, key [2]int) {
		const q = 0.55
		hh := l.u(6)
		for _, at := range route.runHops[key] {
			segments = append(segments,
				scene.Segment{Cmd: 'L', To: l.point(x, at-hh)},
				scene.Segment{Cmd: 'C', C1: l.point(x-hh*q, at-hh), C2: l.point(x-hh, at-hh*q), To: l.point(x-hh, at)},
				scene.Segment{Cmd: 'C', C1: l.point(x-hh, at+hh*q), C2: l.point(x-hh*q, at+hh), To: l.point(x, at+hh)})
		}
		segments = append(segments, scene.Segment{Cmd: 'L', To: l.point(x, y)})
	}
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		if i == 0 && route.side {
			// Wyjście z bocznego wierzchołka: w poprzek do miejsca skrętu, jeden narożnik, dalej prosto.
			dir := 1.0
			if b.x < a.x {
				dir = -1
			}
			rad := math.Max(0, math.Min(l.u(8), math.Min(math.Abs(b.x-a.x)/2, b.y-a.y)))
			hops := append([]float64(nil), route.hops[0]...)
			if dir < 0 {
				sort.Sort(sort.Reverse(sort.Float64Slice(hops)))
			}
			for _, x := range hops {
				const q = 0.55
				hh := l.u(6)
				segments = append(segments,
					scene.Segment{Cmd: 'L', To: l.point(x-dir*hh, a.y)},
					scene.Segment{Cmd: 'C', C1: l.point(x-dir*hh, a.y-hh*q), C2: l.point(x-dir*hh*q, a.y-hh), To: l.point(x, a.y-hh)},
					scene.Segment{Cmd: 'C', C1: l.point(x+dir*hh*q, a.y-hh), C2: l.point(x+dir*hh, a.y-hh*q), To: l.point(x+dir*hh, a.y)})
			}
			const k = 0.45
			segments = append(segments,
				scene.Segment{Cmd: 'L', To: l.point(b.x-dir*rad, a.y)},
				scene.Segment{Cmd: 'C', C1: l.point(b.x-dir*rad*k, a.y), C2: l.point(b.x, a.y+rad*k), To: l.point(b.x, a.y+rad)})
			run(b.x, b.y, [2]int{0, 1})
			continue
		}
		if math.Abs(a.x-b.x) < straightTolerance {
			run(b.x, b.y, [2]int{i, 0})
			continue
		}
		if i+2 == len(pts) && route.sideIn {
			// LAY-032: wejście w bok pola: prosto do wysokości jego środka, jeden narożnik, w poprzek do grotu.
			dir := 1.0
			if b.x < a.x {
				dir = -1
			}
			rad := math.Max(0, math.Min(l.u(8), math.Min(math.Abs(b.x-a.x)/2, b.y-a.y)))
			const k = 0.45
			run(a.x, b.y-rad, [2]int{i, 0})
			segments = append(segments,
				scene.Segment{Cmd: 'C', C1: l.point(a.x, b.y-rad*k), C2: l.point(a.x+dir*rad*k, b.y), To: l.point(a.x+dir*rad, b.y)})
			hops := append([]float64(nil), route.hops[i]...)
			if dir < 0 {
				sort.Sort(sort.Reverse(sort.Float64Slice(hops)))
			}
			for _, x := range hops {
				const q = 0.55
				hh := l.u(6)
				segments = append(segments,
					scene.Segment{Cmd: 'L', To: l.point(x-dir*hh, b.y)},
					scene.Segment{Cmd: 'C', C1: l.point(x-dir*hh, b.y-hh*q), C2: l.point(x-dir*hh*q, b.y-hh), To: l.point(x, b.y-hh)},
					scene.Segment{Cmd: 'C', C1: l.point(x+dir*hh*q, b.y-hh), C2: l.point(x+dir*hh, b.y-hh*q), To: l.point(x+dir*hh, b.y)})
			}
			segments = append(segments, scene.Segment{Cmd: 'L', To: l.point(b.x, b.y)})
			continue
		}
		mid := (a.y + b.y) / 2
		if l.o.CurvedEdges {
			segments = append(segments, scene.Segment{Cmd: 'C', C1: l.point(a.x, mid), C2: l.point(b.x, mid), To: l.point(b.x, b.y)})
			continue
		}
		if y, ok := r.track[i]; ok {
			mid = y
		}
		r := math.Max(0, math.Min(l.u(8), math.Min(math.Abs(b.x-a.x)/2, math.Min(mid-a.y, b.y-mid))))
		dir := 1.0
		if b.x < a.x {
			dir = -1
		}
		// Narożnik to ćwiartka okręgu przybliżona krzywą: punkty kontrolne w 0,55 promienia od końców.
		const k = 0.45
		run(a.x, mid-r, [2]int{i, 0})
		segments = append(segments,
			scene.Segment{Cmd: 'C', C1: l.point(a.x, mid-r*k), C2: l.point(a.x+dir*r*k, mid), To: l.point(a.x+dir*r, mid)})
		// Mostki nad krawędziami, które ten odcinek przecina: półokrąg z dwóch ćwiartek.
		hops := append([]float64(nil), route.hops[i]...)
		if dir < 0 {
			sort.Sort(sort.Reverse(sort.Float64Slice(hops)))
		}
		for _, x := range hops {
			const h, q = 6.0, 0.55
			hh := l.u(h)
			segments = append(segments,
				scene.Segment{Cmd: 'L', To: l.point(x-dir*hh, mid)},
				scene.Segment{Cmd: 'C', C1: l.point(x-dir*hh, mid-hh*q), C2: l.point(x-dir*hh*q, mid-hh), To: l.point(x, mid-hh)},
				scene.Segment{Cmd: 'C', C1: l.point(x+dir*hh*q, mid-hh), C2: l.point(x+dir*hh, mid-hh*q), To: l.point(x+dir*hh, mid)})
		}
		segments = append(segments,
			scene.Segment{Cmd: 'L', To: l.point(b.x-dir*r, mid)},
			scene.Segment{Cmd: 'C', C1: l.point(b.x-dir*r*k, mid), C2: l.point(b.x, mid+r*k), To: l.point(b.x, mid+r)})
		run(b.x, b.y, [2]int{i, 1})
	}
	width, dash := l.strokeOf(e.e)
	l.sc.Add(scene.Item{Kind: scene.Path, Layer: scene.LayerLifeline, Role: "edge", Segments: segments,
		Stroke: colorLine, StrokeWidth: width, Dash: dash})
	if e.label != nil {
		if route.labelAt != nil {
			l.drawLabel(e.label.text, route.labelAt.x, route.labelAt.y)
		} else {
			// Etykieta stoi na linii, tak jak ją narysowano: punkt pośredni mógł zostać wyprostowany
			// o zaokrąglenie, a przesunięcie poniżej progu prostego odcinka nie jest widoczne jako
			// odsunięcie od sąsiada, za to jako etykieta obok linii.
			x, shift := e.label.x, e.label.textShift
			if math.Abs(shift) < straightTolerance {
				shift = 0
			}
			for i := 0; i+1 < len(pts); i++ {
				a, b := pts[i], pts[i+1]
				if a.x == b.x && math.Abs(a.x-x) < straightTolerance && (a.y-e.label.y)*(b.y-e.label.y) <= 0 {
					x = a.x
					break
				}
			}
			l.drawLabel(e.label.text, x+shift, e.label.y)
		}
	}
}

// drawLoop rysuje krawędź węzła do samego siebie po stronie +x pola.
func (l *layouter) drawLoop(it *item, e *graph.Edge, at loopPlace) {
	if e.Style == graph.Invisible {
		return
	}
	from := len(l.sc.Items)
	defer func() { l.repaint(from, len(l.sc.Items), e.Paint, colorLine) }()
	edge := it.nodeX() + it.nodeW()/2
	dy := at.dy
	reach := l.u(30)
	y0, y1 := it.y-dy, it.y+dy
	startX := edge + l.headAt(e.StartHead, edge, y0, -1, 0)
	endX := edge + l.headAt(e.EndHead, edge, y1, -1, 0)
	out := edge + at.out
	segments := []scene.Segment{
		{Cmd: 'M', To: l.point(startX, y0)},
		{Cmd: 'L', To: l.point(out, y0)},
		{Cmd: 'C', C1: l.point(out+reach, y0), C2: l.point(out+reach, y1), To: l.point(out, y1)},
		{Cmd: 'L', To: l.point(endX, y1)},
	}
	width, dash := l.strokeOf(e)
	l.sc.Add(scene.Item{Kind: scene.Path, Layer: scene.LayerLifeline, Role: "edge", Segments: segments,
		Stroke: colorLine, StrokeWidth: width, Dash: dash})
	if len(e.Label) > 0 {
		lines := l.wrap(e.Label, l.u(l.baseWrap())*l.narrow())
		w, _ := l.abstract(l.textSize(lines))
		l.drawLabel(lines, edge+at.label+w/2, it.y)
	}
}

// marked mówi, czy krawędź ma zakończenie (grot, kółko, liczność) przy którymś końcu.
func marked(e *graph.Edge) bool {
	return (e.StartHead != "" && e.StartHead != graph.NoHead) || (e.EndHead != "" && e.EndHead != graph.NoHead)
}

// loopPlace to położenie pętli własnej względem boku pola po stronie +x (osie abstrakcyjne): połowa
// rozstawu nóg, początek łuku i lewy brzeg podpisu.
type loopPlace struct{ dy, out, label float64 }

// loopPlaces rozmieszcza pętle własne pola. Pierwsza stoi tuż przy boku, a jej podpis za łukiem. Każda
// następna zaczyna łuk za podpisem poprzedniej, a jej nogi biegną nad i pod podpisami wcześniejszych
// pętli, więc łuki i podpisy się nie nakładają. Zwraca też miejsce potrzebne po stronie +x i połowę
// wysokości pola, przy której nogi wszystkich pętli mieszczą się na boku.
func (l *layouter) loopPlaces(it *item, loops []*graph.Edge) (places []loopPlace, extra, half float64) {
	var prev loopPlace
	var prevW, tallest float64
	for i, e := range loops {
		w, h := 0.0, 0.0
		if len(e.Label) > 0 {
			w, h = l.abstract(l.textSize(l.wrap(e.Label, l.u(l.baseWrap())*l.narrow())))
		}
		at := loopPlace{dy: math.Min(l.u(8), it.h/4), out: l.u(12), label: l.u(40)}
		if i > 0 {
			at.out = math.Max(prev.label+prevW, prev.out+l.u(30)) + l.u(6)
			at.label = at.out + l.u(28)
			step := l.u(3)
			if marked(e) || marked(loops[i-1]) {
				step = l.u(10) // groty i liczności sąsiednich nóg nie zachodzą na siebie
			}
			at.dy = math.Max(prev.dy+step, tallest/2+l.u(8)) // podkład podpisu ma margines u(4)
			half = math.Max(half, at.dy+l.u(6))
		}
		places = append(places, at)
		end := at.label
		if w > 0 {
			end += w + l.u(8)
		}
		extra = math.Max(extra, end)
		prev, prevW, tallest = at, w, math.Max(tallest, h)
	}
	return places, extra, half
}

// bar mówi, czy pole jest belką rozwidlenia albo złączenia.
func bar(it *item) bool {
	return it.kind == kindNode && (it.node.Shape == graph.Fork || it.node.Shape == graph.Join)
}

// subgraphIndex zwraca numer podgrafu w kolejności ze źródła.
func (l *layouter) subgraphIndex(id string) int {
	for i, s := range l.g.Subgraphs {
		if s.ID == id {
			return i
		}
	}
	return 0
}

// crossing zapamiętuje punkt, w którym krawędź przechodzi przez ramkę podgrafu lv: może on przesuwać
// się wzdłuż boku ramki (w jej obrębie), bo na rysunku to tylko miejsce przecięcia linii z ramką.
func (l *layouter) crossing(lv *level, p routePoint) routePoint {
	if l.frameCross == nil {
		l.frameCross = map[routePoint]bool{}
	}
	l.frameCross[p] = true
	return l.movable(p, lv.offsetX+l.u(6), lv.offsetX+lv.w-l.u(6))
}

// movable zapamiętuje punkt krawędzi, który może przesunąć się w poprzek osi warstw w zakresie lo..hi.
func (l *layouter) movable(p routePoint, lo, hi float64) routePoint {
	if l.free == nil {
		l.free = map[routePoint][2]float64{}
	}
	l.free[p] = [2]float64{lo, hi}
	return p
}

// dummyRoom zwraca zakres, w którym punkt pośredni krawędzi może stanąć bez zbliżenia do sąsiadów
// w swojej warstwie bardziej niż zwykły odstęp.
func (l *layouter) dummyRoom(lv *level, d *item) (lo, hi float64) {
	lo, hi = math.Inf(-1), math.Inf(1)
	if d.rank < 0 || d.rank >= len(lv.ranks) {
		return d.x, d.x
	}
	rr := &l.roomRows(lv)[d.rank]
	// Zwykłe porównania zamiast math.Max i math.Min: granica nie bywa ujemnym zerem (odstęp jest
	// dodatni), a NaN przechodzi jak w math.
	for k, x := range rr.x {
		if rr.items[k] == d {
			continue
		}
		if x < d.x {
			if v := rr.right[k]; v > lo || v != v {
				lo = v
			}
		} else if v := rr.left[k]; v < hi || v != v {
			hi = v
		}
	}
	if checkRoom {
		if slo, shi := l.dummyRoomScan(lv, d); !same(slo, lo) || !same(shi, hi) {
			panic("layered: cached room differs from the scan")
		}
	}
	return lo, hi
}

// same mówi, czy dwie liczby są identyczne (także NaN z NaN).
func same(a, b float64) bool { return a == b || a != a && b != b }

// dummyRoomScan to dummyRoom liczone wprost z elementów warstwy; testy porównują z nim pamięć podręczną.
func (l *layouter) dummyRoomScan(lv *level, d *item) (lo, hi float64) {
	lo, hi = math.Inf(-1), math.Inf(1)
	row := lv.ranks[d.rank]
	gap := func(o *item) float64 {
		if o.kind == kindDummy {
			return l.u(10)
		}
		return l.u(8)
	}
	for _, o := range row {
		if o == d {
			continue
		}
		w := o.w
		if o.thin {
			w = l.u(8)
		}
		if o.x < d.x {
			lo = math.Max(lo, o.x+o.textShift+w/2+gap(o))
		} else {
			hi = math.Min(hi, o.x+o.textShift-w/2-gap(o))
		}
	}
	return lo, hi
}

// snapCrossings usuwa drobne uskoki przy przejściu przez ramkę: odcinek w poprzek ramki przesuwa się
// w oś odcinka przed nim albo za nim, jeśli zostaje wtedy mniej drobnych uskoków (zero albo wyraźny
// skręt są dobre), a nowe miejsce leży w obrębie boku ramki.
func (l *layouter) snapCrossings(pts []routePoint) {
	clear := l.u(16)
	small := func(d float64) int {
		if d = math.Abs(d); d > 0.5 && d < clear {
			return 1
		}
		return 0
	}
	for i := 1; i < len(pts)-1; {
		bounds, ok := l.free[pts[i]]
		if !ok {
			i++
			continue
		}
		// Odcinek do przesunięcia: kolejne punkty w jednej osi, wszystkie ruchome; zakres to część
		// wspólna ich zakresów. Przesuwa się tylko odcinek, który przechodzi przez ramkę.
		j, frame := i, l.frameCross[pts[i]]
		for j+1 < len(pts)-1 && pts[j+1].x == pts[i].x {
			b, free := l.free[pts[j+1]]
			if !free {
				break
			}
			bounds = [2]float64{math.Max(bounds[0], b[0]), math.Min(bounds[1], b[1])}
			frame = frame || l.frameCross[pts[j+1]]
			j++
		}
		if !frame {
			i = j + 1
			continue
		}
		x, prev, next := pts[i].x, pts[i-1].x, pts[j+1].x
		// passes mówi, czy przesunięcie do c mija inne przejście przez tę samą ramkę albo się do niego
		// zbliża: kolejność krawędzi na boku ramki ma zostać ta sama.
		passes := func(c float64) bool {
			lo, hi := math.Min(x, c)-l.u(6), math.Max(x, c)+l.u(6)
			for k := i; k <= j; k++ {
				if !l.frameCross[pts[k]] {
					continue
				}
				for q := range l.frameCross {
					if math.Abs(q.y-pts[k].y) < 0.5 && q.x != x && q.x > lo && q.x < hi {
						return true
					}
				}
			}
			return false
		}
		best, worst := x, small(x-prev)+small(next-x)
		for _, c := range []float64{prev, next} {
			if c < bounds[0] || c > bounds[1] || passes(c) {
				continue
			}
			if n := small(c-prev) + small(next-c); n < worst {
				best, worst = c, n
			}
		}
		// Odcinek przed przejściem złożony z samych punktów pośrednich (bez stałego pola) może przesunąć
		// się w oś przejścia: krawędź skręca wtedy raz, przy początku, i dochodzi do ramki prosto.
		if best == x && small(x-prev) == 1 {
			k := i - 1
			for k > 0 && pts[k-1].x == pts[k].x {
				k--
			}
			lo, hi := math.Inf(-1), math.Inf(1)
			movable := k > 0
			for m := k; m < i && movable; m++ {
				b, free := l.free[pts[m]]
				if !free {
					movable = false
					break
				}
				lo, hi = math.Max(lo, b[0]), math.Min(hi, b[1])
			}
			if movable && x >= lo && x <= hi && small(x-pts[k-1].x) == 0 {
				for m := k; m < i; m++ {
					old := pts[m]
					pts[m].x = x
					l.free[pts[m]] = l.free[old]
					delete(l.free, old)
				}
			}
		}
		if best != x {
			for k := i; k <= j; k++ {
				old := pts[k]
				pts[k].x = best
				// Punkt zostaje ruchomy pod nowym położeniem: drugi przebieg może go jeszcze dołączyć.
				l.free[pts[k]] = l.free[old]
				delete(l.free, old)
				if l.frameCross[old] {
					delete(l.frameCross, old)
					l.frameCross[pts[k]] = true
				}
			}
		}
		i = j + 1
	}
}

// withoutTurnBacks usuwa punkt, w którym krawędź zawraca w tej samej osi (np. granica warstwy leży za
// brzegiem pola węższego niż jego warstwa): odcinek biegnie wtedy wprost do następnego punktu.
func withoutTurnBacks(pts []routePoint) []routePoint {
	out := make([]routePoint, 0, len(pts))
	for i, p := range pts {
		if n := len(out); n > 0 && i+1 < len(pts) {
			prev, next := out[n-1], pts[i+1]
			if prev.x == p.x && p.x == next.x && (p.y-prev.y)*(next.y-p.y) < 0 {
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

// drawFlatEdge rysuje płaską krawędź (LAY-027): prosty odcinek w poprzek osi warstw, z mostkami nad
// krawędziami biegnącymi wzdłuż osi, i zakończenia skierowane w boki pól.
func (l *layouter) drawFlatEdge(r *edgeRoute) {
	e := r.e
	from := len(l.sc.Items)
	defer func() { l.repaint(from, len(l.sc.Items), e.e.Paint, colorLine) }()
	a, b := r.pts[0], r.pts[len(r.pts)-1]
	dir := 1.0
	if b.x < a.x {
		dir = -1
	}
	l.headAt(r.topHead, r.top.x, r.top.y, -dir, 0)
	l.headAt(r.bottomHead, r.bottom.x, r.bottom.y, dir, 0)
	segments := []scene.Segment{{Cmd: 'M', To: l.point(a.x, a.y)}}
	hops := append([]float64(nil), r.hops[0]...)
	if dir < 0 {
		sort.Sort(sort.Reverse(sort.Float64Slice(hops)))
	}
	for _, x := range hops {
		const q = 0.55
		hh := l.u(6)
		segments = append(segments,
			scene.Segment{Cmd: 'L', To: l.point(x-dir*hh, a.y)},
			scene.Segment{Cmd: 'C', C1: l.point(x-dir*hh, a.y-hh*q), C2: l.point(x-dir*hh*q, a.y-hh), To: l.point(x, a.y-hh)},
			scene.Segment{Cmd: 'C', C1: l.point(x+dir*hh*q, a.y-hh), C2: l.point(x+dir*hh, a.y-hh*q), To: l.point(x+dir*hh, a.y)})
	}
	segments = append(segments, scene.Segment{Cmd: 'L', To: l.point(b.x, b.y)})
	width, dash := l.strokeOf(e.e)
	l.sc.Add(scene.Item{Kind: scene.Path, Layer: scene.LayerLifeline, Role: "edge", Segments: segments,
		Stroke: colorLine, StrokeWidth: width, Dash: dash})
}

// alignChain (LAY-028) przesuwa punkty pośrednie krawędzi, stojące w jednej osi, w oś punktu
// zaczepienia jednego z końców, jeśli mają tam miejsce: krawędź biegnie wtedy prosto albo skręca
// raz, zamiast zejść z punktu zaczepienia do osi pól i wrócić (np. krawędź wsteczna między polami,
// których boki dzielą inne krawędzie). Punkty stojące już w osi jednego z końców zostają; przesunięte
// trafiają najpierw w oś dolnego końca, potem górnego.
// Etykieta przesuwa się razem z punktami, jeśli mieści się w wolnym miejscu warstwy; punkty w torze
// zostają w jego granicach.
func (l *layouter) alignChain(e *ledge) {
	if len(e.chain) == 0 || e.upperCont != nil || e.lowerCont != nil || e.u.kind != kindNode || e.v.kind != kindNode || e.sideEntry != 0 {
		return
	}
	defer l.widenForLabel(e)
	at, same := e.chain[0].x, true
	for _, d := range e.chain {
		same = same && math.Abs(d.x-at) < straightTolerance
	}
	ux, vx := e.u.nodeX()+e.upperPort, e.v.nodeX()+e.lowerPort
	// Wyjście z bocznego wierzchołka rombu skręca zawsze: oś pierwszego odcinka jest dowolna, byle
	// poziomy odcinek od wierzchołka nie wszedł na sąsiednie pole w rzędzie rombu.
	sideLo, sideHi := math.Inf(-1), math.Inf(1)
	if e.sideExit != 0 {
		ux = math.NaN()
		vertex := e.u.nodeX() + e.sideExit*e.u.nodeW()/2
		if e.sideExit > 0 {
			sideLo = vertex + l.u(16)
		} else {
			sideHi = vertex - l.u(16)
		}
		for _, r := range e.lv.ranks {
			for _, o := range r {
				if o == e.u || o.rank != e.u.rank {
					continue
				}
				if e.sideExit > 0 && o.x > e.u.x {
					sideHi = math.Min(sideHi, o.x+o.textShift-o.w/2-l.u(10))
				}
				if e.sideExit < 0 && o.x < e.u.x {
					sideLo = math.Max(sideLo, o.x+o.textShift+o.w/2+l.u(10))
				}
			}
		}
	}
	// Wspólny zakres osi dla wszystkich punktów: każdy zostaje między swoimi sąsiadami w warstwie
	// (kolejność się nie zmienia, więc nie przybywa przecięć), a punkty w torze zostają w jego
	// granicach. Etykieta nie musi stać na środku linii: linia ma tylko przechodzić przez jej pole,
	// a pole mieścić się w wolnym miejscu warstwy.
	lo, hi := math.Inf(-1), math.Inf(1)
	type box = struct{ lo, hi float64 }
	boxes := map[*item]box{}
	ranges := make([]box, len(e.chain)) // zakres osi linii dla każdego punktu osobno
	for k, d := range e.chain {
		plo, phi := lo, hi
		lo, hi = math.Inf(-1), math.Inf(1)
		rlo, rhi := l.dummyRoom(e.lv, d)
		margin := l.u(8)
		if l.lanes != nil && e.lv == l.levels[""] {
			ln := l.lanes[d.lane]
			rlo, rhi = math.Max(rlo, ln.lo+l.u(4)), math.Min(rhi, ln.hi-l.u(4))
		}
		if d.kind == kindLabel && !d.thin {
			if rhi-rlo < d.w {
				return // etykieta nie mieści się w żadnym położeniu
			}
			boxes[d] = box{rlo, rhi}
			margin = l.u(10)
		}
		lo, hi = math.Max(lo, rlo+margin-l.u(8)), math.Min(hi, rhi-margin+l.u(8))
		if d.kind == kindLabel && !d.thin {
			lo, hi = math.Max(lo, rlo+l.u(10)), math.Min(hi, rhi-l.u(10))
		}
		if k == 0 {
			lo, hi = math.Max(lo, sideLo), math.Min(hi, sideHi)
		}
		ranges[k] = box{lo, hi}
		lo, hi = math.Max(plo, lo), math.Min(phi, hi)
	}
	fits := func(x float64) bool { return x >= lo-0.5 && x <= hi+0.5 }
	move := func(x float64) {
		for _, d := range e.chain {
			d.x, d.textShift = x, 0
			if b, ok := boxes[d]; ok {
				c := math.Max(b.lo+d.w/2, math.Min(b.hi-d.w/2, x))
				d.textShift = c - x
			}
			l.touch(d)
		}
		l.alignEnd(e, x)
	}
	if same {
		for _, x := range []float64{vx, ux} {
			if math.Abs(x-at) < straightTolerance {
				l.alignEnd(e, x) // już w osi jednego z końców; drugi koniec może dojść bez uskoku
				return
			}
		}
	}
	// Najpierw oś dolnego końca: jedyny skręt wypada wtedy przy początku, a grot dochodzi prosto.
	for _, x := range []float64{vx, ux} {
		if fits(x) {
			move(x)
			return
		}
	}
	// Oś tuż obok osi końca (o kilka jednostek, w granicach zakresu): punkt zaczepienia przesuwa się
	// o tyle samo, krawędź biegnie od pola prosto, a przesunięcie jest niewidoczne.
	for k, x := range []float64{vx, ux} {
		c := math.Max(lo, math.Min(hi, x))
		if math.IsNaN(x) || lo > hi || math.Abs(c-x) > l.u(4) {
			continue
		}
		type spot struct{ x, shift float64 }
		saved := make([]spot, len(e.chain))
		for i, d := range e.chain {
			saved[i] = spot{d.x, d.textShift}
		}
		up, lp := e.upperPort, e.lowerPort
		move(c)
		end := e.v.nodeX() + e.lowerPort
		if k == 1 {
			end = e.u.nodeX() + e.upperPort
		}
		if math.Abs(end-c) < straightTolerance {
			return
		}
		for i, d := range e.chain {
			d.x, d.textShift = saved[i].x, saved[i].shift
			l.touch(d)
		}
		e.upperPort, e.lowerPort = up, lp
	}
	if same {
		l.alignEnd(e, at) // punkty nie mają dokąd przejść: końce, które mogą, dochodzą do nich prosto
		return
	}
	// Punkty w różnych osiach (każda warstwa po swojemu, także pod etykietą): ułożenie z najmniejszą
	// liczbą załamań, licząc skręt przy początku i przy końcu; przy remisie zostaje obecne.
	if xs := l.fewestBends(e, ranges, ux, vx); xs != nil {
		for k, d := range e.chain {
			d.x, d.textShift = xs[k], 0
			if b, ok := boxes[d]; ok {
				d.textShift = math.Max(b.lo+d.w/2, math.Min(b.hi-d.w/2, xs[k])) - xs[k]
			}
			l.touch(d)
		}
	}
}

// fewestBends szuka położeń punktów pośrednich krawędzi z najmniejszą liczbą załamań. Kolejne punkty
// tworzą odcinek prosty, dopóki ich zakresy mają część wspólną; odcinki są budowane od dołu, a dolny
// może zostać przy osi dolnego końca (grot dochodzi wtedy prosto) albo sięgać jak najwyżej. Każdy
// odcinek staje jak najbliżej następnego, ale nie o drobny uskok (przejście co najmniej u(16)); górny
// w osi górnego końca, jeśli może. Zwraca nil, gdy żadne ułożenie nie ma mniej załamań niż obecne.
func (l *layouter) fewestBends(e *ledge, ranges []struct{ lo, hi float64 }, ux, vx float64) []float64 {
	n := len(e.chain)
	bends := func(xs []float64) int {
		c, prev := 0, ux
		for _, x := range append(append([]float64(nil), xs...), vx) {
			if !math.IsNaN(prev) && math.Abs(x-prev) >= straightTolerance {
				c++
			}
			prev = x
		}
		return c
	}
	now := make([]float64, n)
	for k, d := range e.chain {
		now[k] = d.x
	}
	for _, r := range ranges {
		if r.lo > r.hi {
			return nil // punkt nie ma żadnego miejsca: zostaje, jak był
		}
	}
	clamp := func(lo, hi, x float64) float64 { return math.Max(lo, math.Min(hi, x)) }
	plan := func(keepV bool) []float64 {
		xs := make([]float64, n)
		end := n
		next := vx
		first := true
		for end > 0 {
			lo, hi := ranges[end-1].lo, ranges[end-1].hi
			from := end - 1
			for from > 0 {
				nlo, nhi := math.Max(lo, ranges[from-1].lo), math.Min(hi, ranges[from-1].hi)
				if nlo > nhi || (first && keepV && (vx < nlo || vx > nhi) && vx >= lo && vx <= hi) {
					break
				}
				lo, hi, from = nlo, nhi, from-1
			}
			x := clamp(lo, hi, next)
			if d := math.Abs(x - next); !first && d >= straightTolerance && d < l.u(16) {
				for _, c := range []float64{next - l.u(16), next + l.u(16)} {
					if c >= lo && c <= hi {
						x = c
						break
					}
				}
			}
			if from == 0 && ux >= lo && ux <= hi && math.Abs(x-next) >= straightTolerance {
				x = ux // górny odcinek w osi górnego końca: jego załamanie i tak jest potrzebne
			}
			for k := from; k < end; k++ {
				xs[k] = x
			}
			next, end, first = x, from, false
		}
		return xs
	}
	best, score := []float64(nil), bends(now)
	for _, keepV := range []bool{true, false} {
		if xs := plan(keepV); bends(xs) < score {
			best, score = xs, bends(xs)
		}
	}
	return best
}

// straightThrough mówi, czy krawędź może biec w osi x prosto od pola do pola: wszystkie jej punkty
// pośrednie stoją w tej osi, a oba końce mogą się w niej zaczepić.
func (l *layouter) straightThrough(e *ledge, x float64) bool {
	for _, d := range e.chain {
		if math.Abs(d.x-x) >= straightTolerance {
			return false
		}
	}
	for _, it := range []*item{e.u, e.v} {
		if it.kind == kindNode && math.Abs(x-it.nodeX()) > l.portRange(it)/2 {
			return false
		}
	}
	return true
}

// alignEnd usuwa uskok przy końcu krawędzi: punkt zaczepienia przesuwa się w oś x jej punktów
// pośrednich, jeśli krawędź jest jedyną na tym boku pola, a oś leży w zasięgu boku.
func (l *layouter) alignEnd(e *ledge, x float64) {
	alone := func(it *item, upper bool) bool {
		n := 0
		for _, o := range e.lv.edges {
			if o.flat || o.e.Style == graph.Invisible {
				continue
			}
			if (upper && o.u == it && o.upperCont == nil) || (!upper && o.v == it && o.lowerCont == nil) {
				n++
			}
		}
		return n == 1
	}
	for _, upper := range []bool{true, false} {
		if upper && e.sideExit != 0 {
			continue
		}
		it, port := e.v, &e.lowerPort
		if upper {
			it, port = e.u, &e.upperPort
		}
		off := x - it.nodeX()
		jog := math.Abs(off - *port)
		// Jedyna krawędź na boku pola nie odchodzi z brzegu, gdy i tak nie pobiegnie prosto do końca.
		if it.kind == kindNode && math.Abs(off) > l.u(4) && !bar(e.u) && !bar(e.v) && !l.straightThrough(e, x) {
			continue
		}
		if jog >= straightTolerance && math.Abs(off) <= l.portRange(it)/2 && alone(it, upper) {
			*port = off
		}
	}
}

// routesWithLabels wyznacza przebiegi krawędzi poziomu pionowego razem z miejscami etykiet (LAY-031).
// Etykieta stoi na odcinku poziomym krawędzi, bo tam czyta się ją najlepiej: najpierw krawędzie są
// prostowane tak, jakby etykiety nie zajmowały miejsca w warstwach, potem każda etykieta szuka
// miejsca na najdłuższym odcinku poziomym swojej krawędzi. Krawędzie, których etykiety nigdzie się
// nie zmieściły, są prostowane jeszcze raz, już z etykietą w warstwie. Nowe przebiegi zmieniają
// odcinki poziome, więc etykieta, która stała w poprzedniej rundzie, może teraz nie znaleźć
// miejsca: wtedy też dostaje miejsce w warstwie i rundę się powtarza. Bez tego etykieta bez
// odcinka i bez miejsca w warstwie stawała na linii pionowej i zachodziła na pola obok.
func (l *layouter) routesWithLabels(lv *level) {
	type spot struct{ x, shift float64 }
	saved := map[*item]spot{}
	for _, e := range lv.edges {
		for _, d := range e.chain {
			saved[d] = spot{d.x, d.textShift}
		}
		if e.label != nil && !e.part {
			e.label.thin = true
			l.touch(e.label)
		}
	}
	// Liczba rund jest ograniczona, bo każda prostuje wszystkie krawędzie od nowa (duże grafy
	// z fuzzingu): przed ostatnią rundą miejsce w warstwie dostają wszystkie etykiety, więc ta
	// runda niczego już nie gubi (etykieta i tak może stanąć na odcinku poziomym).
	const rounds = 4
	for round := 0; ; round++ {
		lv.routes = l.routes(lv)
		l.assignTracks(lv.routes)
		var stray []*item // etykiety bez odcinka i bez miejsca w warstwie
		for _, d := range l.placeLabels(lv) {
			if d.thin {
				stray = append(stray, d)
			}
		}
		if len(stray) == 0 {
			break
		}
		if round == rounds-2 {
			stray = stray[:0]
			for _, r := range lv.routes {
				if d := r.e.label; d != nil && d.thin {
					stray = append(stray, d)
				}
			}
		}
		for d, sp := range saved {
			d.x, d.textShift = sp.x, sp.shift
			l.touch(d)
		}
		for _, d := range stray {
			d.thin = false
			l.touch(d)
		}
	}
	l.roomForLabels(lv)
}

// jogBottom zwraca najniższą wysokość, na której może stać część pozioma odcinka i trasy r: dolny
// koniec odcinka, a gdy krawędź biegnie za nim dalej prosto w dół — koniec tej prostej.
func jogBottom(r *edgeRoute, i int) float64 {
	b := r.pts[i+1]
	if i+2 < len(r.pts) && math.Abs(r.pts[i+2].x-b.x) < straightTolerance {
		return r.pts[i+2].y
	}
	return b.y
}

// jogLimit zwraca najniższą wysokość, do której wolno przesunąć część poziomą odcinka i trasy r:
// jogBottom, ale nie dalej niż u(96) pod początkiem odcinka — odcinek z etykietą zostaje przy polu,
// z którego wychodzi, a nie w połowie długiej prostej.
func (l *layouter) jogLimit(r *edgeRoute, i int) float64 {
	limit := math.Min(jogBottom(r, i), r.pts[i].y+l.u(96))
	if t, ok := r.track[i]; ok {
		limit = math.Max(limit, t+l.u(12)) // obecne położenie zostaje dopuszczalne
	}
	return limit
}

// jogFits mówi, czy część poziomą odcinka i trasy r można postawić na wysokości y: linia pozioma
// i wydłużone albo skrócone części pionowe nie przechodzą przez pola, a między dotychczasową
// a nową wysokością nie leży odcinek poziomy innej krawędzi zachodzący na ten w poziomie (kolejność
// odcinków, więc i przecięcia, zostają).
func (l *layouter) jogFits(lv *level, r *edgeRoute, i int, y float64) bool {
	return l.jogFitsAmong(lv, r, i, y, nil)
}

// trackSeg to część pozioma odcinka z zakrętem innej krawędzi: wysokość i zasięg w osi x.
type trackSeg struct {
	r      *edgeRoute
	t      float64
	x0, x1 float64
}

// trackSegs zbiera części poziome wszystkich krawędzi poziomu, które bierze pod uwagę jogFits.
func trackSegs(lv *level, out []trackSeg) []trackSeg {
	out = out[:0]
	for _, o := range lv.routes {
		for k, t := range o.track {
			if k+1 >= len(o.pts) || o.flat || (k == 0 && o.side) {
				continue
			}
			out = append(out, trackSeg{o, t, math.Min(o.pts[k].x, o.pts[k+1].x), math.Max(o.pts[k].x, o.pts[k+1].x)})
		}
	}
	return out
}

// jogFitsAmong to jogFits z gotową listą części poziomych (trackSegs); nil: lista z map tras, jak w
// jogFits. Lista policzona raz oszczędza przeglądania map przy każdej próbowanej wysokości.
func (l *layouter) jogFitsAmong(lv *level, r *edgeRoute, i int, y float64, tracks []trackSeg) bool {
	a, b := r.pts[i], r.pts[i+1]
	x0, x1 := math.Min(a.x, b.x), math.Max(a.x, b.x)
	now := r.track[i]
	if y < a.y+l.u(12) || y > l.jogLimit(r, i)-l.u(12) {
		return false
	}
	for _, row := range lv.ranks {
		for _, it := range row {
			if !it.real() {
				continue
			}
			nx0, nx1, ny0, ny1 := it.x-it.w/2-l.u(4), it.x+it.w/2+l.u(4), it.y-it.h/2-l.u(4), it.y+it.h/2+l.u(4)
			if y > ny0 && y < ny1 && x1 > nx0 && x0 < nx1 {
				return false
			}
			for _, v := range []struct{ x, y0, y1 float64 }{{a.x, a.y, y}, {b.x, y, jogBottom(r, i)}} {
				if v.x > nx0 && v.x < nx1 && math.Max(v.y0, ny0) < math.Min(v.y1, ny1) && !(it == r.e.u || it == r.e.v) {
					return false
				}
			}
		}
	}
	// Linia pozioma i części pionowe nie przechodzą pod etykietami innych krawędzi.
	for _, o := range lv.routes {
		if o == r || o.e.label == nil {
			continue
		}
		d := o.e.label
		var cx, cy float64
		switch {
		case o.labelAt != nil:
			cx, cy = o.labelAt.x, o.labelAt.y
		case !d.thin:
			cx, cy = d.x+d.textShift, d.y
		default:
			continue
		}
		bx0, bx1, by0, by1 := cx-d.w/2-l.u(2), cx+d.w/2+l.u(2), cy-d.h/2-l.u(2), cy+d.h/2+l.u(2)
		if y > by0 && y < by1 && x1 > bx0 && x0 < bx1 {
			return false
		}
		for _, v := range []struct{ x, y0, y1 float64 }{{a.x, a.y, y}, {b.x, y, jogBottom(r, i)}} {
			if v.x > bx0 && v.x < bx1 && math.Max(v.y0, by0) < math.Min(v.y1, by1) {
				return false
			}
		}
	}
	lo, hi := math.Min(now, y), math.Max(now, y)
	blocks := func(ox0, ox1, t float64) bool {
		return ox1 >= x0 && ox0 <= x1 && t >= lo-l.u(4) && t <= hi+l.u(4) && math.Abs(t-now) > 0.01
	}
	if tracks != nil {
		for _, o := range tracks {
			if o.r != r && blocks(o.x0, o.x1, o.t) {
				return false
			}
		}
		return true
	}
	for _, o := range lv.routes {
		if o == r {
			continue
		}
		for k, t := range o.track {
			if k+1 >= len(o.pts) || o.flat || (k == 0 && o.side) {
				continue
			}
			if blocks(math.Min(o.pts[k].x, o.pts[k+1].x), math.Max(o.pts[k].x, o.pts[k+1].x), t) {
				return false
			}
		}
	}
	return true
}

// jogCheck to sprawdzenie jogFitsAmong(lv, r, i, y, tracks) dla wielu wysokości y tego samego
// odcinka (tracks nie może być nil). Pola, etykiety i części poziome, które mogą przeszkodzić, zależą
// tylko od położenia odcinka w osi x, więc reset wybiera je raz; fits robi dla każdej wysokości to samo
// ścisłe sprawdzenie, tylko na krótszych listach, więc wynik się nie zmienia. placeLabels pytało
// o każdą wysokość co u(4) i każde pytanie przeglądało cały rysunek (wejście z fuzzingu: 250 bajtów
// grafu z łańcuchami &). Listy są używane ponownie, żeby kolejne odcinki nie dokładały alokacji.
type jogCheck struct {
	a, b, now, bottom  float64
	ax, bx, x0, x1     float64
	ay, minY, maxY, u4 float64
	nodes, labels      []jogBox
	others             []float64 // wysokości części poziomych innych krawędzi nad odcinkiem
}

type jogBox struct {
	x0, x1, y0, y1 float64
	end            bool // pole jest końcem krawędzi: jego części pionowe nie dotyczą
}

// jogNode: pole poziomu z zapasem u(4), policzone raz dla wszystkich odcinków (jogNodes).
type jogNode struct {
	it             *item
	x0, x1, y0, y1 float64
}

// jogNodes zwraca pola poziomu z zapasem u(4) dla jogCheck.reset, które bez tej listy przeglądało przy
// każdym odcinku wszystkie punkty pośrednie warstw (tysiące przy kilkudziesięciu polach).
func (l *layouter) jogNodes(lv *level, out []jogNode) []jogNode {
	out = out[:0]
	for _, row := range lv.ranks {
		for _, it := range row {
			if it.real() {
				out = append(out, jogNode{it, it.x - it.w/2 - l.u(4), it.x + it.w/2 + l.u(4), it.y - it.h/2 - l.u(4), it.y + it.h/2 + l.u(4)})
			}
		}
	}
	return out
}

func (c *jogCheck) reset(l *layouter, lv *level, r *edgeRoute, i int, tracks []trackSeg, nodes []jogNode, labelled []*edgeRoute) {
	a, b := r.pts[i], r.pts[i+1]
	c.ax, c.bx, c.ay = a.x, b.x, a.y
	c.x0, c.x1 = math.Min(a.x, b.x), math.Max(a.x, b.x)
	c.now = r.track[i]
	c.bottom = jogBottom(r, i)
	c.minY, c.maxY = a.y+l.u(12), l.jogLimit(r, i)-l.u(12)
	c.u4 = l.u(4)
	// across: pudełko leży w poprzek osi x odcinka albo jednej z jego części pionowych.
	across := func(bx0, bx1 float64) bool {
		return (c.x1 > bx0 && c.x0 < bx1) || (c.ax > bx0 && c.ax < bx1) || (c.bx > bx0 && c.bx < bx1)
	}
	c.nodes, c.labels, c.others = c.nodes[:0], c.labels[:0], c.others[:0]
	for _, n := range nodes {
		if across(n.x0, n.x1) {
			c.nodes = append(c.nodes, jogBox{n.x0, n.x1, n.y0, n.y1, n.it == r.e.u || n.it == r.e.v})
		}
	}
	for _, o := range labelled {
		if o == r {
			continue
		}
		d := o.e.label
		var cx, cy float64
		switch {
		case o.labelAt != nil:
			cx, cy = o.labelAt.x, o.labelAt.y
		case !d.thin:
			cx, cy = d.x+d.textShift, d.y
		default:
			continue
		}
		bx0, bx1, by0, by1 := cx-d.w/2-l.u(2), cx+d.w/2+l.u(2), cy-d.h/2-l.u(2), cy+d.h/2+l.u(2)
		if across(bx0, bx1) {
			c.labels = append(c.labels, jogBox{bx0, bx1, by0, by1, false})
		}
	}
	for _, o := range tracks {
		if o.r != r && o.x1 >= c.x0 && o.x0 <= c.x1 && math.Abs(o.t-c.now) > 0.01 {
			c.others = append(c.others, o.t)
		}
	}
}

// blocked mówi, czy pudełko n zatrzymuje część poziomą na wysokości y albo którąś z części pionowych.
func (c *jogCheck) blocked(n jogBox, y float64) bool {
	if y > n.y0 && y < n.y1 && c.x1 > n.x0 && c.x0 < n.x1 {
		return true
	}
	if n.end {
		return false
	}
	if c.ax > n.x0 && c.ax < n.x1 && math.Max(c.ay, n.y0) < math.Min(y, n.y1) {
		return true
	}
	return c.bx > n.x0 && c.bx < n.x1 && math.Max(y, n.y0) < math.Min(c.bottom, n.y1)
}

func (c *jogCheck) fits(y float64) bool {
	if y < c.minY || y > c.maxY {
		return false
	}
	for _, n := range c.nodes {
		if c.blocked(n, y) {
			return false
		}
	}
	for _, n := range c.labels {
		if c.blocked(n, y) {
			return false
		}
	}
	lo, hi := math.Min(c.now, y), math.Max(c.now, y)
	for _, t := range c.others {
		if t >= lo-c.u4 && t <= hi+c.u4 {
			return false
		}
	}
	return true
}

// setJog stawia część poziomą odcinka i trasy r na wysokości y. Gdy schodzi ona poniżej dolnego końca
// odcinka (krawędź biegnie dalej prosto w dół), ten koniec przestaje być potrzebny: odcinek kończy się
// na końcu prostej.
func setJog(r *edgeRoute, i int, y float64) {
	r.track[i] = y
	if y < r.pts[i+1].y || i+2 >= len(r.pts) || math.Abs(r.pts[i+2].x-r.pts[i+1].x) >= straightTolerance {
		return
	}
	r.pts[i+1].y = r.pts[i+2].y
	r.pts = append(r.pts[:i+2], r.pts[i+3:]...)
	track := map[int]float64{}
	for k, t := range r.track {
		if k > i+1 {
			k--
		}
		track[k] = t
	}
	r.track = track
	if r.labelJog > i+1 {
		r.labelJog--
	}
}

// roomForLabels rozkłada w pionie odcinki poziome niosące etykiety (LAY-031): każdy staje na środku
// swojego okna — między polami i odcinkami poziomymi, które leżą nad nim i pod nim i zachodzą na
// niego w poziomie (kolejność zostaje) — w kilku przejściach, więc sąsiednie odcinki rozchodzą się
// równo. Etykieta idzie za odcinkiem; przesunięcie zostaje tylko wtedy, gdy etykieta nie zachodzi
// na inne linie, pola ani etykiety.
func (l *layouter) roomForLabels(lv *level) {
	// Części poziome tras w płaskiej liście zamiast przeglądania map przy każdej trasie z etykietą;
	// listę odświeża każde przesunięcie, bo setJog zmienia wysokość i bywa, że numerację odcinków.
	tracks := trackSegs(lv, nil)
	// Pola poziomu (bez punktów pośrednich i etykiet), w kolejności warstw; ich położenia się tu nie
	// zmieniają, a przeglądanie całych warstw dla każdej trasy w każdym przejściu kosztowało najwięcej.
	var reals []*item
	for _, row := range lv.ranks {
		for _, it := range row {
			if it.real() {
				reals = append(reals, it)
			}
		}
	}
	for pass := 0; pass < 6; pass++ {
		for _, r := range lv.routes {
			i := r.labelJog
			if r.labelAt == nil || i < 0 || i+1 >= len(r.pts) {
				continue
			}
			d := r.e.label
			now := r.track[i]
			a, b := r.pts[i], r.pts[i+1]
			x0, x1 := math.Min(a.x, b.x), math.Max(a.x, b.x)
			lo, hi := a.y, l.jogLimit(r, i)
			for _, it := range reals {
				if it.x+it.w/2 > x0 && it.x-it.w/2 < x1 {
					if it.y < now {
						lo = math.Max(lo, it.y+it.h/2)
					} else {
						hi = math.Min(hi, it.y-it.h/2)
					}
				}
			}
			for _, o := range tracks {
				if o.r == r || o.x1 < x0 || o.x0 > x1 {
					continue
				}
				if o.t < now {
					lo = math.Max(lo, o.t)
				} else {
					hi = math.Min(hi, o.t)
				}
			}
			y := math.Round((lo + hi) / 2)
			if math.Abs(y-now) < l.u(2) || hi-lo < d.h+2*l.u(6) || !l.jogFitsAmong(lv, r, i, y, tracks) {
				continue
			}
			box := [4]float64{r.labelAt.x - d.w/2, y - d.h/2, r.labelAt.x + d.w/2, y + d.h/2}
			if l.labelBlocked(lv, r, box) {
				continue
			}
			setJog(r, i, y)
			r.labelAt.y = y
			tracks = trackSegs(lv, tracks)
		}
	}
}

// labelBlocked mówi, czy pole etykiety krawędzi trasy own zachodzi na linię innej krawędzi, pole albo
// etykietę innej krawędzi.
func (l *layouter) labelBlocked(lv *level, own *edgeRoute, b [4]float64) bool {
	m := l.u(2)
	over := func(x0, y0, x1, y1 float64) bool { return x0 < b[2]+m && b[0]-m < x1 && y0 < b[3]+m && b[1]-m < y1 }
	for _, row := range lv.ranks {
		for _, it := range row {
			if it.real() && over(it.x-it.w/2-l.u(2), it.y-it.h/2-l.u(2), it.x+it.w/2+l.u(2), it.y+it.h/2+l.u(2)) {
				return true
			}
		}
	}
	for _, o := range lv.routes {
		if o == own {
			continue
		}
		for k := 0; k+1 < len(o.pts); k++ {
			p, q := o.pts[k], o.pts[k+1]
			t, ok := o.track[k]
			switch {
			case o.flat || (k == 0 && o.side):
				y := p.y
				if over(math.Min(p.x, q.x), y, math.Max(p.x, q.x), y) || over(q.x, math.Min(y, q.y), q.x, math.Max(y, q.y)) {
					return true
				}
			case ok && math.Abs(p.x-q.x) >= straightTolerance:
				if over(p.x, math.Min(p.y, t), p.x, math.Max(p.y, t)) || over(math.Min(p.x, q.x), t, math.Max(p.x, q.x), t) ||
					over(q.x, math.Min(t, q.y), q.x, math.Max(t, q.y)) {
					return true
				}
			default:
				if over(math.Min(p.x, q.x), math.Min(p.y, q.y), math.Max(p.x, q.x), math.Max(p.y, q.y)) {
					return true
				}
			}
		}
		if o.labelAt != nil {
			od := o.e.label
			if over(o.labelAt.x-od.w/2, o.labelAt.y-od.h/2, o.labelAt.x+od.w/2, o.labelAt.y+od.h/2) {
				return true
			}
		}
	}
	return false
}

// placeLabels stawia etykiety krawędzi poziomu na odcinkach poziomych: na najdłuższym, na którym
// pole etykiety mieści się z dala od narożników i nie zachodzi na linie innych krawędzi, pola ani
// inne etykiety; najpierw na środku odcinka, potem coraz dalej od niego. Zwraca etykiety, które
// zostają w swoich warstwach.
func (l *layouter) placeLabels(lv *level) []*item {
	type seg struct {
		r          *edgeRoute
		a, b       routePoint
		horizontal bool
		jog        int // numer odcinka z zakrętem (dla części poziomej), −1 dla pozostałych
		// Prostokąt odcinka liczony raz: math.Min i math.Max w pętlach sprawdzających zajmowały
		// większość czasu rozmieszczania etykiet.
		x0, y0, x1, y1 float64
	}
	var segs []seg
	for _, r := range lv.routes {
		r.labelAt, r.labelJog = nil, -1
	}
	// Indeks odcinków w pasach osi y: odcinek trafia do każdego pasa, przez który biegnie. Zapytanie
	// o prostokąt zwraca odcinki z pasów, które ten prostokąt przecina (nadzbiór; dokładny przesiew
	// robi nearby). Bez indeksu każdy odcinek każdej etykiety przeglądał wszystkie odcinki rysunku
	// (wejście z fuzzingu: 490 etykiet, 14 000 odcinków).
	var buckets [][]int32
	var seen []int32
	var bucketY0, bucketH float64
	visit := int32(0)
	bucketOf := func(y float64) int {
		b := (y - bucketY0) / bucketH
		if !(b > 0) {
			return 0
		}
		if b >= float64(len(buckets)-1) {
			return len(buckets) - 1
		}
		return int(b)
	}
	index := func() {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, s := range segs {
			lo, hi = math.Min(lo, s.y0), math.Max(hi, s.y1)
		}
		n := 1
		if hi > lo {
			n = int(math.Min(4096, math.Max(1, math.Ceil((hi-lo)/l.u(64)))))
		}
		bucketY0, bucketH = lo, (hi-lo)/float64(n)
		if !(bucketH > 0) {
			bucketY0, bucketH = 0, 1
		}
		if cap(buckets) < n {
			buckets = make([][]int32, n)
		}
		buckets = buckets[:n]
		for i := range buckets {
			buckets[i] = buckets[i][:0]
		}
		for i, s := range segs {
			for b := bucketOf(s.y0); b <= bucketOf(s.y1); b++ {
				buckets[b] = append(buckets[b], int32(i))
			}
		}
		seen = make([]int32, len(segs))
		visit = 0
	}
	// segsNear zwraca odcinki, które mogą przecinać pas y0..y1.
	segsNear := func(y0, y1 float64, out []seg) []seg {
		out = out[:0]
		visit++
		for b := bucketOf(y0); b <= bucketOf(y1); b++ {
			for _, i := range buckets[b] {
				if seen[i] != visit {
					seen[i] = visit
					out = append(out, segs[i])
				}
			}
		}
		return out
	}
	var candSegs []seg
	var tracks []trackSeg
	var check jogCheck
	// Pola nie ruszają się w placeLabels, a trasy z etykietami to stała część lv.routes.
	jogNodes := l.jogNodes(lv, nil)
	var labelled []*edgeRoute
	for _, r := range lv.routes {
		if r.e.label != nil {
			labelled = append(labelled, r)
		}
	}
	// segRange: odcinki trasy leżą w segs jeden za drugim, od segRange[r][0] do segRange[r][1]; bez tego szukanie
	// odcinków jednej etykiety przeglądało wszystkie odcinki rysunku (setki etykiet × tysiące odcinków).
	segRange := map[*edgeRoute][2]int{}
	rebuild := func() {
		segs = segs[:0]
		for _, r := range lv.routes {
			from := len(segs)
			l.routeSegs(r, func(a, b routePoint, horizontal bool, jog int) {
				segs = append(segs, seg{r, a, b, horizontal, jog, math.Min(a.x, b.x), math.Min(a.y, b.y), math.Max(a.x, b.x), math.Max(a.y, b.y)})
			})
			segRange[r] = [2]int{from, len(segs)}
		}
		index()
		tracks = trackSegs(lv, tracks)
	}
	rebuild()
	type rect struct{ x0, y0, x1, y1 float64 }
	var obstacles []rect
	for _, row := range lv.ranks {
		for _, it := range row {
			if it.real() {
				obstacles = append(obstacles, rect{it.x - it.w/2 - l.u(4), it.y - it.h/2 - l.u(4), it.x + it.w/2 + l.u(4), it.y + it.h/2 + l.u(4)})
			}
		}
	}
	labelBox := func(d *item, x, y float64) rect { return rect{x - d.w/2, y - d.h/2, x + d.w/2, y + d.h/2} }
	// Pole etykiety jest zajęte, gdy zachodzi na pole, inną etykietę albo (z marginesem u(2)) na odcinek
	// innej krawędzi; sprawdza to mark niżej.
	// nearby przesiewa przeszkody i odcinki innych krawędzi niż own do tych, które mogą dotknąć pasa band
	// (sumy pól etykiety we wszystkich próbowanych położeniach na jednej wysokości). Pas jest poszerzony
	// z zapasem, więc przesiew niczego nie gubi: sprawdzenie na przesianych listach daje to samo co na pełnych.
	// Bez przesiewu duży graf z wieloma etykietami sprawdzał każde położenie wobec wszystkich odcinków
	// (wejście z fuzzingu: 146 etykiet × ok. 1900 odcinków, sekundy na jeden rysunek).
	nearby := func(band rect, own *edgeRoute, allObs []rect, allSegs []seg, obs []rect, ss []seg) ([]rect, []seg) {
		m := l.u(2) + 1
		band = rect{band.x0 - m, band.y0 - m, band.x1 + m, band.y1 + m}
		obs = obs[:0]
		for _, o := range allObs {
			if band.x0 < o.x1 && o.x0 < band.x1 && band.y0 < o.y1 && o.y0 < band.y1 {
				obs = append(obs, o)
			}
		}
		ss = ss[:0]
		for _, s := range allSegs {
			if s.r == own {
				continue
			}
			if s.x0 < band.x1 && band.x0 < s.x1 && s.y0 < band.y1 && band.y0 < s.y1 {
				ss = append(ss, s)
			}
		}
		return obs, ss
	}
	var nearObs, wideObs, others, wideOthers, rankBoxes []rect
	var nearSegs, wideSegs []seg
	type blocker struct {
		o rect
		m float64
	}
	type span struct{ a, b float64 }
	var blockers []blocker
	var spans []span
	// inBand przesiewa pola etykiet do tych, które zachodzą na pas band (sprawdzenie ścisłe, bez zapasu).
	inBand := func(band rect, all, out []rect) []rect {
		out = out[:0]
		for _, o := range all {
			if band.x0 < o.x1 && o.x0 < band.x1 && band.y0 < o.y1 && o.y0 < band.y1 {
				out = append(out, o)
			}
		}
		return out
	}
	var failed []*item
	placed := map[*edgeRoute]rect{}
	// Etykiety stojące w warstwach (jeszcze nie postawione albo bez miejsca) też są przeszkodami.
	// Lista trafia do out (używanej ponownie): nowa lista dla każdego odcinka każdej etykiety dawała
	// przy setkach etykiet ponad gigabajt alokacji i większość czasu odśmiecania.
	inRank := func(skip *edgeRoute, out []rect) []rect {
		out = out[:0]
		for _, r := range lv.routes {
			if r == skip || r.e.label == nil {
				continue
			}
			if b, ok := placed[r]; ok {
				out = append(out, b)
			} else if !r.e.label.thin {
				d := r.e.label
				out = append(out, labelBox(d, d.x+d.textShift, d.y))
			}
		}
		return out
	}
	for _, r := range lv.routes {
		d := r.e.label
		if d == nil {
			continue
		}
		var own []seg
		for _, s := range segs[segRange[r][0]:segRange[r][1]] {
			if s.horizontal {
				own = append(own, s)
			}
		}
		// Najdłuższy odcinek, ale z odcinków o porównywalnej długości (co najmniej 80% najdłuższego)
		// pierwszy na drodze krawędzi: etykieta stoi wtedy przy początku, skąd krawędź się czyta.
		longest := 0.0
		for _, s := range own {
			longest = math.Max(longest, math.Abs(s.b.x-s.a.x))
		}
		near := func(s seg) bool { return math.Abs(s.b.x-s.a.x) >= 0.8*longest }
		sort.SliceStable(own, func(i, k int) bool {
			if near(own[i]) != near(own[k]) {
				return near(own[i])
			}
			if near(own[i]) {
				return false // kolejność drogi krawędzi
			}
			return math.Abs(own[i].b.x-own[i].a.x) > math.Abs(own[k].b.x-own[k].a.x)
		})
		done := false
		for _, s := range own {
			lo, hi := math.Min(s.a.x, s.b.x)+l.u(14)+d.w/2, math.Max(s.a.x, s.b.x)-l.u(14)-d.w/2
			if lo > hi {
				continue
			}
			c := (lo + hi) / 2
			// Wysokości: tor odcinka, a dla części poziomej odcinka z zakrętem także niższe, na które
			// odcinek może zejść (jogFits), gdy przy torze etykieta zahacza o pole albo linię.
			ys := []float64{s.a.y}
			if s.jog >= 0 {
				check.reset(l, lv, r, s.jog, tracks, jogNodes, labelled)
				for y := s.a.y + l.u(4); y <= l.jogLimit(r, s.jog)-l.u(12); y += l.u(4) {
					if check.fits(y) {
						ys = append(ys, y)
					}
				}
			}
			// Etykiety w warstwach nie zmieniają się, dopóki ta etykieta nie stanie: liczymy je raz na odcinek,
			// a nie przy każdym próbowanym położeniu (wejście z fuzzingu: sekundy na alokacjach).
			// Przesiew dwustopniowy: raz na odcinek dla pasa obejmującego wszystkie próbowane wysokości,
			// potem na każdej wysokości z tej krótszej listy. Bez niego każde położenie sprawdzało
			// wszystkie etykiety, a każda wysokość przeglądała wszystkie odcinki (wejście z fuzzingu:
			// 300 bajtów grafu z setkami etykiet, ok. 6 s).
			wide := rect{lo - d.w/2, ys[0] - d.h/2, hi + d.w/2, ys[len(ys)-1] + d.h/2}
			rankBoxes = inRank(r, rankBoxes)
			wideOthers = inBand(wide, rankBoxes, wideOthers)
			mw := l.u(2) + 1
			candSegs = segsNear(wide.y0-mw, wide.y1+mw, candSegs)
			wideObs, wideSegs = nearby(wide, r, obstacles, candSegs, wideObs, wideSegs)
			// Położenia próbowane w kolejności: od środka odcinka na przemian w lewo i w prawo co u(8),
			// przycięte do zakresu; wygrywa pierwsze wolne. Długi odcinek ma tysiące położeń, a sprawdzanie
			// każdego wobec wszystkich przeszkód trwało sekundy (wejścia z fuzzingu: 6–8 s na rysunek).
			// Dlatego na każdej wysokości przeszkody dają przedziały zajętych położeń, a szukanie po każdej
			// stronie przeskakuje przez nie. Przedziały są zwężone o zapas na zaokrąglenia, więc pomijane
			// jest tylko położenie na pewno zajęte; każde inne przechodzi to samo ścisłe sprawdzenie co
			// dotąd, więc wynik się nie zmienia.
			step := l.u(8)
			bound := (hi-lo)/2 + 0.5
			kmax := int(math.Min(bound/step, 1e9))
			for kmax >= 0 && float64(kmax)*step > bound {
				kmax--
			}
			for float64(kmax+1)*step <= bound {
				kmax++
			}
			at := func(k int, side float64) float64 { return math.Max(lo, math.Min(hi, c+side*float64(k)*step)) }
			for _, y := range ys {
				band := rect{lo - d.w/2, y - d.h/2, hi + d.w/2, y + d.h/2}
				others = inBand(band, wideOthers, others)
				nearObs, nearSegs = nearby(band, r, wideObs, wideSegs, nearObs, nearSegs)
				by := labelBox(d, lo, y)
				// Przeszkody, które w tej wysokości mogą zachodzić na pole etykiety (sprawdzenie w osi y nie
				// zależy od położenia w osi x), z marginesem: u(2) dla odcinków innych krawędzi.
				blockers = blockers[:0]
				add := func(o rect, m float64) {
					if o.y0 < by.y1+m && by.y0-m < o.y1 {
						blockers = append(blockers, blocker{o, m})
					}
				}
				for _, o := range others {
					add(o, 0)
				}
				for _, o := range nearObs {
					add(o, 0)
				}
				for _, sg := range nearSegs {
					add(rect{sg.x0, sg.y0, sg.x1, sg.y1}, l.u(2))
				}
				free := func(x float64) bool {
					b := labelBox(d, x, y)
					for _, k := range blockers {
						if k.o.x0 < b.x1+k.m && b.x0-k.m < k.o.x1 {
							return false
						}
					}
					return true
				}
				spans = spans[:0]
				for _, k := range blockers {
					from, to := k.o.x0-d.w/2-k.m, k.o.x1+d.w/2+k.m
					eps := 1e-9*(math.Abs(from)+math.Abs(to)) + 1e-6
					if from+eps < to-eps {
						spans = append(spans, span{from + eps, to - eps})
					}
				}
				slices.SortFunc(spans, func(p, q span) int { return cmp.Compare(p.a, q.a) })
				merged := spans[:0]
				for _, sp := range spans {
					if n := len(merged); n > 0 && sp.a < merged[n-1].b {
						merged[n-1].b = math.Max(merged[n-1].b, sp.b)
						continue
					}
					merged = append(merged, sp)
				}
				// inside zwraca przedział, wewnątrz którego (ściśle) leży x.
				inside := func(x float64) (span, bool) {
					i := sort.Search(len(merged), func(i int) bool { return merged[i].a >= x }) - 1
					if i >= 0 && x < merged[i].b {
						return merged[i], true
					}
					return span{}, false
				}
				// first zwraca najmniejsze k, dla którego położenie po danej stronie jest wolne, albo −1.
				first := func(side float64) int {
					for k := 0; k <= kmax; {
						x := at(k, side)
						clamped := (side < 0 && x == lo) || (side > 0 && x == hi)
						if sp, ok := inside(x); ok {
							if clamped {
								return -1 // dalsze położenia są tym samym punktem
							}
							// Pierwsze k, którego położenie może wyjść poza przedział (o jedno wcześniej
							// na zaokrąglenia; położenie wciąż w przedziale daje kolejny przeskok).
							f := math.Ceil((c-sp.a)/step) - 1
							if side > 0 {
								f = math.Ceil((sp.b-c)/step) - 1
							}
							if !(f <= float64(kmax)) {
								return -1
							}
							k = max(k+1, int(f))
							continue
						}
						if free(x) {
							return k
						}
						if clamped {
							return -1
						}
						k++
					}
					return -1
				}
				kl, kr := first(-1), first(1)
				x, ok := 0.0, false
				switch {
				case kl >= 0 && (kr < 0 || kl <= kr):
					x, ok = at(kl, -1), true
				case kr >= 0:
					x, ok = at(kr, 1), true
				}
				if ok {
					if y != s.a.y {
						setJog(r, s.jog, y)
						rebuild()
					}
					r.labelAt, r.labelJog = &routePoint{x, y}, s.jog
					placed[r] = labelBox(d, x, y)
					done = true
					break
				}
			}
			if done {
				break
			}
		}
		if !done {
			failed = append(failed, d)
		}
	}
	return failed
}

// routeSegs podaje proste odcinki trasy r: części pionowe i poziome, a dla części poziomej odcinka
// z zakrętem także jego numer (−1 dla pozostałych).
func (l *layouter) routeSegs(r *edgeRoute, add func(a, b routePoint, horizontal bool, jog int)) {
	p := r.pts
	for i := 0; i+1 < len(p); i++ {
		a, b := p[i], p[i+1]
		switch {
		case r.flat:
			add(a, b, true, -1)
		case i == 0 && r.side:
			add(a, routePoint{b.x, a.y}, true, -1)
			add(routePoint{b.x, a.y}, b, false, -1)
		case i+2 == len(p) && r.sideIn:
			add(a, routePoint{a.x, b.y}, false, -1)
			add(routePoint{a.x, b.y}, b, true, -1)
		case math.Abs(a.x-b.x) < straightTolerance:
			add(a, b, false, -1)
		default:
			mid, ok := r.track[i]
			if !ok {
				mid = (a.y + b.y) / 2
			}
			add(a, routePoint{a.x, mid}, false, -1)
			add(routePoint{a.x, mid}, routePoint{b.x, mid}, true, i)
			add(routePoint{b.x, mid}, b, false, -1)
		}
	}
}

// widenForLabel (LAY-031): krawędź z etykietą, która ma stanąć na odcinku poziomym, a skręca przy
// początku zbyt krótko, żeby etykieta się tam zmieściła, odsuwa pierwszy prosty odcinek punktów
// pośrednich dalej od początku, jeśli te punkty mają tam miejsce w swoich warstwach i torze.
func (l *layouter) widenForLabel(e *ledge) {
	d := e.label
	if d == nil || !d.thin || e.sideExit != 0 || len(e.chain) == 0 {
		return
	}
	ux := e.u.nodeX() + e.upperPort
	x := e.chain[0].x
	gap := math.Abs(x - ux)
	need := d.w + 2*l.u(14) + l.u(4)
	if gap < straightTolerance || gap >= need {
		return
	}
	run := 0
	for run < len(e.chain) && math.Abs(e.chain[run].x-x) < straightTolerance {
		run++
	}
	// Poszerzenie nie może dodać załamania: przesuwany odcinek nie może stać w osi dolnego końca
	// (krawędź dochodzi wtedy do pola prosto) ani w osi następnego odcinka.
	vx := e.v.nodeX() + e.lowerPort
	if (run == len(e.chain) && math.Abs(x-vx) < straightTolerance) || (run < len(e.chain) && math.Abs(e.chain[run].x-x) < straightTolerance) {
		return
	}
	target := ux + math.Copysign(need, x-ux)
	// Krawędź w podgrafie nie wychodzi poza jego zawartość (ani więc poza ramkę).
	if e.lv.sub != nil {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, row := range e.lv.ranks {
			for _, it := range row {
				if it.real() {
					lo, hi = math.Min(lo, it.x-it.w/2), math.Max(hi, it.x+it.w/2)
				}
			}
		}
		if target < lo || target > hi {
			return
		}
	}
	room := func(c *item) (float64, float64) {
		lo, hi := l.dummyRoom(e.lv, c)
		if l.lanes != nil && e.lv == l.levels[""] {
			ln := l.lanes[c.lane]
			lo, hi = math.Max(lo, ln.lo+l.u(4)), math.Min(hi, ln.hi-l.u(4))
		}
		return lo, hi
	}
	for _, c := range e.chain[:run] {
		lo, hi := room(c)
		if target >= lo && target <= hi {
			continue
		}
		// Przeszkodą jest prosty odcinek innej krawędzi: ustępuje, stając w środku miejsca między
		// nową osią tej krawędzi a swoją dalszą granicą (odstępy między liniami wyrównują się).
		if !l.yieldRun(e.lv, c, target, room) {
			return
		}
		if lo, hi = room(c); target < lo || target > hi {
			return
		}
	}
	for _, c := range e.chain[:run] {
		c.x, c.textShift = target, 0
		l.touch(c)
	}
}

// yieldRun przesuwa prosty odcinek punktów pośrednich innej krawędzi, który w warstwie punktu c stoi
// na drodze do osi target, w środek miejsca między target a jego dalszą granicą. Zwraca, czy się udało.
func (l *layouter) yieldRun(lv *level, c *item, target float64, room func(*item) (float64, float64)) bool {
	right := target > c.x
	var block *item
	for _, o := range lv.ranks[c.rank] {
		if o == c || (right && (o.x <= c.x || o.x > target+l.u(16))) || (!right && (o.x >= c.x || o.x < target-l.u(16))) {
			continue
		}
		if block == nil || (right && o.x < block.x) || (!right && o.x > block.x) {
			block = o
		}
	}
	if block == nil || (block.kind != kindDummy && block.kind != kindLabel) {
		return false
	}
	var other *ledge
	for _, e := range lv.edges {
		for _, d := range e.chain {
			if d == block {
				other = e
			}
		}
	}
	if other == nil {
		return false
	}
	var run []*item
	for _, d := range other.chain {
		if math.Abs(d.x-block.x) < straightTolerance {
			run = append(run, d)
		}
	}
	far := math.Inf(1)
	if !right {
		far = math.Inf(-1)
	}
	for _, d := range run {
		lo, hi := room(d)
		if right {
			far = math.Min(far, hi)
		} else {
			far = math.Max(far, lo)
		}
	}
	if math.IsInf(far, 0) {
		return false
	}
	// Granica room leży o odstęp przed sąsiednią linią: środek liczony do samej linii daje równe odstępy.
	gap := l.u(10)
	if !right {
		gap = -gap
	}
	want := (target + far + gap) / 2
	if (right && want > far) || (!right && want < far) {
		want = far
	}
	if (right && want < target+l.u(14)) || (!right && want > target-l.u(14)) {
		return false
	}
	for _, d := range run {
		d.x, d.textShift = want, 0
		l.touch(d)
	}
	return true
}
