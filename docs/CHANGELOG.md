# Changelog

## Unreleased

### Changed

- Requires Go 1.26 (ADR 0013). Releases up to v0.1.1 were built for Go 1.22 and stay available for older Go.
- A flowchart edge may be at most 64 ranks long (`A ===…=== B` with up to 66 line characters, FLOW-011); a longer
  edge is an error with the code `graph-limit` and the line number. Laying out an edge thousands of ranks long took
  tens of seconds.

### Fixed

Found by the fuzzing campaign of 2026-12-04 on commit `8a3bc4f` (see [test-log.md](test-log.md)):

- PNG: a glyph edge ending exactly on the image border could panic with `index out of range [-1]` (a rounding
  error of −3·10⁻¹⁷ in the rasterizer); `png.FuzzRender/1042c17ec632ec61`.
- Edge labels in large graphs: the search for a label position checked every position against every edge segment,
  which took over 8 s for a 170-byte graph with 146 labelled edges; now about 0.5 s, with the same output.
  `pdf.FuzzRender/2bf31f18dac84054`.
- Straightening long edges checked whole ranks for every moved point; now only the pairs next to moved points
  (same output). `mermaid.FuzzRender/3581d93732840db8`, together with the edge length limit above.

## v0.1.1 — 2026-11-25

Layout: sideways bypass, centred straight labels, room in bridges for edge tracks.

## v0.1.0 — 2026-11-23

First release.
