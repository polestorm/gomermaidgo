// Package scene to wspólny model rysunku dla wszystkich typów diagramów: lista prostych
// kształtów z rolami. Układ diagramu tworzy scenę, a ten pakiet zapisuje ją jako SVG.
// Testy niezmienników układu pracują na scenie, nie na tekście SVG.
package scene

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Kind to rodzaj kształtu.
type Kind int

const (
	Rect Kind = iota
	Line
	Polyline
	Polygon
	Circle
	Text
	Ellipse
	Path
)

// Segment to odcinek ścieżki: przesunięcie (M), linia (L) albo krzywa Béziera trzeciego stopnia (C).
// Dla M i L liczy się tylko To; dla C także punkty kontrolne C1 i C2.
type Segment struct {
	Cmd    byte
	C1, C2 Point
	To     Point
}

// Warstwy rysowania, od spodu.
const (
	LayerBackground = iota
	LayerLifeline
	LayerLabelBackground
	LayerActivation
	LayerFrame
	LayerShape
	LayerLabel
)

// Point to punkt w pikselach.
type Point struct{ X, Y float64 }

// Item to jeden kształt. Znaczenie pól zależy od Kind:
// Rect: X, Y, W, H, RX; Line: X, Y, X2, Y2; Polyline i Polygon: Points;
// Circle: X, Y (środek), R; Ellipse: X, Y (środek), W, H (średnice); Path: Segments; Text: X, Y (punkt zaczepienia na linii bazowej), W, H (zmierzone pole).
type Item struct {
	Kind        Kind
	Layer       int
	Role        string // np. "participant", "message-label"; trafia do atrybutu class
	X, Y, W, H  float64
	X2, Y2      float64
	R, RX       float64
	Points      []Point
	Segments    []Segment
	Text        string
	Anchor      string // "start", "middle", "end"
	Bold        bool   // tekst pogrubiony
	Italic      bool   // tekst pochylony
	Vertical    bool   // tekst obrócony o ćwierć obrotu wokół punktu X, Y: czytany z dołu do góry
	FontSize    float64
	Family      string // krój inny niż krój rysunku (odcinek kroju zapasowego); pusty = krój rysunku
	Fill        string
	FillOpacity float64 // 0 oznacza „bez atrybutu”
	Stroke      string
	StrokeWidth float64
	Dash        string
	// Knockout oznacza podkład podpisu w kolorze tła rysunku. Przy tle podanym dostaje jego kolor;
	// przy przezroczystym nie jest malowany, tylko wycina linie leżące pod nim (Ordered, Cut), więc
	// podpis stoi na tym, na czym leży cały rysunek, a nie na białej plamie.
	Knockout bool
	// Link to numer odsyłacza w Scene.Links liczony od 1, gdy tekst jest podpisem pola z odsyłaczem;
	// 0 = zwykły element. Po nim podpis dostaje w SVG wygląd odsyłacza.
	Link int
	// ID is the id attribute of a text in SVG, the target of an address ending in #ID (mermaid.WithAnchors);
	// empty for none. PDF and PNG leave it out.
	ID string
}

// Scene to cały rysunek.
type Scene struct {
	Items      []Item
	Title      string
	Desc       string // opis dostępności; trafia do elementu <desc>
	FontFamily string
	FontSize   float64
	Margin     float64
	Background string // pusty = przezroczyste tło
	// Classes: elementy SVG dostają atrybut class z rolą (node, edge, edge-label…), żeby strona
	// osadzająca rysunek mogła go stylować własnym CSS. Domyślnie wyłączone: plik jest mniejszy.
	Classes bool
	// Links to odsyłacze pól: obszary klikalne nad rysunkiem, w kolejności dodania.
	Links []Link
}

// Link to odsyłacz pola: prostokąt obejmujący pole (kształt i podpis), adres, podpowiedź i okno
// docelowe. W SVG staje się elementem <a> z przezroczystym prostokątem nad rysunkiem, więc rysunek
// bez odsyłaczy jest taki sam jak dotąd, a pole z odsyłaczem ma jeden obszar do kliknięcia.
type Link struct {
	Box
	Href, Title, Target string
	KeepColor           bool // kolor podpisu nadał autor: wygląd odsyłacza to samo podkreślenie
}

