package class

import (
	"testing"

	"github.com/polestorm/gomermaidgo/internal/graph"
)

// REQ: CLS-011
func TestClickLinks(t *testing.T) {
	g, err := Parse("classDiagram\nclass A\nclass B\nclass C\nclass D\nclick A href \"a.md\" \"Klasa A\"\nlink B \"https://example.org/b\" _blank\n" +
		"click C call f()\ncallback D \"f\"\nlink D \"javascript:x\"\nclick --> A\nclick : +int pole")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]graph.Link{
		"A": {Href: "a.md", Title: "Klasa A"},
		"B": {Href: "https://example.org/b", Target: "_blank"},
		"C": {},
		"D": {},
	}
	for id, l := range want {
		if got := g.Node(id).Link; got != l {
			t.Errorf("%s: link %+v, want %+v", id, got, l)
		}
	}
	if n := g.Node("click"); n == nil || len(n.Members) != 1 {
		t.Error("a class named click in a relation and with a member stays a class")
	}
	if _, err := Parse("classDiagram\nclass A\nlink A \"x"); err == nil {
		t.Error("unterminated link: want an error")
	}
}
