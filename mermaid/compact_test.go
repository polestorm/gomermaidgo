package mermaid

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var svgWidth = regexp.MustCompile(`<svg[^>]* width="([0-9.]+)"`)

// REQ: LAY-036
// Układ zwarty zwęża schemat LR; włącza go linia w źródle albo opcja, która ma pierwszeństwo przed
// źródłem. Bez żadnej z nich wynik jest taki jak dotąd.
func TestCompact(t *testing.T) {
	src := readFile(t, "../testdata/corpus/flowchart/038-compact.mmd")
	plainSrc := strings.Replace(src, "%% layout: compact\n", "", 1)
	width := func(source string, opts ...Option) float64 {
		t.Helper()
		svg, err := Render(source, opts...)
		if err != nil {
			t.Fatal(err)
		}
		m := svgWidth.FindSubmatch(svg)
		if m == nil {
			t.Fatal("no width on <svg>")
		}
		w, _ := strconv.ParseFloat(string(m[1]), 64)
		return w
	}
	plain, fromSource := width(plainSrc), width(src)
	if fromSource > plain*0.9 {
		t.Errorf("compact from the source: width %.1f, want at most 90%% of %.1f", fromSource, plain)
	}
	if w := width(plainSrc, WithCompact(true)); w != fromSource {
		t.Errorf("WithCompact(true): width %.1f, want %.1f as from the source", w, fromSource)
	}
	if w := width(src, WithCompact(false)); w != plain {
		t.Errorf("WithCompact(false) over the source: width %.1f, want %.1f", w, plain)
	}
	a, _ := Render(plainSrc)
	b, _ := Render(plainSrc, WithCompact(false))
	if string(a) != string(b) {
		t.Error("WithCompact(false) changed the default drawing")
	}
}
