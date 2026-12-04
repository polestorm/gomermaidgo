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

## v0.1.1 — 2026-11-25

Layout: sideways bypass, centred straight labels, room in bridges for edge tracks.

## v0.1.0 — 2026-11-23

First release.
