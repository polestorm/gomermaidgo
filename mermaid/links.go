package mermaid

import (
	"math"
	"strings"

	"github.com/polestorm/gomermaidgo/internal/csscolor"
	"github.com/polestorm/gomermaidgo/internal/graph"
	"github.com/polestorm/gomermaidgo/internal/scene"
)

// Kolory podpisu pola z odsyłaczem: na jasnym polu i, w motywie ciemnym, na ciemnym.
const (
	linkColor      = "#0b57d0"
	linkColorLight = "#8ab4f8"
)

// markLinks nadaje podpisom pól z odsyłaczami wygląd odsyłacza: niebieski kolor i podkreślenie
// (ADR 0015). Kolor nadany przez autora zostaje, tak samo kolor podpisu na polu, na którym niebieski
// miałby za mały kontrast; podkreślenie jest zawsze. Podkreślenie to zwykła linia, a nie
// text-decoration: rysuje je każdy program i biegnie bez przerw pod napisem złożonym z odcinków.
// Wywoływane tylko dla SVG, bo PDF i PNG nie mają odsyłaczy.
// WithLinkStyle zmienia kolory i zostawia podkreślenie albo je pomija; bez opcji wygląd jest jak wyżej.
func markLinks(sc *scene.Scene, style LinkStyle) {
	if len(sc.Links) == 0 {
		return
	}
	dark, light := linkColor, linkColorLight
	if csscolor.Valid(style.Color) {
		dark = strings.TrimSpace(style.Color)
	}
	if csscolor.Valid(style.DarkColor) {
		light = strings.TrimSpace(style.DarkColor)
	}
	page := sc.Background
	if page == "" {
		page = "#ffffff"
	}
	// Jeden wiersz podpisu to napisy jednego odsyłacza na wspólnej linii bazowej.
	type row struct {
		link int
		y    float64
	}
	lines := map[row]int{} // numer linii w under
	var under []scene.Item
	order := paintOrder(sc)
	for at, i := range order {
		it := &sc.Items[i]
		if it.Kind != scene.Text || it.Link == 0 {
			continue
		}
		if !sc.Links[it.Link-1].KeepColor {
			color := dark
			if luminance(it.Fill) > 0.4 {
				color = light // jasny podpis: motyw ciemny
			}
			if contrast(color, fillUnder(sc, order[:at], *it, page)) >= 4.5 {
				it.Fill = color
			}
		}
		if style.NoUnderline {
			continue
		}
		b := it.Bounds()
		key := row{it.Link, it.Y}
		if k, ok := lines[key]; ok {
			under[k].X, under[k].X2 = math.Min(under[k].X, b.X0), math.Max(under[k].X2, b.X1)
			continue
		}
		size := it.FontSize
		if size == 0 {
			size = sc.FontSize
		}
		y := it.Y + size*3/16
		lines[key] = len(under)
		under = append(under, scene.Item{Kind: scene.Line, Layer: it.Layer, Role: "link-underline",
			X: b.X0, Y: y, X2: b.X1, Y2: y, Stroke: it.Fill, StrokeWidth: size / 16})
	}
	sc.Items = append(sc.Items, under...)
}

// safeLinks wraps the function of WithLinks for the diagrams drawn straight to a scene: an address is kept
// only if it passes the same check as a click line (graph.SafeHref). nil stays nil.
func safeLinks(f func(string) string) func(string) string {
	if f == nil {
		return nil
	}
	return func(name string) string {
		if href := f(name); href != "" && graph.SafeHref(href) {
			return href
		}
		return ""
	}
}

// safeAnchors wraps the function of WithAnchors: an id is kept if it is a valid, plain id (see WithAnchors)
// not given before in the same drawing. Each call of build gets a fresh wrapper, so the set of ids is per
// drawing. nil stays nil.
func safeAnchors(f func(string) string) func(string) string {
	if f == nil {
		return nil
	}
	seen := map[string]bool{}
	return func(name string) string {
		id := f(name)
		if !plainID(id) || seen[id] {
			return ""
		}
		seen[id] = true
		return id
	}
}

// plainID says whether id starts with an ASCII letter or "_" and has only ASCII letters, digits, "-", "_"
// and ".": valid as an XML name and as an HTML id, and written in an address without escaping.
func plainID(id string) bool {
	if id == "" {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
		if !letter && (i == 0 || !(c >= '0' && c <= '9' || c == '-' || c == '.')) {
			return false
		}
	}
	return true
}
