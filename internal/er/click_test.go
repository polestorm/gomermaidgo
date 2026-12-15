package er

import (
	"testing"

	"github.com/polestorm/gomermaidgo/internal/graph"
)

// REQ: ER-006
func TestClickLinks(t *testing.T) {
	g, err := Parse("erDiagram\nclick ZAMOWIENIE \"/t/zamowienie\"\nZAMOWIENIE ||--o{ POZYCJA_ZAM : ma\n" +
		"click POZYCJA_ZAM href \"/t/pozycja_zam\" \"Pozycje\" _blank\nclick \"KLIENT FIRMOWY\" \"/t/klient\"\n\"KLIENT FIRMOWY\" ||--o{ ZAMOWIENIE : sklada\n" +
		"click ZAMOWIENIE call f()\nclick KLIENT_X \"/t/x\"\nclick ||--o{ ZAMOWIENIE : click\nclick {\n  int id PK\n}\nclick POZYCJA_ZAM \"javascript:x\"")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]graph.Link{
		"ZAMOWIENIE":     {Href: "/t/zamowienie"},
		"POZYCJA_ZAM":    {Href: "/t/pozycja_zam", Title: "Pozycje", Target: "_blank"},
		"KLIENT FIRMOWY": {Href: "/t/klient"},
		"click":          {},
	}
	for id, l := range want {
		n := g.Node(id)
		if n == nil {
			t.Errorf("no entity %q", id)
			continue
		}
		if n.Link != l {
			t.Errorf("%s: link %+v, want %+v", id, n.Link, l)
		}
	}
	if g.Node("KLIENT_X") != nil {
		t.Error("click must not create an entity")
	}
	if len(g.Node("click").Table) != 1 {
		t.Error("an entity named click keeps its attribute block")
	}
	for _, src := range []string{`click A "x`, `click A href x`, `click A "x" _new`, `click A "x" "t" "u"`} {
		if _, err := Parse("erDiagram\nA ||--o{ B : r\n" + src); err == nil {
			t.Errorf("%s: want an error", src)
		}
	}
}