// Tone to para kolorów jednego elementu: obrys i wypełnienie.
type Tone struct{ Stroke, Fill string }

// Palette to kolory dla trybu kolorowego: własny zestaw o podobnej jasności, czytelny z ciemnym tekstem.
var Palette = []Tone{
	{"#3b6fb6", "#e8f0fb"}, // niebieski
	{"#1f8a7a", "#e3f4f1"}, // morski
	{"#b7791f", "#fcf1dc"}, // bursztynowy
	{"#7a56b3", "#f0eafa"}, // fioletowy
	{"#b8456b", "#fbe9ef"}, // malinowy
	{"#4d8a2f", "#ebf5e4"}, // zielony
}

// distinctOrder to kolejność palety, w której każdy następny kolor leży możliwie daleko w barwie
// od wszystkich wcześniejszych: niebieski, bursztynowy, zielony, malinowy, fioletowy, morski.
var distinctOrder = [...]int{0, 2, 5, 4, 3, 1}

// Distinct zwraca kolor dla i-tego elementu serii (uczestnika, gałęzi, wycinka): sąsiednie
// numery dostają kolory daleko od siebie w barwie, więc dwa pierwsze nigdy nie są podobne.
// Po wyczerpaniu palety kolory powstają przez obrót barwy o złoty kąt, na zmianę ciemniejsze
// i jaśniejsze, i nadal różnią się od sąsiadów.
func Distinct(i int) Tone {
	if i < 0 {
		i = -i
	}
	if i < len(distinctOrder) {
		return Palette[distinctOrder[i]]
	}
	hue := math.Mod(215+float64(i)*137.508, 360)
	light := 0.34
	if i%2 == 1 {
		light = 0.52
	}
	return Tone{hslHex(hue, 0.5, light), hslHex(hue, 0.6, 0.94)}
}

