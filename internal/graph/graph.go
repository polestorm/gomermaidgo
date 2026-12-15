// Package graph to wspólny model diagramów grafowych: schematu blokowego i diagramu stanów.
// Parsery budują ten model, układ warstwowy go rozmieszcza.
package graph

import (
	"fmt"
	"strings"

	"github.com/polestorm/gomermaidgo/internal/syntax"
)

// Limity chroniące układ przed wejściem, którego nie da się sensownie narysować.
const (
	MaxNodes   = 500
	MaxEdges   = 1000
	MaxNesting = 10
	// MaxEdgeLength to najdłuższa krawędź w warstwach (dodatkowe znaki linii, FLOW-005). Koszt układu
	// rośnie z kwadratem długości krawędzi: krawędź z 2500 znaków „=” (wejście z fuzzingu
	// mermaid.FuzzRender/3581d93732840db8) układała się ponad 10 s.
	MaxEdgeLength = 64
	// MaxTotalLength to najwyższa suma długości wszystkich krawędzi w warstwach (ADR 0018). Koszt układu
	// rośnie z liczbą punktów pośrednich krawędzi: listy z „&” dają z jednej linii ok. 1000 krawędzi po
	// 16 warstw (wejścia z fuzzingu pdf.FuzzRender/afec771c9df3264e i podobne), które układały się 5–8 s.
	MaxTotalLength = 4000
	CodeLimit      = "graph-limit"
	CodeInvalid    = "graph-invalid"
)

// Direction to kierunek układu.
type Direction string

const (
	TopBottom Direction = "TB"
	BottomTop Direction = "BT"
	LeftRight Direction = "LR"
	RightLeft Direction = "RL"
)

// ParseDirection czyta kierunek; „TD” jest synonimem „TB”.
func ParseDirection(s string) (Direction, bool) {
	switch s {
	case "TB", "TD":
		return TopBottom, true
	case "BT":
		return BottomTop, true
	case "LR":
		return LeftRight, true
	case "RL":
		return RightLeft, true
	}
	return "", false
}

// Shape to kształt węzła.
type Shape string

const (
	Rect             Shape = "rect"
	Round            Shape = "round"
	Stadium          Shape = "stadium"
	Subroutine       Shape = "subroutine"
	Cylinder         Shape = "cylinder"
	Document         Shape = "document"       // dokument: prostokąt z falistym dołem
	LinedDocument    Shape = "lined-document" // dokument z pionową kreską przy lewym boku
	Collapsed        Shape = "collapsed"      // zwinięty kontener: tytuł, kreska i trzy kropki
	Circle           Shape = "circle"
	DoubleCircle     Shape = "double-circle"
	Asymmetric       Shape = "asymmetric"
	Rhombus          Shape = "rhombus"
	Hexagon          Shape = "hexagon"
	Parallelogram    Shape = "parallelogram"
	ParallelogramAlt Shape = "parallelogram-alt"
	Trapezoid        Shape = "trapezoid"
	TrapezoidAlt     Shape = "trapezoid-alt"
	LoopLimit        Shape = "loop-limit" // granica pętli: prostokąt ze ściętymi górnymi narożnikami
	StateStart       Shape = "state-start"
	StateEnd         Shape = "state-end"
	Choice           Shape = "choice"
	Fork             Shape = "fork"
	Join             Shape = "join"
	Entity           Shape = "entity"      // encja diagramu związków: nagłówek i tabela atrybutów
	Class            Shape = "class"       // klasa: nazwa, atrybuty, metody
	Requirement      Shape = "requirement" // wymaganie albo element: rodzaj, nazwa i pola w jednym przedziale
	UseCase          Shape = "usecase"     // przypadek użycia: elipsa z tekstem
	Actor            Shape = "actor"       // aktor: postać z podpisem pod nią
	NoteBox          Shape = "note"        // notatka przypięta krawędzią do węzła
)

// LineStyle to rodzaj linii krawędzi.
type LineStyle string

const (
	Normal    LineStyle = "normal"
	Thick     LineStyle = "thick"
	Dotted    LineStyle = "dotted"
	Invisible LineStyle = "invisible"
)

// Head to zakończenie krawędzi.
type Head string

