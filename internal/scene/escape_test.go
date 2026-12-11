package scene

import (
	"encoding/xml"
	"testing"
)

// Znaki niedozwolone w XML 1.0 i bajty spoza UTF-8 stają się U+FFFD, więc dokument SVG zostaje
// poprawny (wejście z fuzzingu: U+0008 z "\b" w JSON węzła przypadków użycia).
func TestEscapeIllegalXMLChars(t *testing.T) {
	for in, want := range map[string]string{
		"a\bb":           "a�b",
		"x\x00y\x1f":     "x�y�",
		"tab\tnl\ncr\r":  "tab\tnl\ncr\r",
		"￾￿":             "��",
		"bad\xffutf8":    "bad�utf8",
		"zgoda & <ok> ✓": "zgoda &amp; &lt;ok&gt; ✓",
	} {
		got := Escape(in)
		if got != want {
			t.Errorf("Escape(%q) = %q, want %q", in, got, want)
		}
		if err := xml.Unmarshal([]byte("<t>"+got+"</t>"), new(struct{})); err != nil {
			t.Errorf("Escape(%q) is not well-formed XML: %v", in, err)
		}
	}
}
