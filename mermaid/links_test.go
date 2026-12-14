package mermaid

import (
	"regexp"
	"strings"
	"testing"

	"github.com/polestorm/gomermaidgo/internal/bridge"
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
