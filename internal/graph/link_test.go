package graph

import "testing"

// REQ: FLOW-031
func TestSafeHref(t *testing.T) {
	for s, want := range map[string]bool{
		"sub/plik.md#sekcja":     true,
		"../a b.md":              true,
		"#sekcja":                true,
		"?q=1":                   true,
		"/abs/path":              true,
		"a.md?x=1:2":             true,
		"http://example.org":     true,
		"HTTPS://example.org":    true,
		"mailto:a@example.org":   true,
		"":                       false,
		" http://example.org":    false,
		"javascript:alert(1)":    false,
		"JaVaScRiPt:alert(1)":    false,
		"java\tscript:alert(1)":  false,
		"java\nscript:alert(1)":  false,
		"data:text/html,x":       false,
		"vbscript:x":             false,
		"file:///etc/passwd":     false,
		":x":                     false,
		"C:\\plik.md":            false,
		"a\u0085b.md":            false,
		"http://example.org\x7f": false,
	} {
		if got := SafeHref(s); got != want {
			t.Errorf("SafeHref(%q) = %v, want %v", s, got, want)
		}
	}
}
