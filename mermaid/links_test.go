package mermaid

import (
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/polestorm/gomermaidgo/fonts"
	"github.com/polestorm/gomermaidgo/internal/bridge"
	"github.com/polestorm/gomermaidgo/internal/scene"
)

var underline = regexp.MustCompile(`<line class="link-underline" x1="([^"]+)" y1="([^"]+)"`)

// REQ: FLOW-032
func TestLinkLook(t *testing.T) {
	cases := []struct {
		name, src string
		opts      []Option
		color     string // oczekiwany kolor podpisu i podkreślenia
		lines     int
	}{
		{"plain", "A[Text]\nclick A \"a.md\"", nil, linkColor, 1},
		{"two lines", "A[One<br>Two]\nclick A \"a.md\"", nil, linkColor, 2},
		{"bold part", "A[One <b>two</b> three]\nclick A \"a.md\"", nil, linkColor, 1},
		{"emoji", "A[One 🛒 two]\nclick A \"a.md\"", nil, linkColor, 1},
		{"neighbours", "A[One] --- C[Hub]\nB[Two] --- C\nclick A \"a.md\"\nclick B \"b.md\"", nil, linkColor, 2},
		{"author colour", "A[Text]\nstyle A color:#b42318\nclick A \"a.md\"", nil, "#b42318", 1},
		{"dark fill", "A[Text]\nstyle A fill:#123a63\nclick A \"a.md\"", nil, "#1b1f24", 1},
		{"dark theme", "A[Text]\nclick A \"a.md\"", []Option{WithTheme(ThemeDark)}, linkColorLight, 1},
		{"dropped address", "A[Text]\nclick A \"javascript:x\"", nil, "", 0},
		{"no link", "A[Text]", nil, "", 0},
	}
	for _, c := range cases {
		src := "flowchart TD\n" + c.src
		svg, err := Render(src, append(c.opts, WithClasses())...)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		out := string(svg)
		if n := len(underline.FindAllString(out, -1)); n != c.lines {
			t.Errorf("%s: %d underlines, want %d", c.name, n, c.lines)
		}
		if c.color != "" && (!strings.Contains(out, `fill="`+c.color+`"`) || !strings.Contains(out, `stroke="`+c.color+`"`)) {
			t.Errorf("%s: label and underline should have colour %s:\n%s", c.name, c.color, out)
		}
		if c.color != linkColor && strings.Contains(out, linkColor) {
			t.Errorf("%s: unexpected link colour", c.name)
		}
		// PDF i PNG biorą scenę bez wyglądu odsyłacza.
		sc, _, err := bridge.Build(src, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range sc.Items {
			if it.Role == "link-underline" || it.Fill == linkColor {
				t.Errorf("%s: link look in the PDF/PNG scene", c.name)
			}
		}
	}
}

// Rysunek zwinięty składa się z kawałków: numery odsyłaczy muszą wskazywać odsyłacze całości.
//
// REQ: FLOW-032
func TestLinkLookFolded(t *testing.T) {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	for i := 0; i < 30; i++ {
		id, next := string(rune('A'+i%26))+strings.Repeat("x", i/26), string(rune('A'+(i+1)%26))+strings.Repeat("x", (i+1)/26)
		b.WriteString(id + "[Step number " + id + "] --> " + next + "[Step number " + next + "]\nclick " + id + " \"" + id + ".md\"\n")
	}
	b.WriteString("style Z color:#b42318\n")
	sc, _, err := build(b.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if bb := sc.Bounds(); bb.Width() > 3000 {
		t.Fatalf("the chain should be folded, width %v", bb.Width())
	}
	for _, it := range sc.Items {
		if it.Link == 0 {
			continue
		}
		ln, ib := sc.Links[it.Link-1], it.Bounds()
		if ib.X0 < ln.X0 || ib.X1 > ln.X1 || ib.Y0 < ln.Y0 || ib.Y1 > ln.Y1 {
			t.Errorf("label %q points to the link %s of another node", it.Text, ln.Href)
		}
		if ln.KeepColor != (ln.Href == "Z.md") {
			t.Errorf("%s: KeepColor = %v", ln.Href, ln.KeepColor)
		}
	}
}

// W encji i klasie odsyłaczem wygląda tylko nagłówek; kolor autora zostaje.
//
// REQ: ER-006, CLS-011
func TestLinkLookTables(t *testing.T) {
	cases := []struct {
		name, src string
		color     string
	}{
		{"entity", "erDiagram\nZAMOWIENIE {\n  int id PK\n  int klient FK\n}\nclick ZAMOWIENIE \"/t/zamowienie\"", linkColor},
		{"entity author colour", "erDiagram\nZAMOWIENIE {\n  int id PK\n}\nstyle ZAMOWIENIE color:#b42318\nclick ZAMOWIENIE \"/t/zamowienie\"", "#b42318"},
		{"class", "classDiagram\nclass Konto {\n  +int saldo\n  +wplac()\n}\nlink Konto \"konto.md\"", linkColor},
	}
	for _, c := range cases {
		sc, _, err := build(c.src, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		markLinks(sc, LinkStyle{})
		var heads, underlines int
		for _, it := range sc.Items {
			switch {
			case it.Role == "link-underline":
				underlines++
			case it.Link != 0:
				if it.Role != "node-label" {
					t.Errorf("%s: %s %q looks like a link", c.name, it.Role, it.Text)
				}
				if it.Fill != c.color {
					t.Errorf("%s: header colour %s, want %s", c.name, it.Fill, c.color)
				}
				heads++
			case it.Kind == scene.Text && it.Fill == linkColor:
				t.Errorf("%s: %q has the link colour", c.name, it.Text)
			}
		}
		if heads != 1 || underlines != 1 {
			t.Errorf("%s: %d linked labels and %d underlines, want 1 and 1", c.name, heads, underlines)
		}
		if len(sc.Links) != 1 {
			t.Errorf("%s: %d links, want 1", c.name, len(sc.Links))
		}
	}
}

// REQ: COM-010
func TestWithLinks(t *testing.T) {
	links := WithLinks(func(id string) string {
		switch id {
		case "A", "ZAMOWIENIE", "Konto", "Gotowe":
			return "/t/" + strings.ToLower(id)
		case "B":
			return "javascript:alert(1)"
		}
		return ""
	})
	cases := []struct{ name, src, want string }{
		{"flowchart", "flowchart LR\nA --> B --> C\nclick A \"old.md\" \"Stara\"\nclick C \"c.md\"", `xlink:href="/t/a"`},
		{"er", "erDiagram\nZAMOWIENIE ||--o{ POZYCJA : ma", `xlink:href="/t/zamowienie"`},
		{"class", "classDiagram\nKonto <|-- Lokata", `xlink:href="/t/konto"`},
		{"state", "stateDiagram-v2\n[*] --> Gotowe", `xlink:href="/t/gotowe"`},
	}
	for _, c := range cases {
		svg, err := Render(c.src, links)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		out := string(svg)
		if !strings.Contains(out, c.want) {
			t.Errorf("%s: no %s", c.name, c.want)
		}
		if strings.Count(out, "<a ") != 1+strings.Count(c.src, "c.md") {
			t.Errorf("%s: %d links", c.name, strings.Count(out, "<a "))
		}
		if strings.Contains(out, "javascript") || strings.Contains(out, "old.md") || strings.Contains(out, "Stara") {
			t.Errorf("%s: dropped or replaced link in the drawing", c.name)
		}
	}
	// Funkcja zwracająca pusty adres nie zmienia rysunku.
	src := "flowchart LR\nA --> B"
	plain, _ := Render(src)
	none, _ := Render(src, WithLinks(func(string) string { return "" }))
	if string(plain) != string(none) {
		t.Error("WithLinks returning nothing changed the drawing")
	}
}

// REQ: COM-011
// A line set in one style throughout is anchored in the middle of its field like a plain line, so a
// viewer that draws the style narrower or wider than measured keeps the text centred over its underline.
func TestOneStyleLineIsCentred(t *testing.T) {
	for _, src := range []string{
		"flowchart TB\na[\"<b>GoSqlDiffGo</b>\"]\nclick a \"https://example.com\"",
		"flowchart TB\na[\"<i>GoSqlDiffGo</i>\"]\nclick a \"https://example.com\"",
		"mindmap\n  root\n    \"`*GoSqlDiffGo*`\"",
	} {
		sc, _, err := build(src, []Option{WithFont(fonts.Arimo()), WithFontFamily(fonts.DefaultFamily)})
		if err != nil {
			t.Fatal(err)
		}
		markLinks(sc, LinkStyle{})
		var styled *scene.Item
		for k := range sc.Items {
			if it := &sc.Items[k]; it.Kind == scene.Text && (it.Bold || it.Italic) {
				styled = it
			}
		}
		if styled == nil || styled.Anchor != "middle" {
			t.Errorf("%q: the styled line should be anchored in the middle: %+v", src, styled)
			continue
		}
		for _, it := range sc.Items {
			if it.Role == "link-underline" && math.Abs((it.X+it.X2)/2-styled.X) > 0.01 {
				t.Errorf("%q: underline %v–%v is not centred on %v", src, it.X, it.X2, styled.X)
			}
		}
	}
}