const (
	NoHead     Head = "none"
	ArrowHead  Head = "arrow"
	CircleHead Head = "circle"
	CrossHead  Head = "cross"

	// Liczności związku w diagramie związków encji (notacja „kurzej stopki”).
	OnlyOne    Head = "only-one"
	ZeroOrOne  Head = "zero-or-one"
	OneOrMore  Head = "one-or-more"
	ZeroOrMore Head = "zero-or-more"

	// Zakończenia relacji diagramu klas.
	Triangle      Head = "triangle"       // dziedziczenie, realizacja: pusty trójkąt
	DiamondFilled Head = "diamond-filled" // kompozycja
	DiamondHollow Head = "diamond-hollow" // agregacja
	OpenArrow     Head = "open-arrow"     // asocjacja skierowana, zależność: otwarty grot
)

// Node to węzeł. Parent to identyfikator podgrafu albo pusty napis.
type Node struct {
	ID     string
	Label  []string
	Shape  Shape
	Parent string
	Line   int

	// Explicit mówi, że źródło podało kształt albo opis węzła (a nie tylko identyfikator).
	Explicit bool

	Paint Paint // wygląd narzucony przez źródło

	// Table to wiersze tabeli atrybutów encji: typ, nazwa, klucze, komentarz.
	Table [][]string

	// Odmiana kształtu: dla aktora „hollow” (postać obrysowana konturem); Business dodaje ukośną
	// kreskę aktora albo przypadku użycia biznesowego.
	Variant  string
	Business bool

	// Klasa: adnotacja (np. „interface”) i składowe w kolejności ze źródła.
	Annotation string
	Members    []Member

	// Link to odsyłacz pola (click … href); pusty Href: pole bez odsyłacza.
	Link Link
}

// Link to odsyłacz pola: adres, podpowiedź (pusta: bez podpowiedzi) i okno docelowe (_blank, _self,
// _parent, _top; puste: bez atrybutu).
type Link struct{ Href, Title, Target string }

// SafeHref mówi, czy adres może trafić do rysunku jako odsyłacz: adres względny (bez schematu) albo
// ze schematem http, https lub mailto. Inne schematy (javascript:, data:, file: i pozostałe) odpadają,
// bo rysunek nie uruchamia skryptów i nie otwiera danych osadzonych w adresie. Adres ze znakiem
// sterującym albo z białym znakiem na brzegu też odpada: przeglądarki usuwają takie znaki przed
// odczytaniem schematu, więc "java\tscript:" byłby dla nich schematem javascript.
func SafeHref(s string) bool {
	if s == "" || strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return false
		}
	}
	end := strings.IndexAny(s, ":/?#")
	if end < 0 || s[end] != ':' {
		return true // bez schematu: adres względny
	}
	scheme := strings.ToLower(s[:end])
	return scheme == "http" || scheme == "https" || scheme == "mailto"
}

// Member to składowa klasy: atrybut albo metoda. Tekst składowej abstrakcyjnej niesie znaki kursywy.
type Member struct {
	Text   string
	Method bool
	Static bool // rysowana z podkreśleniem
}

// Edge to krawędź. From i To wskazują węzeł albo podgraf.
type Edge struct {
	From, To  string
	Style     LineStyle
	StartHead Head
	EndHead   Head
	MinLen    int  // minimalna liczba warstw między końcami, od 1
	Spread    bool // krawędź wydłużona przy rozkładaniu warstwy liści (fold-ranks)
	Label     []string
	Line      int
	Paint     Paint // wygląd narzucony przez źródło (linkStyle)

	// Opisy przy końcach krawędzi (liczność relacji w diagramie klas).
	StartLabel, EndLabel string
}

// Subgraph to podgraf schematu blokowego albo stan złożony.
type Subgraph struct {
	ID        string
	Title     []string
	Parent    string
	Direction Direction
	Line      int
	Paint     Paint // wygląd narzucony przez źródło

	// Region oznacza region współbieżny stanu złożonego (separator „--”): podgraf podrzędny
	// bez tytułu, rysowany linią przerywaną.
	Region bool

	// Chain > 0 oznacza niewidoczny blok łańcucha zwiniętego w tyle kolumn (TB) albo rzędów (LR);
	// tworzy go układ (WithChain), nie źródło. Snake: co druga kolumna biegnie w przeciwną stronę.
	Chain int
	Snake bool
}

// Note to notatka przy węźle (diagram stanów).
type Note struct {
	Target string
	Side   string // "left" albo "right"
	Text   []string
	Line   int
}

