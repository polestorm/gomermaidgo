package mermaid

import (
	"math"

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
func markLinks(sc *scene.Scene) {
	if len(sc.Links) == 0 {
		return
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
			color := linkColor
			if luminance(it.Fill) > 0.4 {
				color = linkColorLight // jasny podpis: motyw ciemny
			}
			if contrast(color, fillUnder(sc, order[:at], *it, page)) >= 4.5 {
				it.Fill = color
			}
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
