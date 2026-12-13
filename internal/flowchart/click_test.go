package flowchart

import (
	"errors"
	"testing"

	"github.com/polestorm/gomermaidgo/internal/graph"
	"github.com/polestorm/gomermaidgo/internal/syntax"
)

// REQ: FLOW-031
func TestClickLinks(t *testing.T) {
	cases := []struct {
		name, stmt string
		want       graph.Link
	}{
		{"address", `click A "sub/plik.md#sekcja"`, graph.Link{Href: "sub/plik.md#sekcja"}},
		{"href", `click A href "https://example.org"`, graph.Link{Href: "https://example.org"}},
		{"tooltip and target", `click A href "https://example.org" "Open it" _blank`, graph.Link{Href: "https://example.org", Title: "Open it", Target: "_blank"}},
		{"target without tooltip", "click A \"mailto:a@example.org\"\t_self", graph.Link{Href: "mailto:a@example.org", Target: "_self"}},
		{"semicolon in address", `click A "a.md?x=1;y=2"`, graph.Link{Href: "a.md?x=1;y=2"}},
		{"callback", `click A callback`, graph.Link{}},
		{"call", `click A call callback("x") "tip"`, graph.Link{}},
		{"javascript", `click A "javascript:alert(1)"`, graph.Link{}},
		{"javascript upper case", `click A href "JavaScript:alert(1)"`, graph.Link{}},
		{"data", `click A "data:text/html,x"`, graph.Link{}},
		{"tab in scheme", "click A \"java\tscript:alert(1)\"", graph.Link{}},
		{"unknown node", `click B "x.md"`, graph.Link{}},
	}
	for _, c := range cases {
		g, err := Parse("flowchart LR\nA --> C\n" + c.stmt)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got := g.Node("A").Link; got != c.want {
			t.Errorf("%s: link %+v, want %+v", c.name, got, c.want)
		}
	}
	// Pole zdefiniowane po instrukcji click też dostaje odsyłacz; kolejny odsyłacz zastępuje wcześniejszy.
	g, err := Parse("flowchart LR\nclick A \"one.md\"\nclick A \"two.md\"\nA --> C")
	if err != nil || g.Node("A").Link.Href != "two.md" {
		t.Errorf("later node: %v %+v", err, g)
	}
}

// REQ: FLOW-031
func TestClickErrors(t *testing.T) {
	for _, stmt := range []string{
		`click A "x.md`,
		`click A href x.md`,
		`click A "x.md" "tip" "more"`,
		`click A "x.md" _new`,
		`click A "x.md" _blank "tip"`,
		`click A "x.md" _blank _top`,
	} {
		_, err := Parse("flowchart LR\nA --> C\n" + stmt)
		var se *syntax.Error
		if !errors.As(err, &se) || se.Line != 3 || se.Code != CodeStatement {
			t.Errorf("%s: error %v, want %s in line 3", stmt, err, CodeStatement)
		}
	}
}
