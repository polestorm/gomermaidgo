package mermaid

import (
	"github.com/polestorm/gomermaidgo/internal/architecture"
	"github.com/polestorm/gomermaidgo/internal/block"
	"github.com/polestorm/gomermaidgo/internal/cynefin"
	"github.com/polestorm/gomermaidgo/internal/eventmodeling"
	"github.com/polestorm/gomermaidgo/internal/gitgraph"
	"github.com/polestorm/gomermaidgo/internal/ishikawa"
	"github.com/polestorm/gomermaidgo/internal/kanban"
	"github.com/polestorm/gomermaidgo/internal/packet"
	"github.com/polestorm/gomermaidgo/internal/radar"
	"github.com/polestorm/gomermaidgo/internal/railroad"
	"github.com/polestorm/gomermaidgo/internal/sankey"
	"github.com/polestorm/gomermaidgo/internal/scene"
	"github.com/polestorm/gomermaidgo/internal/sequence"
	"github.com/polestorm/gomermaidgo/internal/treemap"
	"github.com/polestorm/gomermaidgo/internal/treeview"
	"github.com/polestorm/gomermaidgo/internal/venn"
	"github.com/polestorm/gomermaidgo/internal/wardley"
	"github.com/polestorm/gomermaidgo/internal/zenuml"
)

// Diagram types added after the first ones.
const (
	TypeKanban       = "kanban"
	TypePacket       = "packet"
	TypeRadar        = "radar"
	TypeTreemap      = "treemap"
	TypeSankey       = "sankey"
	TypeGit          = "gitGraph"
	TypeBlock        = "block"
	TypeArchitecture = "architecture"
	TypeIshikawa     = "ishikawa"
	TypeTreeView     = "treeView"
	TypeVenn         = "venn"
	TypeCynefin      = "cynefin"
	TypeZenUML       = "zenuml"
	TypeWardley      = "wardley"
	TypeEventModel   = "eventmodeling"
	TypeRailroad     = "railroad"
)

// layoutOptions to ustawienia przekazywane układowi typu diagramu.
type layoutOptions struct {
	Measure    func(text string, size float64) float64
	FontSize   float64
	FontFamily string
	Background string
	Colors     bool
	Shadows    bool
}

// linkOptions are the links and ids from WithLinks and WithAnchors, already checked (safeLinks,
// safeAnchors), for the types drawn straight to a scene; only railroad diagrams read them.
type linkOptions struct {
	Links, Anchors func(name string) string
}

// diagramType opisuje typ diagramu rysowany wprost do sceny: nazwę, słowa nagłówka, po których
// jest rozpoznawany, i drogę od źródła do sceny.
type diagramType struct {
	name    string
	headers []string
	scene   func(source string, o layoutOptions, k linkOptions) (*scene.Scene, error)
}

var moreTypes = []diagramType{
	{TypeKanban, []string{"kanban"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		b, err := kanban.Parse(source)
		if err != nil {
			return nil, err
		}
		return kanban.Layout(b, kanban.Options(o)), nil
	}},
	{TypePacket, []string{"packet-beta", "packet"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		d, err := packet.Parse(source)
		if err != nil {
			return nil, err
		}
		return packet.Layout(d, packet.Options(o)), nil
	}},
	{TypeRadar, []string{"radar-beta", "radar"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		c, err := radar.Parse(source)
		if err != nil {
			return nil, err
		}
		return radar.Layout(c, radar.Options(o)), nil
	}},
	{TypeArchitecture, []string{"architecture-beta", "architecture"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		d, err := architecture.Parse(source)
		if err != nil {
			return nil, err
		}
		return architecture.Layout(d, architecture.Options(o)), nil
	}},
	{TypeBlock, []string{"block-beta", "block"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		d, err := block.Parse(source)
		if err != nil {
			return nil, err
		}
		return block.Layout(d, block.Options(o)), nil
	}},
	{TypeGit, []string{"gitGraph", "gitGraph:"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		g, err := gitgraph.Parse(source)
		if err != nil {
			return nil, err
		}
		return gitgraph.Layout(g, gitgraph.Options(o)), nil
	}},
	{TypeSankey, []string{"sankey-beta", "sankey"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		c, err := sankey.Parse(source)
		if err != nil {
			return nil, err
		}
		return sankey.Layout(c, sankey.Options(o)), nil
	}},
	{TypeIshikawa, []string{"ishikawa-beta", "ishikawa"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		d, err := ishikawa.Parse(source)
		if err != nil {
			return nil, err
		}
		return ishikawa.Layout(d, ishikawa.Options(o)), nil
	}},
	{TypeTreemap, []string{"treemap-beta", "treemap"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		d, err := treemap.Parse(source)
		if err != nil {
			return nil, err
		}
		return treemap.Layout(d, treemap.Options(o)), nil
	}},
	{TypeTreeView, []string{"treeView-beta", "treeView"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		t, err := treeview.Parse(source)
		if err != nil {
			return nil, err
		}
		return treeview.Layout(t, treeview.Options(o)), nil
	}},
	{TypeVenn, []string{"venn-beta", "venn"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		d, err := venn.Parse(source)
		if err != nil {
			return nil, err
		}
		return venn.Layout(d, venn.Options(o)), nil
	}},
	{TypeCynefin, []string{"cynefin-beta", "cynefin"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		d, err := cynefin.Parse(source)
		if err != nil {
			return nil, err
		}
		return cynefin.Layout(d, cynefin.Options(o)), nil
	}},
	{TypeZenUML, []string{"zenuml"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		d, err := zenuml.Parse(source)
		if err != nil {
			return nil, err
		}
		return sequence.Layout(d, sequence.Options{Measure: o.Measure, FontSize: o.FontSize, FontFamily: o.FontFamily, Background: o.Background,
			Colors: o.Colors, Shadows: o.Shadows}), nil
	}},
	{TypeWardley, []string{"wardley-beta", "wardley"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		m, err := wardley.Parse(source)
		if err != nil {
			return nil, err
		}
		return wardley.Layout(m, wardley.Options(o)), nil
	}},
	{TypeEventModel, []string{"eventmodeling"}, func(source string, o layoutOptions, _ linkOptions) (*scene.Scene, error) {
		m, err := eventmodeling.Parse(source)
		if err != nil {
			return nil, err
		}
		return eventmodeling.Layout(m, eventmodeling.Options(o)), nil
	}},
	{TypeRailroad, []string{"railroad-beta", "railroad-ebnf-beta", "railroad-abnf-beta", "railroad-peg-beta", "railroad", "railroad-ebnf", "railroad-abnf", "railroad-peg"},
		func(source string, o layoutOptions, k linkOptions) (*scene.Scene, error) {
			d, err := railroad.Parse(source)
			if err != nil {
				return nil, err
			}
			return railroad.Layout(d, railroad.Options{Measure: o.Measure, FontSize: o.FontSize, FontFamily: o.FontFamily, Background: o.Background,
				Colors: o.Colors, Shadows: o.Shadows, Links: k.Links, Anchors: k.Anchors}), nil
		}},
}