// Graph to cały diagram.
type Graph struct {
	Kind string // "flowchart" albo "state"
	// SourceFills: autor nadał wypełnienie (style, classDef z class lub :::) choć jednemu polu
	// albo ramce. Wygląd nadany przez sam typ diagramu (np. element zewnętrzny C4) się nie liczy.
	SourceFills bool
	Direction   Direction
	Nodes       []*Node
	Edges       []*Edge
	Subgraphs   []*Subgraph
	Notes       []*Note
	Layout      string // "" albo "swimlanes": podgrafy najwyższego poziomu są torami
	AccTitle    string // tytuł dostępności (accTitle)
	AccDescr    string // opis dostępności (accDescr)

	classes  map[string]Paint
	uses     []classUse
	linkUses []classUse

	nodeIndex map[string]*Node
	subIndex  map[string]*Subgraph
	length    int // suma długości krawędzi w warstwach (MaxTotalLength)
}

// New tworzy pusty graf.
func New(kind string) *Graph {
	return &Graph{Kind: kind, Direction: TopBottom, nodeIndex: map[string]*Node{}, subIndex: map[string]*Subgraph{}}
}

// Node zwraca węzeł o podanym identyfikatorze albo nil.
func (g *Graph) Node(id string) *Node { return g.nodeIndex[id] }

// Subgraph zwraca podgraf o podanym identyfikatorze albo nil.
func (g *Graph) Subgraph(id string) *Subgraph { return g.subIndex[id] }

// FlattenNested usuwa podgrafy zagnieżdżone: ich pola trafiają do podgrafu najwyższego poziomu,
// w którym leżą (diagram torów swimlane-beta, gdzie torem jest tylko podgraf najwyższego poziomu).
func (g *Graph) FlattenNested() {
	top := func(id string) string {
		for id != "" && g.subIndex[id] != nil && g.subIndex[id].Parent != "" {
			id = g.subIndex[id].Parent
		}
		return id
	}
	for _, n := range g.Nodes {
		n.Parent = top(n.Parent)
	}
	kept := g.Subgraphs[:0]
	for _, s := range g.Subgraphs {
		if s.Parent == "" {
			kept = append(kept, s)
		} else {
			delete(g.subIndex, s.ID)
		}
	}
	g.Subgraphs = kept
}

// EnsureNode zwraca istniejący węzeł albo tworzy nowy z etykietą równą identyfikatorowi.
// Węzeł bez rodzica, wspomniany wewnątrz podgrafu, staje się jego członkiem.
func (g *Graph) EnsureNode(id, parent string, shape Shape, line int) (*Node, error) {
	if n := g.nodeIndex[id]; n != nil {
		if n.Parent == "" && parent != "" {
			n.Parent = parent
		}
		return n, nil
	}
	if len(g.Nodes) >= MaxNodes {
		return nil, syntax.Errorf(line, CodeLimit, "too many nodes (limit %d)", MaxNodes)
	}
	n := &Node{ID: id, Label: []string{id}, Shape: shape, Parent: parent, Line: line}
	g.Nodes = append(g.Nodes, n)
	g.nodeIndex[id] = n
	return n, nil
}

// AddEdge dopisuje krawędź.
func (g *Graph) AddEdge(e *Edge) error {
	if len(g.Edges) >= MaxEdges {
		return syntax.Errorf(e.Line, CodeLimit, "too many edges (limit %d)", MaxEdges)
	}
	if e.MinLen > MaxEdgeLength {
		return syntax.Errorf(e.Line, CodeLimit, "edge too long: %d ranks (limit %d)", e.MinLen, MaxEdgeLength)
	}
	if e.MinLen < 1 {
		e.MinLen = 1
	}
	if g.length+e.MinLen > MaxTotalLength {
		return syntax.Errorf(e.Line, CodeLimit, "graph too large: its edges span more than %d ranks in total", MaxTotalLength)
	}
	g.length += e.MinLen
	g.Edges = append(g.Edges, e)
	return nil
}

// AddSubgraph dopisuje podgraf.
func (g *Graph) AddSubgraph(s *Subgraph) error {
	if g.subIndex[s.ID] != nil {
		return syntax.Errorf(s.Line, CodeInvalid, "subgraph %q is already defined", s.ID)
	}
	depth := 1
	for p := s.Parent; p != ""; p = g.subIndex[p].Parent {
		depth++
	}
	if depth > MaxNesting {
		return syntax.Errorf(s.Line, CodeLimit, "subgraphs nested too deeply (limit %d)", MaxNesting)
	}
	g.Subgraphs = append(g.Subgraphs, s)
	g.subIndex[s.ID] = s
	return nil
}

