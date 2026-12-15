package flowchart

import "github.com/polestorm/gomermaidgo/internal/graph"

// click rozbiera instrukcję click (FLOW-031, graph.ParseClick); odsyłacze trafiają do pól po rozbiorze
// całego źródła.
func (p *parser) click(rest string, line int) error {
	c, ok, err := graph.ParseClick(rest, line, CodeStatement)
	if ok {
		p.clicks = append(p.clicks, c)
	}
	return err
}
