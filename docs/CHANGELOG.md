# Changelog

## v0.3.5 — 2027-01-02

Fuzzed for 72 core hours without a failure (`mermaid`, `pdf` and `png` 24 core hours each), see
[test-log.md](test-log.md).

### Added

- Links in railroad diagrams: `WithLinks` gets the name of each non-terminal and makes it a link; terminals and
  special sequences stay plain (COM-012).
- `mermaid.WithAnchors`: an `id` on the name of each rule of a railroad diagram, for `#id` addresses (COM-013).
- `mermaid.WithLinkStyle`: the colour of linked labels, on a light and on a dark field, and whether they are
  underlined (COM-014, ADR 0021).

Without these options every drawing is the same as in v0.3.4.

## v0.3.4 — 2027-01-01

Fuzzed for 72 core hours without a failure (`mermaid`, `pdf` and `png` 24 core hours each), see
[test-log.md](test-log.md).

### Added

- The `-font-bold` and `-font-italic` flags give the files of the bold and italic styles of the `-font` typeface, like
  `mermaid.WithStyledFonts`; without them bold text is measured as the regular style plus 6% (COM-011).

### Fixed

- A label line set in one style throughout (all bold or all italic) is anchored in the middle of its field, like a
  plain line. It was placed from its left edge, so a viewer that drew the style narrower than measured moved it to
  the left of its link underline (COM-011). With the built-in fonts the drawing looks the same.
- With `WithStyledFonts(bold, nil)`, italic text was measured with the bold file; it is now measured with the regular
  style, as documented.

## v0.3.3 — 2026-12-16

Fuzzed for 72 core hours without a failure (`mermaid`, `pdf` and `png` 24 core hours each), see
[test-log.md](test-log.md).

### Added

- A compact layout for graphs: `mermaid.WithCompact(true)`, the line `%% layout: compact` or the `-compact on` flag
  put ranks closer together and the tracks of bent edges closer to each other, so an LR drawing gets narrower and a
  TB drawing lower; boxes and text keep their size (LAY-036, ADR 0019). An LR map of 15 nodes with 37 labelled edges
  gets 21% narrower. Off by default; drawings without it are unchanged.

### Fixed

- A long edge no longer steps aside and back when it could run straight: a step is removed when the straight line
  touches no node, label or other line and crosses no more lines than before (LAY-035). Most drawings are unchanged;
  dense ones lose some needless steps. In a very dense graph (hundreds of edges over many ranks) the search stops
  after 10,000 tries, so it adds at most about half a second (ADR 0020).

## v0.3.2 — 2026-12-16

Fuzzed for 72 core hours without a failure (`mermaid`, `pdf` and `png` 24 core hours each), see
[test-log.md](test-log.md).

### Changed (limits)

- A graph whose edges span more than 4000 ranks in total is an error (`graph-limit`, "graph too large"), like the
  limits of 500 nodes and 1000 edges (ADR 0018). Diagrams written by people stay far below it; the inputs it stops
  are one-line `&` lists with about 1000 edges of 16 ranks each, which took 5–8 s to draw.

### Added

- Links in entity relationship diagrams: `click ENTITY "address"` and `click ENTITY href "address" "tooltip"` make
  the entity a link in SVG; its name looks like a link (ER-006). Mermaid has no `click` in this diagram type.
- Links in class diagrams: `click Class href "address"` and `link Class "address"` were accepted and ignored; they
  now make the class a link in SVG (CLS-011).
- `mermaid.WithLinks(func(id string) string)` gives links to nodes of every diagram drawn with the layered layout
  without `click` lines in the source (COM-010, ADR 0017).

### Fixed

- Several self-loops of one node (`A -->|x| A`, `A ||--o{ A : y`…) were drawn on top of each other, with their labels
  in one spot. They now nest: each loop starts past the label of the previous one, its legs pass above and below the
  earlier labels, and arrowheads and cardinalities of neighbouring legs stand apart. The node grows taller when its
  side is too short (LAY-034). A node with a single loop looks as before.

### Changed

- Dense flowcharts lay out more than twice as fast (ADR 0016). On the input on which the `pdf` fuzzer stopped in the
  v0.3.1 campaign (`afec771c9df3264e`), `mermaid.Render` takes 2.8 s instead of 6.0 s on an Apple M4. SVG and PDF
  output is the same byte for byte.
- PNG images are compressed with the fastest zlib level: a 5493 × 10834 px drawing is encoded in 1.3 s instead of
  2.2 s, and files are about 6% larger. The pixels are the same.

## v0.3.1 — 2026-12-14

Known limit, unchanged from v0.3.0: a very dense flowchart can take several seconds to draw. The `pdf` and `png` fuzzers
each stopped on such an input before their planned time (a 240-byte source took about 7.5 s and a 164-byte one about
3 s in the tests), see [test-log.md](test-log.md).