// Finish zamyka budowę grafu: identyfikator użyty i jako węzeł, i jako podgraf oznacza
// podgraf (krawędź prowadzi wtedy do ramki), więc taki węzeł znika. Sprawdza też spójność.
func (g *Graph) Finish() error {
	kept := g.Nodes[:0]
	for _, n := range g.Nodes {
		s := g.subIndex[n.ID]
		if s == nil {
			kept = append(kept, n)
			continue
		}
		if n.Explicit && g.Kind == "flowchart" {
			return syntax.Errorf(n.Line, CodeInvalid, "%q is used both as a node and as a subgraph", n.ID)
		}
		if n.Explicit && len(s.Title) == 1 && s.Title[0] == s.ID {
			s.Title = n.Label // opis stanu podany osobno od definicji stanu złożonego
		}
		delete(g.nodeIndex, n.ID)
	}
	g.Nodes = kept

	exists := func(id string) bool { return g.nodeIndex[id] != nil || g.subIndex[id] != nil }
	inside := func(id, ancestor string) bool {
		p := ""
		if n := g.nodeIndex[id]; n != nil {
			p = n.Parent
		} else if s := g.subIndex[id]; s != nil {
			p = s.Parent
		}
		for ; p != ""; p = g.subIndex[p].Parent {
			if p == ancestor {
				return true
			}
		}
		return false
	}
	for _, n := range g.Nodes {
		if n.Parent != "" && g.subIndex[n.Parent] == nil {
			return syntax.Errorf(n.Line, CodeInvalid, "node %q refers to unknown subgraph %q", n.ID, n.Parent)
		}
	}
	for _, e := range g.Edges {
		if !exists(e.From) || !exists(e.To) {
			return syntax.Errorf(e.Line, CodeInvalid, "edge refers to an unknown node")
		}
		// Krawędź między ramką a jej własną zawartością nie ma sensownego rysunku.
		if g.subIndex[e.From] != nil && (e.From == e.To || inside(e.To, e.From)) ||
			g.subIndex[e.To] != nil && inside(e.From, e.To) {
			return syntax.Errorf(e.Line, CodeInvalid, "edge connects %q with its own contents", pick(g.subIndex[e.From] != nil, e.From, e.To))
		}
	}
	for _, n := range g.Notes {
		if !exists(n.Target) {
			return syntax.Errorf(n.Line, CodeInvalid, "note refers to unknown state %q", n.Target)
		}
	}
	if len(g.Nodes) == 0 && len(g.Subgraphs) == 0 {
		return syntax.Errorf(0, CodeInvalid, "diagram has no nodes")
	}
	return g.resolvePaint()
}

func pick(first bool, a, b string) string {
	if first {
		return a
	}
	return b
}

func quote(lines []string) string { return fmt.Sprintf("%q", showMarks(strings.Join(lines, "\n"))) }

// Dump zapisuje graf jako tekst w stałej kolejności; służy za plik wzorcowy parsera.
func (g *Graph) Dump() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", g.Kind, g.Direction)
	if g.Layout != "" {
		fmt.Fprintf(&b, " layout=%s", g.Layout)
	}
	b.WriteByte('\n')
	for _, s := range g.Subgraphs {
		fmt.Fprintf(&b, "subgraph %s title=%s", s.ID, quote(s.Title))
		if s.Parent != "" {
			fmt.Fprintf(&b, " in=%s", s.Parent)
		}
		if s.Direction != "" {
			fmt.Fprintf(&b, " dir=%s", s.Direction)
		}
		if s.Region {
			b.WriteString(" region")
		}
		b.WriteString(s.Paint.dump())
		b.WriteByte('\n')
	}
	for _, n := range g.Nodes {
		fmt.Fprintf(&b, "node %s %s %s", n.ID, n.Shape, quote(n.Label))
		if n.Parent != "" {
			fmt.Fprintf(&b, " in=%s", n.Parent)
		}
		b.WriteString(n.Paint.dump())
		b.WriteByte('\n')
		for _, row := range n.Table {
			fmt.Fprintf(&b, "  attribute %q\n", row)
		}
		if n.Annotation != "" {
			fmt.Fprintf(&b, "  annotation %q\n", n.Annotation)
		}
		if n.Link.Href != "" {
			fmt.Fprintf(&b, "  link %q title=%q target=%q\n", n.Link.Href, n.Link.Title, n.Link.Target)
		}
		for _, m := range n.Members {
			kind := "attribute"
			if m.Method {
				kind = "method"
			}
			if m.Static {
				kind += " static"
			}
			fmt.Fprintf(&b, "  %s %q\n", kind, m.Text)
		}
	}
	for _, e := range g.Edges {
		fmt.Fprintf(&b, "edge %s -> %s %s %s/%s len=%d", e.From, e.To, e.Style, e.StartHead, e.EndHead, e.MinLen)
		if len(e.Label) > 0 {
			fmt.Fprintf(&b, " %s", quote(e.Label))
		}
		if e.StartLabel != "" || e.EndLabel != "" {
			fmt.Fprintf(&b, " ends=%q/%q", e.StartLabel, e.EndLabel)
		}
		b.WriteString(e.Paint.dump())
		b.WriteByte('\n')
	}
	for _, n := range g.Notes {
		fmt.Fprintf(&b, "note %s of %s %s\n", n.Side, n.Target, quote(n.Text))
	}
	return b.String()
}