// hslHex zamienia barwę w stopniach, nasycenie i jasność na zapis #rrggbb.
func hslHex(h, s, l float64) string {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	q := func(v float64) int { return int(math.Round(math.Min(math.Max(v+m, 0), 1) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", q(r), q(g), q(b))
}

// AddShadows dopisuje cień pod każdym kształtem dodanym od pozycji from, którego rola jest na
// liście: przesuniętą kopię kształtu w półprzezroczystej czerni. To zwykły kształt, nie filtr,
// więc w PDF zostaje wektorem.
func (s *Scene) AddShadows(from int, offset float64, roles ...string) {
	for _, it := range s.Items[from:] {
		match := false
		for _, r := range roles {
			match = match || it.Role == r
		}
		if !match || it.Fill == "" || it.Kind == Text || it.Kind == Line || it.Kind == Path || it.Kind == Polyline {
			continue
		}
		sh := it
		sh.Role, sh.Layer, sh.Fill, sh.FillOpacity, sh.Stroke = "shadow", LayerFrame, "#000000", 0.1, ""
		sh.X, sh.Y = it.X+offset, it.Y+offset
		if len(it.Points) > 0 {
			sh.Points = make([]Point, len(it.Points))
			for i, p := range it.Points {
				sh.Points[i] = Point{X: p.X + offset, Y: p.Y + offset}
			}
		}
		s.Items = append(s.Items, sh)
	}
}

// Add dopisuje kształt.
func (s *Scene) Add(it Item) { s.Items = append(s.Items, it) }

// Box to prostokąt otaczający.
type Box struct{ X0, Y0, X1, Y1 float64 }

// Width i Height zwracają wymiary pola.
func (b Box) Width() float64  { return b.X1 - b.X0 }
func (b Box) Height() float64 { return b.Y1 - b.Y0 }

// Bounds zwraca pole zajmowane przez kształt (bez grubości linii).
func (it Item) Bounds() Box {
	switch it.Kind {
	case Rect:
		return Box{it.X, it.Y, it.X + it.W, it.Y + it.H}
	case Line:
		return Box{math.Min(it.X, it.X2), math.Min(it.Y, it.Y2), math.Max(it.X, it.X2), math.Max(it.Y, it.Y2)}
	case Circle:
		return Box{it.X - it.R, it.Y - it.R, it.X + it.R, it.Y + it.R}
	case Ellipse:
		return Box{it.X - it.W/2, it.Y - it.H/2, it.X + it.W/2, it.Y + it.H/2}
	case Path:
		// Punkty kontrolne otaczają krzywą, więc pole jest co najwyżej nieco za duże.
		b := Box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		grow := func(p Point) {
			b.X0, b.Y0 = math.Min(b.X0, p.X), math.Min(b.Y0, p.Y)
			b.X1, b.Y1 = math.Max(b.X1, p.X), math.Max(b.Y1, p.Y)
		}
		for _, sg := range it.Segments {
			if sg.Cmd == 'C' {
				grow(sg.C1)
				grow(sg.C2)
			}
			grow(sg.To)
		}
		return b
	case Text:
		x0 := it.X
		switch it.Anchor {
		case "middle":
			x0 = it.X - it.W/2
		case "end":
			x0 = it.X - it.W
		}
		// Linia bazowa leży ok. 0,8 wysokości pisma poniżej górnej krawędzi pola.
		if it.Vertical {
			// Obrót zamienia osie: szerokość napisu biegnie w górę od punktu zaczepienia.
			return Box{it.X - 0.8*it.H, it.Y - (x0 + it.W - it.X), it.X + 0.2*it.H, it.Y - (x0 - it.X)}
		}
		return Box{x0, it.Y - 0.8*it.H, x0 + it.W, it.Y + 0.2*it.H}
	default:
		b := Box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		for _, p := range it.Points {
			b.X0, b.Y0 = math.Min(b.X0, p.X), math.Min(b.Y0, p.Y)
			b.X1, b.Y1 = math.Max(b.X1, p.X), math.Max(b.Y1, p.Y)
		}
		return b
	}
}

// Bounds zwraca pole całej sceny.
func (s *Scene) Bounds() Box {
	b := Box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, it := range s.Items {
		ib := it.Bounds()
		b.X0, b.Y0 = math.Min(b.X0, ib.X0), math.Min(b.Y0, ib.Y0)
		b.X1, b.Y1 = math.Max(b.X1, ib.X1), math.Max(b.Y1, ib.Y1)
	}
	if len(s.Items) == 0 {
		return Box{}
	}
	return b
}

// num zapisuje liczbę z dokładnością do dwóch miejsc, bez zbędnych zer; zawsze tak samo.
func num(v float64) string {
	v = math.Round(v*100) / 100
	if v == 0 { // także -0
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

// Escape zabezpiecza tekst do wstawienia w treść i atrybuty XML. Znaki, których XML 1.0 nie dopuszcza
// wcale (sterujące C0 poza tabulacją i końcami wiersza, U+FFFE, U+FFFF) oraz bajty spoza UTF-8 zamienia
// na U+FFFD: dokument zostaje poprawny, a w miejscu znaku widać, że coś tam było (wejście z fuzzingu:
// "\b" w JSON węzła diagramu przypadków użycia dawało U+0008 w tekście).
func Escape(s string) string { return escaper.Replace(xmlChars(s)) }

// xmlChars zwraca s bez znaków niedozwolonych w XML 1.0, zamienionych na U+FFFD.
func xmlChars(s string) string {
	bad := func(r rune, size int) bool {
		return r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0xFFFE || r == 0xFFFF || r == utf8.RuneError && size == 1
	}
	clean := true
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if bad(r, size) {
			clean = false
			break
		}
		i += size
	}
	if clean {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if bad(r, size) {
			r = utf8.RuneError
		}
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

func attr(b *strings.Builder, name, value string) {
	if value == "" {
		return
	}
	b.WriteString(" ")
	b.WriteString(name)
	b.WriteString(`="`)
	b.WriteString(Escape(value))
	b.WriteString(`"`)
}

// inheritance mówi, które atrybuty element dziedziczy z otaczającej grupy.
type inheritance struct{ stroke, fill bool }

// paint zapisuje wypełnienie i obrys, pomijając dziedziczone z grupy. Linia nie ma wypełnienia, więc
// go nie zapisuje.
func (it Item) paint(b *strings.Builder, in inheritance) {
	if !in.fill && it.Kind != Line {
		attr(b, "fill", fillOf(it))
		if it.FillOpacity > 0 && it.FillOpacity < 1 {
			attr(b, "fill-opacity", num(it.FillOpacity))
		}
	}
	if it.Stroke != "" && !in.stroke {
		it.strokeAttrs(b)
	}
}

// fillOf zwraca wypełnienie kształtu, jakie trafia do SVG ("none" dla pustego).
func fillOf(it Item) string {
	if it.Fill == "" {
		return "none"
	}
	return it.Fill
}

// commonFill zwraca wypełnienie wspólne dla wszystkich kształtów grupy (linie nie mają wypełnienia
// i niczego nie przesądzają) i czy takie jest.
func commonFill(items []Item) (string, bool) {
	fill, opacity, seen := "", 0.0, false
	for _, it := range items {
		if it.Kind == Line {
			continue
		}
		f := fillOf(it)
		if !seen {
			fill, opacity, seen = f, it.FillOpacity, true
		} else if f != fill || it.FillOpacity != opacity {
			return "", false
		}
	}
	return fill, seen
}

// class zapisuje atrybut class z rolą elementu, gdy scena ich chce (Classes).
func (s *Scene) class(b *strings.Builder, role string) {
	if s.Classes {
		attr(b, "class", role)
	}
}

// strokeAttrs zapisuje atrybuty obrysu elementu.
func (it Item) strokeAttrs(b *strings.Builder) {
	attr(b, "stroke", it.Stroke)
	w := it.StrokeWidth
	if w == 0 {
		w = 1
	}
	attr(b, "stroke-width", num(w))
	attr(b, "stroke-dasharray", it.Dash)
}

// shared to klucz atrybutów, które kolejne elementy mogą dziedziczyć ze wspólnej grupy: obrys
// kształtu albo kolor i wyrównanie tekstu; pusty, gdy element nie ma czego dziedziczyć.
func (it Item) shared() string {
	switch {
	case it.Kind == Text:
		return "T\x00" + it.Fill + "\x00" + it.Anchor
	case it.Stroke != "":
		return "S\x00" + it.Stroke + "\x00" + num(it.StrokeWidth) + "\x00" + it.Dash
	case it.Kind != Line:
		return "F\x00" + fillOf(it) + "\x00" + num(it.FillOpacity)
	}
	return ""
}

// straightRuns pomija punkty ścieżki, które leżą w środku prostego odcinka: punkt L, przed którym
// i za którym jest odcinek L na tej samej poziomej albo pionowej prostej, w tym samym kierunku.
// Rysunek jest ten sam, zapis krótszy.
func straightRuns(segments []Segment) []Segment {
	out := make([]Segment, 0, len(segments))
	for i, sg := range segments {
		if sg.Cmd == 'L' && i > 0 && i+1 < len(segments) && segments[i+1].Cmd == 'L' {
			p, q, r := out[len(out)-1].To, sg.To, segments[i+1].To
			vertical := p.X == q.X && q.X == r.X && (q.Y-p.Y)*(r.Y-q.Y) >= 0
			horizontal := p.Y == q.Y && q.Y == r.Y && (q.X-p.X)*(r.X-q.X) >= 0
			if vertical || horizontal {
				continue
			}
		}
		out = append(out, sg)
	}
	return out
}

func pathData(segments []Segment) string {
	segments = straightRuns(segments)
	var b strings.Builder
	pt := func(p Point) {
		b.WriteString(num(p.X))
		b.WriteByte(' ')
		b.WriteString(num(p.Y))
	}
	for i, sg := range segments {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteByte(sg.Cmd)
		if sg.Cmd == 'C' {
			pt(sg.C1)
			b.WriteByte(' ')
			pt(sg.C2)
			b.WriteByte(' ')
		}
		pt(sg.To)
	}
	return b.String()
}

func points(ps []Point) string {
	var b strings.Builder
	for i, p := range ps {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(num(p.X))
		b.WriteByte(',')
		b.WriteString(num(p.Y))
	}
	return b.String()
}

// Ordered zwraca elementy w kolejności malowania (warstwy, w warstwie kolejność dodania). Podkłady
// Knockout przy podanym tle dostają jego kolor; przy przezroczystym wypadają z listy, a ich pola
// wracają jako otwory do przycięcia linii pod nimi.
func (s *Scene) Ordered() (items []Item, holes []Box) {
	items = make([]Item, 0, len(s.Items))
	for _, it := range s.Items {
		if it.Knockout {
			if s.Background == "" {
				holes = append(holes, it.Bounds())
				continue
			}
			it.Fill = s.Background
		}
		items = append(items, it)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Layer < items[j].Layer })
	return items, holes
}

// Cut mówi, czy element trzeba przyciąć otworami: linia bez wypełnienia z warstwy pod podkładami,
// która zachodzi na któryś otwór. Wypełnień nie przycina się, bo podpis ma stać na ich kolorze.
func Cut(it Item, holes []Box) bool {
	return len(Touching(it, holes, 0, nil)) > 0
}

// Touching dopisuje do dst otwory, którymi trzeba przyciąć element (jak w Cut), z zapasem margin
// ponad grubość linii. Przycięcie otworem, który elementu nie dotyka, niczego nie zmienia, a
// przycinanie każdej linii wszystkimi otworami rosło z kwadratem liczby podpisów (wejście
// z fuzzingu: 716 linii × 704 podpisy, 45 MB treści strony PDF).
func Touching(it Item, holes []Box, margin float64, dst []Box) []Box {
	if it.Layer >= LayerLabelBackground || it.Kind == Text || it.Fill != "" && it.Fill != "none" {
		return dst
	}
	b := it.Bounds()
	w := it.StrokeWidth + margin
	for _, h := range holes {
		if b.X0-w < h.X1 && h.X0 < b.X1+w && b.Y0-w < h.Y1 && h.Y0 < b.Y1+w {
			dst = append(dst, h)
		}
	}
	return dst
}

// SVG zapisuje scenę jako samodzielny dokument SVG 1.1 złożony wyłącznie z elementów
// podstawowych; wygląd jest w atrybutach prezentacji, bez arkusza stylów.
func (s *Scene) SVG() []byte {
	bounds := s.Bounds()
	x0, y0 := bounds.X0-s.Margin, bounds.Y0-s.Margin
	w, h := bounds.Width()+2*s.Margin, bounds.Height()+2*s.Margin

	items, holes := s.Ordered()

	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" version="1.1"`)
	if len(s.Links) > 0 {
		// SVG 1.1 zapisuje adres odsyłacza w xlink:href; rysunek bez odsyłaczy zostaje bez tej przestrzeni nazw.
		attr(&b, "xmlns:xlink", "http://www.w3.org/1999/xlink")
	}
	attr(&b, "width", num(w))
	attr(&b, "height", num(h))
	attr(&b, "viewBox", num(x0)+" "+num(y0)+" "+num(w)+" "+num(h))
	attr(&b, "role", "img")
	attr(&b, "font-family", s.FontFamily)
	attr(&b, "font-size", num(s.FontSize))
	b.WriteString(">\n")
	if s.Title != "" {
		b.WriteString("<title>")
		b.WriteString(Escape(s.Title))
		b.WriteString("</title>\n")
	}
	if s.Desc != "" {
		b.WriteString("<desc>")
		b.WriteString(Escape(s.Desc))
		b.WriteString("</desc>\n")
	}
	if s.Background != "" {
		b.WriteString("<rect")
		attr(&b, "x", num(x0))
		attr(&b, "y", num(y0))
		attr(&b, "width", num(w))
		attr(&b, "height", num(h))
		attr(&b, "fill", s.Background)
		b.WriteString("/>\n")
	}
	// Otwory pod podpisami: ścieżka przycięcia z obrysem całego rysunku i polami podpisów obiegniętymi
	// w przeciwną stronę (same M i L: przycięcie domyka kontury). Reguła nonzero (domyślna) wystarcza,
	// więc przycięcie działa też w czytnikach bez clip-rule. Identyfikator zależy od treści: kilka rysunków w jednym HTML się nie myli.
	clip := ""
	if len(holes) > 0 {
		var d strings.Builder
		corners := func(ps ...float64) {
			for i := 0; i < len(ps); i += 2 {
				if i == 0 {
					d.WriteString(" M")
				} else {
					d.WriteString(" L")
				}
				d.WriteString(num(ps[i]) + " " + num(ps[i+1]))
			}
		}
		corners(x0, y0, x0+w, y0, x0+w, y0+h, x0, y0+h)
		for _, o := range holes {
			corners(o.X0, o.Y0, o.X0, o.Y1, o.X1, o.Y1, o.X1, o.Y0)
		}
		sum := fnv.New32a()
		sum.Write([]byte(d.String()))
		clip = fmt.Sprintf("label-holes-%08x", sum.Sum32())
		b.WriteString(`<defs><clipPath id="` + clip + `"><path d="` + d.String()[1:] + `"/></clipPath></defs>` + "\n")
	}
	// Kolejne elementy o tych samych atrybutach dziedziczonych stoją we wspólnej grupie, która niesie
	// te atrybuty: obrys kształtów (i wypełnienie, gdy wszystkie mają to samo), wypełnienie kształtów
	// bez obrysu, kolor i wyrównanie tekstów. Kolejne elementy przycinane otworami pod podpisami stoją
	// w jednej grupie przycięcia. Plik jest mniejszy, wygląd ten sam.
	type run struct {
		end      int    // indeks za ostatnim elementem grupy
		fill     string // wspólne wypełnienie zapisane na grupie; puste, gdy go nie ma
		fillDone bool   // wypełnienie elementów jest na grupie
	}
	runs := map[int]run{}
	for k := 0; k < len(items); {
		key := items[k].shared()
		e := k + 1
		for key != "" && e < len(items) && items[e].shared() == key {
			e++
		}
		if e-k >= 2 {
			r := run{end: e}
			if items[k].Kind != Text {
				r.fill, r.fillDone = commonFill(items[k:e])
			}
			runs[k] = r
		}
		k = e
	}
	inRun, runEnd, fillOnGroup := false, 0, false
	clipOpen := false
	closeClip := func() {
		if clipOpen {
			b.WriteString("</g>\n")
			clipOpen = false
		}
	}
	for k, it := range items {
		if inRun && k == runEnd {
			closeClip()
			b.WriteString("</g>\n")
			inRun, fillOnGroup = false, false
		}
		if r, ok := runs[k]; ok {
			closeClip()
			inRun, runEnd, fillOnGroup = true, r.end, r.fillDone
			b.WriteString("<g")
			if it.Kind == Text {
				attr(&b, "fill", it.Fill)
				if it.Anchor != "" && it.Anchor != "start" {
					attr(&b, "text-anchor", it.Anchor)
				}
			} else {
				if fillOnGroup {
					attr(&b, "fill", r.fill)
					if it.FillOpacity > 0 && it.FillOpacity < 1 {
						attr(&b, "fill-opacity", num(it.FillOpacity))
					}
				}
				if it.Stroke != "" {
					it.strokeAttrs(&b)
				}
			}
			b.WriteString(">\n")
		}
		grouped := inRun
		cut := clip != "" && Cut(it, holes)
		if cut && !clipOpen {
			b.WriteString(`<g clip-path="url(#` + clip + `)">` + "\n")
			clipOpen = true
		} else if !cut {
			closeClip()
		}
		inherit := inheritance{stroke: grouped, fill: grouped && fillOnGroup}
		switch it.Kind {
		case Rect:
			b.WriteString("<rect")
			s.class(&b, it.Role)
			attr(&b, "x", num(it.X))
			attr(&b, "y", num(it.Y))
			attr(&b, "width", num(it.W))
			attr(&b, "height", num(it.H))
			if it.RX > 0 {
				attr(&b, "rx", num(it.RX))
			}
			it.paint(&b, inherit)
			b.WriteString("/>\n")
		case Line:
			b.WriteString("<line")
			s.class(&b, it.Role)
			attr(&b, "x1", num(it.X))
			attr(&b, "y1", num(it.Y))
			attr(&b, "x2", num(it.X2))
			attr(&b, "y2", num(it.Y2))
			it.paint(&b, inherit)
			b.WriteString("/>\n")
		case Polyline, Polygon:
			name := "polyline"
			if it.Kind == Polygon {
				name = "polygon"
			}
			b.WriteString("<" + name)
			s.class(&b, it.Role)
			attr(&b, "points", points(it.Points))
			it.paint(&b, inherit)
			b.WriteString("/>\n")
		case Circle:
			b.WriteString("<circle")
			s.class(&b, it.Role)
			attr(&b, "cx", num(it.X))
			attr(&b, "cy", num(it.Y))
			attr(&b, "r", num(it.R))
			it.paint(&b, inherit)
			b.WriteString("/>\n")
		case Ellipse:
			b.WriteString("<ellipse")
			s.class(&b, it.Role)
			attr(&b, "cx", num(it.X))
			attr(&b, "cy", num(it.Y))
			attr(&b, "rx", num(it.W/2))
			attr(&b, "ry", num(it.H/2))
			it.paint(&b, inherit)
			b.WriteString("/>\n")
		case Path:
			b.WriteString("<path")
			s.class(&b, it.Role)
			attr(&b, "d", pathData(it.Segments))
			it.paint(&b, inherit)
			b.WriteString("/>\n")
		case Text:
			b.WriteString("<text")
			attr(&b, "id", it.ID)
			s.class(&b, it.Role)
			attr(&b, "x", num(it.X))
			attr(&b, "y", num(it.Y))
			if it.Anchor != "" && it.Anchor != "start" && !grouped {
				attr(&b, "text-anchor", it.Anchor)
			}
			if it.FontSize > 0 && it.FontSize != s.FontSize {
				attr(&b, "font-size", num(it.FontSize))
			}
			if it.Family != "" {
				attr(&b, "font-family", it.Family)
			}
			if it.Bold {
				attr(&b, "font-weight", "bold")
			}
			if it.Italic {
				attr(&b, "font-style", "italic")
			}
			if !grouped {
				attr(&b, "fill", it.Fill)
			}
			if it.Vertical {
				attr(&b, "transform", "rotate(-90 "+num(it.X)+" "+num(it.Y)+")")
			}
			b.WriteString(">")
			b.WriteString(Escape(it.Text))
			b.WriteString("</text>\n")
		}
	}
	closeClip()
	if inRun {
		b.WriteString("</g>\n")
	}
	// Odsyłacze na końcu, nad wszystkim: kształt i podpis pola leżą w różnych warstwach, więc element
	// <a> obejmuje przezroczysty prostokąt pola. Wypełnienie z zerowym kryciem (a nie "none") łapie
	// kliknięcia w całym prostokącie (pointer-events: visiblePainted).
	for _, ln := range s.Links {
		b.WriteString("<a")
		attr(&b, "xlink:href", ln.Href)
		attr(&b, "target", ln.Target)
		b.WriteString(">")
		if ln.Title != "" {
			b.WriteString("<title>")
			b.WriteString(Escape(ln.Title))
			b.WriteString("</title>")
		}
		b.WriteString("<rect")
		s.class(&b, "node-link")
		attr(&b, "x", num(ln.X0))
		attr(&b, "y", num(ln.Y0))
		attr(&b, "width", num(ln.Width()))
		attr(&b, "height", num(ln.Height()))
		attr(&b, "fill", "#000")
		attr(&b, "fill-opacity", "0")
		b.WriteString("/></a>\n")
	}
	b.WriteString("</svg>\n")
	return []byte(b.String())
}