### Changed

- Labels of linked flowchart nodes look like links in SVG (FLOW-032, ADR 0015): blue and underlined, light blue in the
  dark theme. A text colour set by the author is kept, and so is the label colour on a fill on which blue would have a
  contrast below 4.5; the underline alone marks the link there. Node sizes and the layout do not change. Drawings
  without links, and PDF and PNG output, are unchanged.

## v0.3.0 — 2026-12-14

### Added

- Clickable flowchart nodes (FLOW-031, ADR 0014): `click A "address"` and `click A href "address"`, with an optional
  tooltip and target, wrap a transparent rectangle over the node in an SVG `<a>` element (`xlink:href`, tooltip as
  `<title>`). Relative addresses and `http`, `https` and `mailto` are kept; `javascript:`, `data:` and other schemes are
  dropped, and callbacks are still ignored. A drawing without `click` is unchanged; PDF and PNG output has no links.

### Changed

- Graph layouts are faster on very dense graphs. The input on which the `png` fuzzer stopped in the v0.2.0 campaign
  (`47077336d82f90e1`, a 250-byte flowchart with `&` chains) takes 0.76 s with the command-line tool instead of 7.2 s,
  and 0.38 s instead of 3.6 s in the `png` test. Label placement checks each horizontal edge part against the nodes,
  labels and tracks that can reach it, chosen once per part instead of once per tried height; the lists of labels and
  of a route's segments are no longer rebuilt for every label; and a map of trial moves is reused. The drawings are
  the same byte for byte: the golden files, the gallery and 418 fuzzing and random inputs give identical SVG.
- Page fitting (LAY-018) skips the trials with narrower fields when the drawing would fit on the page only below
  scale 0.05 (at least 20 times too large): even the narrowest fields cannot make it readable, and each trial is a
  full layout. No golden file or gallery image changes.

## v0.2.0 — 2026-12-13

Known limit: a very dense flowchart (a 260-byte source whose `&` chains give hundreds of labelled edges, within the
limit of 1000) can take several seconds to lay out; v0.1.1 did not finish such a graph in 110 s. The `png` fuzzer
stopped on one before its planned time, see [test-log.md](test-log.md).

### Added

- Nine diagram types: `treeView-beta`, `venn-beta`, `cynefin-beta`, `usecase-beta`, `zenuml`, `wardley-beta`,
  `eventmodeling`, `agentflow` and the `railroad` diagrams (ADR 0011). With them all 33 types of Mermaid 12.2 are drawn.
- Participant types in sequence diagrams (boundary, control, entity, database, collections, queue).

### Changed

- Requires Go 1.26 (ADR 0013). Releases up to v0.1.1 were built for Go 1.22 and stay available for older Go.
- A flowchart edge may be at most 64 ranks long (`A ===…=== B` with up to 66 line characters, FLOW-011); a longer
  edge is an error with the code `graph-limit` and the line number. Laying out an edge thousands of ranks long took
  tens of seconds.
- Railroad diagrams: a choice branch narrower than the widest one is centred, with the track running to it from both
  sides (RAIL-005); before, it stood at the left edge.
- Graph layouts: an edge label standing in its own rank is centred on the line as drawn; before, it could sit up to
  a few pixels beside it, because the line was straightened after the label was placed (LAY-028; usecase include and
  extend, flowchart edge labels).
- Graph layouts: an edge entering a frame towards a node with several spread attachment points runs straight to its
  attachment point, so it turns once instead of twice (LAY-028; actors into a use case boundary).

### Fixed

- Graph layouts (TB, BT): an edge turning right below an ER cardinality marker or an open arrowhead had its corner
  inside or against the marker's strokes, and a line crossing another edge just below such a marker had its bridge
  there too. The track now leaves room for the whole marker, the corner and a short straight piece, and the gap
  between ranks grows to fit it (LAY-024). Plain arrowheads keep their spacing.
- Graph layouts (TB, BT): an edge label could be drawn over a neighbouring node. A label first placed on a horizontal
  segment of its edge could lose that place when edges were straightened again for labels that did not fit, and then
  stood on the vertical line without room reserved in its rank. Labels without a place now get room in their rank
  and the round repeats (at most four rounds; LAY-031).
- Graph layouts: the same source could give a different drawing from run to run (about one run in five for some
  graphs). Aligning the middle branch of a fan pushed neighbours aside in the order of a Go map; the targets are now
  handled in a fixed order. Found while comparing outputs before and after the fixes below on 8,260 fuzzing inputs.

Found by the fuzzing campaign of 2026-12-12 on commit `3c90d30` (see [test-log.md](test-log.md)):

