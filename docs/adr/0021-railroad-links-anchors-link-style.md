# 0021 Links and anchors in railroad diagrams, and the look of links

Status: accepted · 2027-01-01 (request of the goslogicgo session, approved by the owner)

## Context

goslogicgo keeps its grammar in EBNF and draws it as a railroad diagram. In the help of Studio a click on a
non-terminal, such as `Text`, should lead to the rule that defines it. `WithLinks` (ADR 0017) covers only the
diagrams drawn with the layered layout, and an SVG had no element an address could point at. The look of a linked
label is fixed (ADR 0015: #0b57d0, underlined); the owner wants a darker blue without the underline in Studio. The
drawings of goslogicgo's own pages (images on GitHub, which have no links) must not change.

## Decision

1. `WithLinks` also applies to railroad diagrams of all four headers. Its function gets the text of each
   non-terminal, which is the name of the rule it refers to; terminals and special sequences are not links. The
   address passes the same check as a `click` link (`graph.SafeHref`), and the link is drawn like the others: an
   `<a>` around a transparent rectangle over the box, the label in the link colour.
2. `WithAnchors(func(name string) string)` gives the name of each rule of a railroad diagram an `id` on its
   `<text>`. The caller chooses the id, so it can add a prefix for several drawings on one page. An id is kept only
   if it starts with an ASCII letter or `_` and has only ASCII letters, digits, `-`, `_` and `.`: that is valid in
   XML and in HTML and needs no escaping in an address. A repeated id is dropped after its first use, because ids
   must be unique. Other diagrams get no ids for now; the option can grow to nodes later.
3. `WithLinkStyle(LinkStyle{Color, DarkColor, NoUnderline})` replaces the two link colours of ADR 0015 and can
   leave out the underline, for every diagram with links. A colour is checked with `csscolor.Valid`; an empty or
   invalid one keeps the default. An author's text colour and the contrast rule stay.
4. The options are separate from the layout options of the types drawn straight to a scene (`linkOptions` next to
   `layoutOptions`), so the other types do not see them.

## Consequences

- Without the options, and when the functions return nothing, the SVG is byte for byte the same as in v0.3.4 (the
  goldens do not change; the tests compare drawings with and without empty functions).
- PDF and PNG are unchanged: they have neither links nor ids.