// Texts zwraca wszystkie teksty, które mają trafić na rysunek, linia po linii.
func (g *Graph) Texts() []string {
	var out []string
	add := func(lines []string) {
		for _, s := range lines {
			if s = Plain(s); s != "" {
				out = append(out, s)
			}
		}
	}
	for _, s := range g.Subgraphs {
		add(s.Title)
	}
	for _, n := range g.Nodes {
		if n.Annotation != "" {
			add([]string{"«" + n.Annotation + "»"})
		}
		add(n.Label)
		for _, row := range n.Table {
			add(row)
		}
		for _, m := range n.Members {
			add([]string{m.Text})
		}
	}
	for _, e := range g.Edges {
		add(e.Label)
		add([]string{e.StartLabel, e.EndLabel})
	}
	for _, n := range g.Notes {
		add(n.Text)
	}
	return out
}

// Part zwraca graf złożony z podanych węzłów i podgrafów: krawędzie, których oba końce należą do
// części, notatki przy jej węzłach i te same ustawienia. Węzły, krawędzie i podgrafy są wspólne
// z grafem źródłowym (nie są kopiowane), więc części nie wolno zmieniać.
func (g *Graph) Part(nodes, subs map[string]bool) *Graph {
	out := New(g.Kind)
	out.Direction, out.Layout, out.AccTitle, out.AccDescr = g.Direction, g.Layout, g.AccTitle, g.AccDescr
	for _, n := range g.Nodes {
		if nodes[n.ID] {
			out.Nodes = append(out.Nodes, n)
			out.nodeIndex[n.ID] = n
		}
	}
	for _, s := range g.Subgraphs {
		if subs[s.ID] {
			out.Subgraphs = append(out.Subgraphs, s)
			out.subIndex[s.ID] = s
		}
	}
	in := func(id string) bool { return nodes[id] || subs[id] }
	for _, e := range g.Edges {
		if in(e.From) && in(e.To) {
			out.Edges = append(out.Edges, e)
		}
	}
	for _, n := range g.Notes {
		if nodes[n.Target] {
			out.Notes = append(out.Notes, n)
		}
	}
	return out
}

// WithChain zwraca kopię grafu, w której węzły ids (łańcuch o wspólnym rodzicu) leżą w nowym,
// niewidocznym podgrafie zwiniętym w columns kolumn. Węzły spoza łańcucha, krawędzie i podgrafy
// są wspólne z oryginałem; zmienione węzły są kopiami.
func (g *Graph) WithChain(ids []string, columns int, snake bool) *Graph {
	out := New(g.Kind)
	out.Direction, out.Layout, out.AccTitle, out.AccDescr, out.SourceFills = g.Direction, g.Layout, g.AccTitle, g.AccDescr, g.SourceFills
	in := map[string]bool{}
	for _, id := range ids {
		in[id] = true
	}
	parent, line := "", 0
	if n := g.nodeIndex[ids[0]]; n != nil {
		parent, line = n.Parent, n.Line
	}
	id := fmt.Sprintf("\x00chain%d", len(g.Subgraphs))
	for _, s := range g.Subgraphs {
		out.Subgraphs = append(out.Subgraphs, s)
		out.subIndex[s.ID] = s
	}
	block := &Subgraph{ID: id, Parent: parent, Line: line, Chain: columns, Snake: snake}
	out.Subgraphs = append(out.Subgraphs, block)
	out.subIndex[id] = block
	for _, n := range g.Nodes {
		if in[n.ID] {
			c := *n
			c.Parent = id
			n = &c
		}
		out.Nodes = append(out.Nodes, n)
		out.nodeIndex[n.ID] = n
	}
	out.Edges, out.Notes = g.Edges, g.Notes
	return out
}