- ZenUML: statements after `return` in the block of a call could panic with `index out of range [-1]`, or end the
  activation of another participant. The activation now ends with the reply only when the reply is the last message of
  the block, and otherwise at the end of the block (ZEN-004). `mermaid.FuzzRender/f33f25fc4a6d56b4`.

Found by the fuzzing campaign of 2026-12-12 on commit `3fa032c` (see [test-log.md](test-log.md)):

- Edge labels in large graphs: moving labelled segments apart scanned the segment maps of every edge for every
  labelled edge; it now uses one flat list, with the same result. A flowchart with 961 labelled edges went from
  3.0 s to 1.9 s. The 260-byte input that timed out (about 500 labelled edges) gains only about 5 % and still takes
  4.7 s for SVG and PDF together; its time is spread over the whole layout. `pdf.FuzzRender/a0104dbed017c616`.
- `pdf.FuzzRender` no longer lays the graph out a second time through `mermaid.Render` just to compare errors: SVG
  and PDF come from the same scene, so it compares with `mermaid.Check` as `mermaid.FuzzRender` does. The input
  above now takes 2.5 s instead of 4.7 s.

Found by the fuzzing campaigns of 2026-12-11 on commits `ef6f02d` and `612bd90` (see [test-log.md](test-log.md)):

- Edge labels in large graphs: the label search tried every position along a horizontal segment against every
  nearby line, which took seconds for graphs with hundreds of labels or a very wide node. It now jumps over blocked
  intervals, with the same result; a 2.9 KB flowchart went from 6.0 s to 0.6 s and a 260-byte graph with 490 labels
  from 7.9 s to 4.4 s (SVG and PDF together). Line crossings are found among nearby lines only.
  `pdf.FuzzRender/d89a7c07ef670360`, `pdf.FuzzRender/79497ff53067db6a`, `mermaid.FuzzRender/eb918bfc1a1d71e3`.

Found by the fuzzing campaign of 2026-12-04 on commit `8a3bc4f` (see [test-log.md](test-log.md)):

- PNG: a glyph edge ending exactly on the image border could panic with `index out of range [-1]` (a rounding
  error of −3·10⁻¹⁷ in the rasterizer); `png.FuzzRender/1042c17ec632ec61`.
- Edge labels in large graphs: the search for a label position checked every position against every edge segment,
  which took over 8 s for a 170-byte graph with 146 labelled edges; now about 0.5 s, with the same output.
  `pdf.FuzzRender/2bf31f18dac84054`.
- Straightening long edges checked whole ranks for every moved point; now only the pairs next to moved points
  (same output). `mermaid.FuzzRender/3581d93732840db8`, together with the edge length limit above.

Found by the fuzzing campaign of 2026-12-04 on commit `79edd61`:

- Block diagrams: a block group 0 columns wide (`block:g:0`) panicked with `index out of range [-1]` during layout;
  group widths are now checked like block widths (1 to 24 columns, error `statement` with the line number).
  `pdf.FuzzRender/073807303ac6aa34`.
- XY charts: values so large that the tick step was below the float64 spacing (e.g. one value 5555555555555555.5)
  made the tick loop run forever while its memory grew. Ticks are now counted with an integer counter (at most 100),
  and a flat value range is widened in proportion to its magnitude. `mermaid.FuzzRender/8a5e137fd02163f4`.
- PNG: each shape was filled over the bounding box of all its polygons; now only over the cells each row touches.
  A 170-byte flowchart with 1232 items on a 40 Mpx image took 8.8 s, now 1.5 s; output unchanged.
  `png.FuzzRender/a00566bf00d9657d`.

Found by the fuzzing campaign of 2026-12-05 on commit `286d0a3`:

- SVG: characters that XML 1.0 does not allow (C0 controls other than tab and line ends, U+FFFE, U+FFFF) and bytes
  that are not UTF-8 are written as U+FFFD, so the document stays well-formed; a `\b` in the JSON of a use case
  node gave U+0008. `mermaid.FuzzRender/94000e40a1c9218d`.
- Graphs with hundreds of edge labels: label placement now filters other labels, boxes and lines once per segment
  and then per height, and PDF and PNG clip a line only with the label boxes it touches, not all of them. A 300-byte
  graph with 704 labelled edges took 5.8 s for SVG and PDF together, now 2.7 s; its PDF fell from 11.6 MB to 4.1 MB
  (page content before compression from 45 MB to 19 MB). SVG and PNG output unchanged; PDF drawing unchanged (fewer clip subpaths).
  `pdf.FuzzRender/1bec578d18db0a08`.

## v0.1.1 — 2026-11-25

Layout: sideways bypass, centred straight labels, room in bridges for edge tracks.

## v0.1.0 — 2026-11-23

First release.
