package graph

import (
	"strings"

	"github.com/polestorm/gomermaidgo/internal/syntax"
)

// Click to odsyłacz zapisany w źródle; trafia do pola po rozbiorze całego źródła (ApplyClicks), bo
// pole może pojawić się dopiero po instrukcji click.
type Click struct {
	ID   string
	Link Link
}

// linkTargets to okna docelowe odsyłacza, które przyjmuje składnia Mermaid.
var linkTargets = map[string]bool{"_self": true, "_blank": true, "_parent": true, "_top": true}

// ParseClick rozbiera argumenty instrukcji click (tekst po słowie click): `A "adres"` albo
// `A href "adres"`, z podpowiedzią w cudzysłowie i oknem docelowym (FLOW-031). Zwraca ok == false dla
// wywołania funkcji (`A f`, `A call f()`), którego rysunek nie uruchamia, i dla adresu o niedozwolonym
// schemacie (SafeHref), jak w trybie bezpieczeństwa Mermaid. code to kod błędu składni wywołującego.
func ParseClick(rest string, line int, code string) (c Click, ok bool, err error) {
	id, args := rest, ""
	if i := strings.IndexAny(rest, " \t"); i >= 0 {
		id, args = rest[:i], strings.TrimSpace(rest[i+1:])
	}
	if id == "" {
		return c, false, syntax.Errorf(line, code, "click needs a node id")
	}
	if word, after := cutWord(args); word == "href" {
		args = strings.TrimSpace(after)
		if !strings.HasPrefix(args, `"`) {
			return c, false, syntax.Errorf(line, code, "click href needs an address in double quotes")
		}
	} else if !strings.HasPrefix(args, `"`) {
		return c, false, nil // wywołanie funkcji
	}
	var quoted []string
	target := ""
	for args != "" {
		if args[0] == '"' {
			end := strings.IndexByte(args[1:], '"')
			if end < 0 {
				return c, false, syntax.Errorf(line, code, "click: unterminated string")
			}
			if target != "" || len(quoted) == 2 {
				return c, false, syntax.Errorf(line, code, "click: unexpected text after the link")
			}
			quoted = append(quoted, args[1:end+1])
			args = strings.TrimSpace(args[end+2:])
			continue
		}
		word, after := cutWord(args)
		if target != "" || !linkTargets[word] {
			return c, false, syntax.Errorf(line, code, "click: unknown link target %q (expected _self, _blank, _parent or _top)", word)
		}
		target, args = word, strings.TrimSpace(after)
	}
	href := strings.TrimSpace(quoted[0])
	if !SafeHref(href) {
		return c, false, nil
	}
	l := Link{Href: href, Target: target}
	if len(quoted) == 2 {
		l.Title = quoted[1]
	}
	return Click{id, l}, true, nil
}

// ApplyClicks nadaje odsyłacze polom; odsyłacz do identyfikatora, który nie jest polem (podgraf albo
// brak), jest pomijany, a kolejny odsyłacz tego samego pola zastępuje wcześniejszy.
func (g *Graph) ApplyClicks(clicks []Click) {
	for _, c := range clicks {
		if n := g.Node(c.ID); n != nil {
			n.Link = c.Link
		}
	}
}

// ApplyLinks nadaje odsyłacze z funkcji wywołującego (mermaid.WithLinks): adres dla identyfikatora
// pola, pusty: bez zmiany. Adres z funkcji zastępuje odsyłacz ze źródła razem z podpowiedzią i oknem;
// adres o niedozwolonym schemacie jest pomijany tak samo jak w źródle.
func (g *Graph) ApplyLinks(f func(id string) string) {
	for _, n := range g.Nodes {
		if href := f(n.ID); href != "" && SafeHref(href) {
			n.Link = Link{Href: href}
		}
	}
}

// cutWord dzieli tekst na pierwsze słowo i resztę po spacji albo tabulatorze.
func cutWord(s string) (word, rest string) {
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i], strings.TrimSpace(s[i+1:])
	}
	return s, ""
}
