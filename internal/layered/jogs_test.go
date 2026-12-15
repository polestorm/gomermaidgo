package layered_test

import (
	"testing"

	"github.com/polestorm/gomermaidgo/internal/flowchart"
	"github.com/polestorm/gomermaidgo/internal/layered"
	"github.com/polestorm/gomermaidgo/internal/scene"
)

// Krawędź powrotna obok krawędzi z etykietą biegnie prosto: zbędny uskok w odstępie znika.
//
// REQ: LAY-035
func TestNoNeedlessJogs(t *testing.T) {
	g, err := flowchart.Parse("flowchart LR\nStart -- Tak --> Krok[Krok pierwszy] --> Start")
	if err != nil {
		t.Fatal(err)
	}
	sc := layered.Layout(g, layered.Options{Measure: func(s string, size float64) float64 { return float64(len([]rune(s))) * size * 0.55 }, FontSize: 16})
	edges := 0
	for _, it := range sc.Items {
		if it.Kind != scene.Path || it.Role != "edge" {
			continue
		}
		edges++
		for _, s := range it.Segments {
			if s.Cmd == 'C' {
				t.Errorf("edge has a bend: %+v", it.Segments)
				break
			}
		}
	}
	if edges != 2 {
		t.Fatalf("%d edges, want 2", edges)
	}
}
