package mermaid

import (
	"regexp"
	"strings"
	"testing"
)

// grammar has a non-terminal used twice (Digit), one without a rule (Letter), a terminal and a special
// sequence, in EBNF.
const grammar = "railroad-ebnf-beta\nNumber = Digit, { Digit } ;\nDigit = \"0\" | \"1\" | ? any digit ? ;\nWord = Letter ;\n"

var linkHref = regexp.MustCompile(`<a xlink:href="([^"]*)"`)

// REQ: COM-012
func TestRailroadLinks(t *testing.T) {
	asked := map[string]int{}
	links := WithLinks(func(name string) string {
		asked[name]++
		switch name {
		case "Digit":
			return "#rule-Digit"
		case "Letter":
			return "javascript:alert(1)"
		}
		return ""
	})
	svg, err := Render(grammar, links)
	if err != nil {
		t.Fatal(err)
	}
	out := string(svg)
	hrefs := linkHref.FindAllStringSubmatch(out, -1)
	if len(hrefs) != 2 || hrefs[0][1] != "#rule-Digit" || hrefs[1][1] != "#rule-Digit" {
		t.Errorf("links %v, want #rule-Digit twice:\n%s", hrefs, out)
	}
	for name := range asked {
		if name != "Digit" && name != "Letter" {
			t.Errorf("the function was asked about %q, which is not a non-terminal", name)
		}
	}
	if strings.Contains(out, "javascript:") {
		t.Errorf("an unsafe address reached the drawing")
	}
	if n := len(underline.FindAllString(mustRender(t, grammar, links, WithClasses()), -1)); n != 2 {
		t.Errorf("%d underlines, want 2", n)
	}
	// The other headers draw non-terminals too.
	for _, src := range []string{
		"railroad-abnf-beta\nnumber = 1*digit ;\ndigit = %x30-39 ;\n",
		"railroad-peg-beta\nNumber <- Digit+ ;\nDigit <- [0-9] ;\n",
		"railroad-beta\nnumber = oneOrMore(nonterminal(\"digit\")) ;\n",
	} {
		out := mustRender(t, src, WithLinks(func(string) string { return "#x" }))
		if len(linkHref.FindAllString(out, -1)) != 1 {
			t.Errorf("one link expected:\n%s", out)
		}
	}
	// A function that gives no address leaves the drawing as it is.
	if plain, none := mustRender(t, grammar), mustRender(t, grammar, WithLinks(func(string) string { return "" })); plain != none {
		t.Errorf("WithLinks without addresses changed the drawing")
	}
}

// REQ: COM-013
func TestRailroadAnchors(t *testing.T) {
	ids := func(prefix string) Option {
		return WithAnchors(func(name string) string { return prefix + name })
	}
	out := mustRender(t, grammar, ids("g1-"))
	for _, want := range []string{`<text id="g1-Number"`, `<text id="g1-Digit"`, `<text id="g1-Word"`} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing:\n%s", want, out)
		}
	}
	if n := strings.Count(out, " id="); n != 3 {
		t.Errorf("%d ids, want 3 (only rule names)", n)
	}
	// Invalid ids and a repeated id are dropped.
	for _, bad := range []string{"1x-", "a b", "ą", "a\"", ""} {
		if out := mustRender(t, grammar, ids(bad)); strings.Contains(out, " id=") && bad != "" {
			t.Errorf("prefix %q: an invalid id was kept:\n%s", bad, out)
		}
	}
	same := mustRender(t, grammar, WithAnchors(func(string) string { return "rule" }))
	if n := strings.Count(same, ` id="rule"`); n != 1 {
		t.Errorf("a repeated id is written %d times, want once", n)
	}
	if mustRender(t, grammar) != mustRender(t, grammar, WithAnchors(func(string) string { return "" })) {
		t.Errorf("WithAnchors without ids changed the drawing")
	}
	// Other diagrams get no ids.
	if out := mustRender(t, "flowchart LR\nA --> B", ids("x")); strings.Contains(out, " id=") {
		t.Errorf("ids in a flowchart:\n%s", out)
	}
}

// REQ: COM-014
func TestLinkStyle(t *testing.T) {
	links := WithLinks(func(name string) string { return "#" + name })
	flow := "flowchart LR\nA --> B"
	for _, src := range []string{grammar, flow} {
		out := mustRender(t, src, links, WithClasses(), WithLinkStyle(LinkStyle{Color: "#0842a0", NoUnderline: true}))
		if strings.Contains(out, linkColor) || !strings.Contains(out, `fill="#0842a0"`) {
			t.Errorf("the colour of the style is not used:\n%s", out)
		}
		if underline.MatchString(out) {
			t.Errorf("NoUnderline left an underline")
		}
		dark := mustRender(t, src, links, WithTheme(ThemeDark), WithLinkStyle(LinkStyle{DarkColor: "#aecbfa"}))
		if src == flow && !strings.Contains(dark, `fill="#aecbfa"`) {
			t.Errorf("the dark colour of the style is not used:\n%s", dark)
		}
		// An invalid colour and an empty style keep the default look.
		def := mustRender(t, src, links)
		for _, s := range []LinkStyle{{}, {Color: "blurple"}, {Color: "#12"}, {Color: "rgb(1,2)"}} {
			if got := mustRender(t, src, links, WithLinkStyle(s)); got != def {
				t.Errorf("style %+v changed the default look", s)
			}
		}
	}
	if mustRender(t, grammar) != mustRender(t, grammar, WithLinkStyle(LinkStyle{Color: "#0842a0", NoUnderline: true})) {
		t.Errorf("WithLinkStyle changed a drawing without links")
	}
}

func mustRender(t *testing.T, src string, opts ...Option) string {
	t.Helper()
	svg, err := Render(src, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return string(svg)
}
