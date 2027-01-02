# Test log

Releases, fuzzing campaigns and test corpus runs, oldest first. Entries are appended, never edited. Fuzzing time is
given both as wall-clock time and as core hours (processes × wall-clock time); the fuzz targets are described in
[fuzzing.md](fuzzing.md).

## Releases

| Version | Date | Commit | Fuzzing before release |
|---|---|---|---|
| v0.1.0 | 2026-11-23 | `6f0820b` | none recorded |
| v0.1.1 | 2026-11-25 | `d719352` | none recorded |
| v0.2.0 | 2026-12-13 | library code of `e63f04f` | 48.9 core hours on `e63f04f`: `mermaid` and `pdf` 24 core hours each (6 h × 4) without a failure, `png` stopped after 0.9 core hours on a slow input (known limit, owner's decision to release) |
| v0.3.0 | 2026-12-14 | library code of `5ef368e` | 72 core hours on `5ef368e`: `mermaid`, `pdf` and `png` 24 core hours each (6 h × 4) without a failure; also 72 core hours without a failure on `80f5839` (the layout speed-up alone) |
| v0.3.1 | 2026-12-14 | library code of `3558825` | 48.3 core hours on `3558825`: `mermaid` 24 core hours without a failure; `pdf` and `png` stopped after 11.6 and 12.7 core hours, each on a slow input (known limit, owner's decision to release) |
| v0.3.2 | 2026-12-16 | library code of `43d28c7` | 72 core hours on `43d28c7`: `mermaid`, `pdf` and `png` 24 core hours each (7 h 12 min × 6 processes on pgx2, counted × 10/18) without a failure |
| v0.3.3 | 2026-12-16 | library code of `32875b1` | 72 core hours on `32875b1`: `mermaid`, `pdf` and `png` 24 core hours each (7 h 12 min × 6 processes on pgx1, counted × 10/18) without a failure |
| v0.3.4 | 2027-01-01 | library code of `9738ff0` | 72 core hours on `9738ff0`: `mermaid`, `pdf` and `png` 24 core hours each (9 h × 5 processes on P16, counted × 8/15) without a failure |
| v0.3.5 | 2027-01-02 | library code of `f3edaef` | 72 core hours on `f3edaef`: `mermaid`, `pdf` and `png` 24 core hours each (9 h × 5 processes on P16, counted × 8/15) without a failure |

## Fuzzing

### 2026-11-26, `599ab96`, StormSyn (queued, not run)

Queued on the Synology NAS (DS224+, Celeron J4125) through `~/fuzz/queue.sh`: `mermaid` 8 h, `pdf` 4 h, `png` 4 h, one
after another. The campaign never started: as of 2026-12-04 the job directory holds only `run.sh` and the test binaries,
with no `run.log`.

### 2026-12-04, `8a3bc4f`, M5 Pro

Mac mini M5 Pro (15 cores, darwin/arm64), go1.26.6, binaries built on the station with `go test -c -fuzz=Fuzz`
(coverage instrumentation confirmed: `gathering baseline coverage`). Three fuzzers at once, 4 processes each, planned
6 h wall-clock each (24 core hours per fuzzer). Seeds: `testdata/corpus` (123 files).

| Fuzzer | From–to (CET) | Wall-clock | Processes | Core hours | Execs | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `png.FuzzRender` | 10:53–12:08 | 1 h 15 min | 4 | 5.0 | 30,260,314 | 3,050 | panic `index out of range [-1]` in `internal/raster` (`1042c17ec632ec61`) |
| `pdf.FuzzRender` | 10:53–13:27 | 2 h 34 min | 4 | 10.3 | 129,334,925 | 5,956 | "fuzzing process hung": one input took over 10 s (`2bf31f18dac84054`) |
| `mermaid.FuzzRender` | 10:53–13:37 | 2 h 44 min | 4 | 10.9 | 481,865,658 | 6,452 | no failure (segment ended by a pause) |
| `mermaid.FuzzRender` | 14:29–14:39 | 10 min | 4 | 0.7 | 44,137,080 | 120 | "fuzzing process hung": one input took over 10 s (`3581d93732840db8`) |

Total: 6.7 h wall-clock, 26.9 core hours, 685,597,977 execs, 3 failures. The three failing inputs are in
`{png,pdf,mermaid}/testdata/fuzz/FuzzRender/` as regression tests; reproduced on 2026-12-04 on the owner's Mac
(Apple M-series, go1.26.6) with `go test -run=FuzzRender/<file>`:

- `png` `1042c17ec632ec61` (timeline, 1754 bytes): panics at once.
- `pdf` `2bf31f18dac84054` (malformed `graph`, 170 bytes): passes in 8.5 s (11.5 s for the test binary,
  28 MB maximum resident set); time, not memory. With coverage instrumentation and four processes sharing the
  machine it passed the fuzzer's 10 s limit for one input.
- `mermaid` `3581d93732840db8` (flowchart with an edge of 2511 `=`, 2602 bytes): passes in 16.5 s.

All three are fixed after `8a3bc4f` (see [CHANGELOG.md](CHANGELOG.md)); with the fixes they take 0.05 s, 0.44 s and
0.00 s (the last is now a `graph-limit` error). The fuzzing count starts again from the fixing commit.

### 2026-12-04, `79edd61`, M5 Pro (queued)

Queued at 14:59 behind another project's campaign (expected start about 18:48): `mermaid`, `pdf` and `png`
`FuzzRender` at once, 4 processes each, 6 h wall-clock each (24 core hours per fuzzer). Job built with
`fuzzboard/mkjob.sh`; its fuzz cache starts from the 15,581 inputs found by the `8a3bc4f` campaign.

### 2026-12-04, `79edd61`, M5 Pro

The queued campaign above. Mac mini M5 Pro (15 cores, darwin/arm64), go1.26.6, job from `fuzzboard/mkjob.sh`
(coverage instrumentation confirmed: `gathering baseline coverage`). Three fuzzers at once, 4 processes each, planned
6 h wall-clock each. Every fuzzer stopped on a failure well before its plan.

| Fuzzer | From–to (CET) | Wall-clock | Processes | Core hours | Execs | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `mermaid.FuzzRender` | 18:48–19:27 | 38 min 50 s | 4 | 2.6 | 130,440,498 | 287 | "fuzzing process hung or terminated unexpectedly: exit status 2" (`8a5e137fd02163f4`) |
| `pdf.FuzzRender` | 18:48–20:29 | 1 h 40 min | 4 | 6.7 | 187,006,225 | 1,087 | panic `index out of range [-1]` in `internal/block/layout.go:72` (`073807303ac6aa34`) |
| `png.FuzzRender` | 18:48–20:37 | 1 h 49 min | 4 | 7.3 | 100,508,800 | 2,027 | "fuzzing process hung or terminated unexpectedly: exit status 2" (`a00566bf00d9657d`) |

Total: 4.1 h wall-clock, 16.5 core hours, 417,955,523 execs, 3 failures. The failing inputs are in
`{mermaid,pdf,png}/testdata/fuzz/FuzzRender/` as regression tests; reproduced on 2026-12-04 on the owner's Mac
(go1.26.6) with `go test -run=FuzzRender/<file>`:

- `mermaid` `8a5e137fd02163f4` (`xychart` with one line value 5555555555555555.5…, 46 bytes): never ends; after
  15 s it held 6.2 GB resident memory. The flat value range was widened by ±1, the tick step became 0.5, which is
  below the float64 spacing at that magnitude, so `v += step` never advanced and the tick list grew without bound.
- `pdf` `073807303ac6aa34` (`block:0:0`, a block group 0 columns wide, 20 bytes): panics at once.
- `png` `a00566bf00d9657d` (flowchart of `&` chains, 1232 scene items on a 5572 × 7226 image, 170 bytes): passes
  in 8.8 s with 686 MB maximum resident set; time, not memory. Each shape was filled over the bounding box of all
  its polygons, so every long edge scanned a large part of the 40 Mpx image. Under fuzzing, four processes sharing
  the machine, it passed the fuzzer's 10 s limit for one input.

All three are fixed after `79edd61` (see [CHANGELOG.md](CHANGELOG.md)); with the fixes the `mermaid` input passes
in 0.25 s (the whole test binary), the `pdf` input is a `statement` error and the `png` input takes 1.5 s (686 MB, the image itself). PNG
output for the test corpus (123 files, scales 1 and 2) is byte-identical before and after the rasterizer change.
The fuzzing count starts again from the fixing commit.

### 2026-12-04, `286d0a3`, M5 Pro (queued)

Queued at 21:53, fourth in the queue (expected start about 07:40 on 2026-12-05): `mermaid`, `pdf` and `png`
`FuzzRender` at once, 4 processes each, 6 h wall-clock each (24 core hours per fuzzer). Job built with
`fuzzboard/mkjob.sh`; its fuzz cache is the one carried over from the `79edd61` campaign (18,983 files).

### 2026-12-05, `286d0a3`, M5 Pro

The queued campaign above. Mac mini M5 Pro (15 cores, darwin/arm64), go1.26.6, job from `fuzzboard/mkjob.sh`
(coverage instrumentation confirmed: `gathering baseline coverage`), fuzz cache carried over from `79edd61`. Three
fuzzers at once, 4 processes each, planned 6 h wall-clock each (24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Wall-clock | Processes | Core hours | Execs | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `pdf.FuzzRender` | 07:41–08:21 | 40 min | 4 | 2.7 | 65,627,780 | 310 | "fuzzing process hung or terminated unexpectedly: exit status 2" (`1bec578d18db0a08`) |
| `mermaid.FuzzRender` | 07:41–09:10 | 1 h 29 min | 4 | 5.9 | 324,845,673 | 399 | SVG not well-formed: `illegal character code U+0008` (`94000e40a1c9218d`) |
| `png.FuzzRender` | 07:41–13:41 | 6 h 0 min | 4 | 24.0 | 538,735,659 | 1,556 | no failure |

Total: 6.0 h wall-clock, 32.6 core hours, 929,209,112 execs, 2 failures. `png.FuzzRender` completed its 24 core hours
on `286d0a3`. The failing inputs are in `{pdf,mermaid}/testdata/fuzz/FuzzRender/` as regression tests; reproduced
on 2026-12-11 on the owner's Mac (go1.26.6) with `go test -run=FuzzRender/<file>`:

- `pdf` `1bec578d18db0a08` (`graph` of `&` chains, 300 bytes, 24 nodes and 719 edges, 704 of them labelled; within
  the FLOW-011 limits): passes in 5.8 s with 269 MB maximum resident set; time, not memory. The test renders it
  twice (SVG and PDF). Two costs grew with the square of the label count: label placement checked every candidate
  position against every other label, and the PDF clipped each of the 716 lines under labels with all 704 label
  boxes (504,000 subpaths, 45 MB of page content before compression).
- `mermaid` `94000e40a1c9218d` (`usecase` with `json 0@{"":"\b"}`, 26 bytes): the JSON escape `\b` put U+0008 in
  the drawing text, and the SVG writer copied it into the document, where XML 1.0 does not allow it.

Both are fixed after `286d0a3` (see [CHANGELOG.md](CHANGELOG.md)); with the fixes the `pdf` input passes in 2.7 s
(137 MB) and the `mermaid` input in 0.3 s (the whole test binary). On the test corpus (123 files) the SVG golden
files and the PNG output (scales 1 and 2) are byte-identical before and after. The PDF bytes change for 50 files
(fewer clip subpaths); rendered with macOS `sips` before and after, all 50 give identical images. The `pdf` input's
PDF fell from 11.6 MB to 4.1 MB. The fuzzing count starts again from the fixing commit for all three fuzzers.

### 2026-12-11, `ef6f02d`, M6 (running)

Started at 17:13 on the Mac mini M6 (12 cores, 6 performance and 6 efficiency, darwin/arm64), which stood idle:
`mermaid`, `pdf` and `png` `FuzzRender` at once, 2 processes each (the station's limit of 6), 12 h wall-clock each
(24 core hours per fuzzer), expected end 05:13 on 2026-12-12. Job built with `fuzzboard/mkjob.sh`; coverage
instrumentation confirmed; fuzz cache carried over from the `286d0a3` campaign (21,249 files).

### 2026-12-11, `612bd90`, M5 Pro (running)

Started at 20:45 on the Mac mini M5 Pro (15 cores, darwin/arm64), which stood idle: `mermaid`, `pdf` and `png`
`FuzzRender` at once, 4 processes each (the station's limit of 12), 6 h wall-clock each (24 core hours per
fuzzer), expected end 02:45 on 2026-12-12. `612bd90` follows the owner's review of the nine diagram types added
in stage 16 (railroad branch centring, edge labels on their line, one turn into spread ports), so it changes
library code after `ef6f02d`; the `ef6f02d` campaign on M6 runs on. Job built with `fuzzboard/mkjob.sh`; coverage
instrumentation confirmed; fuzz cache copied from the running `ef6f02d` campaign (22,122 files).

### 2026-12-11, `ef6f02d`, M6

Mac mini M6 (12 cores, 6 performance and 6 efficiency, darwin/arm64), 2026-12-11 17:13 to 2026-12-12 05:13 CET, three
fuzzers at once, 2 processes each:

| Fuzzer | From–to (CET) | Wall-clock | Processes | Core hours | Execs | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `pdf.FuzzRender` | 17:13–18:31 | 1 h 18 min | 2 | 2.6 | 75,678,985 | 248 | "fuzzing process hung or terminated unexpectedly: exit status 2", worker "deadlocked!" (`79497ff53067db6a`) |
| `mermaid.FuzzRender` | 17:13–22:30 | 5 h 17 min | 2 | 10.6 | 732,138,918 | 489 | same message (`eb918bfc1a1d71e3`) |
| `png.FuzzRender` | 17:13–05:13 | 12 h 0 min | 2 | 24.0 | 697,574,181 | 675 | no failure |

Total: 12.0 h wall-clock, 37.2 core hours, 1,505,391,084 execs, 2 failures.

### 2026-12-11, `612bd90`, M5 Pro

Mac mini M5 Pro (15 cores, darwin/arm64), 2026-12-11 20:45 to 2026-12-12 02:45 CET, three fuzzers at once, 4 processes
each:

| Fuzzer | From–to (CET) | Wall-clock | Processes | Core hours | Execs | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `pdf.FuzzRender` | 20:45–20:59 | 13 min | 4 | 0.9 | 19,056,195 | 81 | "fuzzing process hung or terminated unexpectedly: exit status 2", worker "deadlocked!" (`d89a7c07ef670360`) |
| `mermaid.FuzzRender` | 20:45–02:45 | 6 h 0 min | 4 | 24.0 | 1,371,339,129 | 623 | no failure |
| `png.FuzzRender` | 20:45–02:45 | 6 h 0 min | 4 | 24.0 | 445,775,998 | 481 | no failure |

Total: 6.0 h wall-clock, 48.9 core hours, 1,836,171,322 execs, 1 failure.

All three failures are inputs that ran longer than the fuzzing worker's limit of about 10 s on a busy station; none
is a panic or a wrong output. The inputs are in `{pdf,mermaid}/testdata/fuzz/FuzzRender/` as regression tests;
reproduced on 2026-12-12 on the owner's Mac (go1.26.6), one run each with the compiled test binary,
`-test.run=FuzzRender/<file>` (the `pdf` test renders SVG and PDF, so it lays the graph out twice):

| Input | Source | Before (`6ba621d`) | After |
|---|---|---|---|
| `pdf` `d89a7c07ef670360` | `graph`, 260 bytes, `&` chains with 490 labelled edges | 7.9 s, 79 MB | 4.4 s, 77 MB |
| `pdf` `79497ff53067db6a` | the same graph shape, 260 bytes | 6.7 s, 57 MB | 3.8 s, 56 MB |
| `mermaid` `eb918bfc1a1d71e3` | `flowchart`, 2.9 KB, `&` chains and a node id thousands of characters long | 6.0 s, 20 MB | 0.6 s, 19 MB |
| `pdf` `1bec578d18db0a08` (earlier campaign) | | 2.4 s | 2.0 s |

The time went to edge-label placement (LAY-031) and to finding line crossings. A label tried every position along its
horizontal segment, 8 px apart, against every nearby line and label; a very wide node gave a segment with tens of
thousands of positions. The search now turns the obstacles into intervals of blocked positions and jumps over them;
every position it keeps still passes the same exact test, so the result is the same. Segments are indexed by height,
horizontal parts of other edges are listed once instead of read from maps on every test, and the crossing search
looks only at lines within reach.

Checking the outputs before and after on the 8,260 inputs of the `mermaid` fuzz cache from the `612bd90` campaign
showed one input whose drawing changed from run to run already before the change (about one run in five):
aligning the middle branch of a fan pushed neighbours in the order of a Go map. The targets are now taken in a fixed
order; after the fix all 8,260 inputs give the same SVG three times in a row (`TestLayoutIsDeterministic` keeps the
input). The SVG golden files of the test corpus are byte-identical before and after. The fuzzing count starts again
from the fixing commit for all three fuzzers.

### 2026-12-12, `3fa032c`, M5 Pro (queued)

Queued at 11:35 on the Mac mini M5 Pro behind a job of another project that started a minute earlier on both
stations: `mermaid`, `pdf` and `png` `FuzzRender` at once, 4 processes each, 6 h wall-clock each (24 core hours per
fuzzer), expected start 14:19 and end about 20:20. Job built with `fuzzboard/mkjob.sh`; fuzz cache carried over from
the `612bd90` campaign (23,307 files). The caches of the `ef6f02d` and `612bd90` jobs are deleted.

### 2026-12-12, `3fa032c`, M5 Pro

Mac mini M5 Pro (darwin/arm64), all three fuzzers at once, 4 processes each, 6 h wall-clock planned for each (24 core
hours per fuzzer); job built with `fuzzboard/mkjob.sh`, binaries built with `-fuzz` (coverage instrumentation).

| Fuzzer | From–to (CET) | Wall-clock | Processes | Core hours | Execs | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `pdf.FuzzRender` | 14:19–14:50 | 30 min | 4 | 2.0 | 42,530,271 | 150 | "fuzzing process hung or terminated unexpectedly: exit status 2", worker "deadlocked!" (`a0104dbed017c616`) |
| `mermaid.FuzzRender` | 14:19–20:19 | 6 h 0 min | 4 | 24.0 | 1,348,820,620 | 446 | no failure |
| `png.FuzzRender` | 14:19–20:19 | 6 h 0 min | 4 | 24.0 | 419,736,062 | 369 | no failure |

Total: 6.0 h wall-clock, 50.0 core hours, 1,811,086,953 execs, 1 failure.

The failure is again an input that ran longer than the worker's limit of about 10 s: a 260-byte `graph` whose `&`
chains give about 500 labelled edges between 26 nodes. On the owner's Mac the `pdf` test took 4.95 s with it; the
target laid the graph out twice (once for SVG, to compare errors, once for PDF). Fixed in `b7b789e` (label spacing
reads a flat list of horizontal segments; a graph with 961 labelled edges 3.0 → 1.9 s) and `4d3c892` (the `pdf`
target checks its errors against `mermaid.Check` instead of a second layout; the input 4.7 → 2.5 s). The input is in
`pdf/testdata/fuzz/FuzzRender/` as a regression test. The fuzz cache of the job is deleted after this entry.

### 2026-12-12, `3a05a7a`, M5 Pro (running)

A job for `4d3c892` was queued at 18:16 and withdrawn at 20:05 before it started, because `3a05a7a` changed the
layout code (edge labels that lose their horizontal segment get room in their rank). The `3a05a7a` job took its place
in the queue and started at 20:19: `mermaid`, `pdf` and `png` `FuzzRender` at once, 4 processes each, 6 h wall-clock
each (24 core hours per fuzzer), expected end about 02:20 on 2026-12-13. Job built with `fuzzboard/mkjob.sh`
(coverage instrumentation confirmed by "gathering baseline coverage" in the logs); fuzz cache carried over from the
`3fa032c` campaign (24,244 files).

### 2026-12-12, `3c90d30`, M5 Pro (running)

The `3a05a7a` campaign ran from 20:19 to 20:40 (21 min wall-clock, 4 processes per fuzzer; `mermaid` 21,435,591,
`pdf` 6,577,672 and `png` 4,217,324 execs, no failure) and was then paused and withdrawn at the owner's request,
because `3c90d30` changed the layout code (edge tracks keep clear of ER cardinality markers and open arrowheads). It
does not count towards the soak time of any release. The `3c90d30` job took its place and started at 20:40:
`mermaid`, `pdf` and `png` `FuzzRender` at once, 4 processes each, 6 h wall-clock each (24 core hours per fuzzer),
expected end about 02:40 on 2026-12-13. Job built with `fuzzboard/mkjob.sh` (coverage instrumentation confirmed by
"gathering baseline coverage" in the logs); fuzz cache carried over from the `3a05a7a` job (29,263 files), whose
cache is deleted.

### 2026-12-12, `3c90d30`, M5 Pro

Mac mini M5 Pro (darwin/arm64), all three fuzzers at once, 4 processes each, 6 h wall-clock planned for each (24 core
hours per fuzzer); job built with `fuzzboard/mkjob.sh`, binaries built with `-fuzz` (coverage instrumentation).

| Fuzzer | From–to (CET) | Wall-clock | Processes | Core hours | Execs | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `mermaid.FuzzRender` | 20:40–22:15 | 1 h 35 min | 4 | 6.3 | 228,471,977 | 3,552 | panic `index out of range [-1]` in `internal/sequence` (`f33f25fc4a6d56b4`) |
| `pdf.FuzzRender` | 20:40–02:40 | 6 h 0 min | 4 | 24.0 | 371,282,930 | 4,691 | no failure |
| `png.FuzzRender` | 20:40–02:41 | 6 h 0 min | 4 | 24.0 | 213,922,141 | 4,265 | no failure |

Total: 6.0 h wall-clock, 54.3 core hours, 813,677,048 execs, 1 failure.

The failure is a ZenUML diagram with statements after `return` in the block of a call: the activation was closed on the
last event of the block although that event was not the reply, and with a call to itself it was closed twice. Fixed in
`e63f04f`; the input is in `mermaid/testdata/fuzz/FuzzRender/` as a regression test. The fuzzing count starts again
from the fixing commit for all three fuzzers.

### 2026-12-13, `e63f04f`, M5 Pro (running)

Started at 11:09: `mermaid`, `pdf` and `png` `FuzzRender` at once, 4 processes each, 6 h wall-clock each (24 core hours
per fuzzer), expected end about 17:10. Job built with `fuzzboard/mkjob.sh` (coverage instrumentation confirmed by
"gathering baseline coverage" in the logs); fuzz cache moved from the `3c90d30` job (41,771 files). Candidate for
release v0.2.0.

### 2026-12-13, `e63f04f`, M5 Pro

Mac mini M5 Pro (darwin/arm64), all three fuzzers at once, 4 processes each, 6 h wall-clock planned for each (24 core
hours per fuzzer); job built with `fuzzboard/mkjob.sh`, binaries built with `-fuzz` (coverage instrumentation).

| Fuzzer | From–to (CET) | Wall-clock | Processes | Core hours | Execs | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `mermaid.FuzzRender` | 11:09–17:09 | 6 h 0 min | 4 | 24.0 | 1,316,618,953 | 1,842 | no failure |
| `pdf.FuzzRender` | 11:09–17:09 | 6 h 0 min | 4 | 24.0 | 495,726,164 | 949 | no failure |
| `png.FuzzRender` | 11:09–11:22 | 13 min | 4 | 0.9 | 5,163,435 | 39 | "fuzzing process hung or terminated unexpectedly: exit status 2", worker "deadlocked!" (`47077336d82f90e1`) |

Total: 6.0 h wall-clock, 48.9 core hours, 1,817,508,552 execs, 1 failure.

The failure is an input that ran longer than the worker's limit of about 10 s, not a panic or a wrong output: a
259-byte `flowchart` whose `&` chains give hundreds of labelled edges. On the owner's Mac it takes 3.7 s, about two thirds
of it in the layout (placing edge labels); v0.1.1 did not finish it in 110 s. It is the known limit of very dense graphs.
Owner's decision of 2026-12-13: release v0.2.0 with the limit described, and speed the layout up later. The previous
`png` campaign ran its full 24 core hours without a failure on `3c90d30`; the only library change since then is the
ZenUML fix in `e63f04f`. The input is in `png/testdata/fuzz/FuzzRender/` as a regression test.

### 2026-12-13, `80f5839`, M5 Pro (running)

Started at 17:40 on the Mac mini M5 Pro: `mermaid`, `pdf` and `png` `FuzzRender` at once, 4 processes each, 6 h
wall-clock each (24 core hours per fuzzer), expected end about 23:40. `80f5839` speeds up label placement and page
fitting on very dense graphs (the `png` input `47077336d82f90e1` from the v0.2.0 campaign: 3.6 → 0.38 s in the test);
the drawings are byte-identical. Job built with `fuzzboard/mkjob.sh` (coverage instrumentation confirmed by "gathering
baseline coverage" in the logs). No fuzz cache was left from earlier jobs, so the campaign starts from the seeds in
`testdata/fuzz`. M6 and P16 were busy with other projects' campaigns.

### 2026-12-13/14, `80f5839`, M5 Pro (finished)

Mac mini M5 Pro, 2026-12-13 17:40 – 23:40, 6.0 h wall-clock, all three fuzzers at once with 4 processes each:
24 core hours (6 h × 4) per fuzzer. No failures; the job stopped on its planned time.

| Fuzzer | Executions | New inputs | Result |
|---|---|---|---|
| `mermaid` `FuzzRender` | 1,143,070,649 | 7,623 | PASS |
| `pdf` `FuzzRender` | 388,873,894 | 6,044 | PASS |
| `png` `FuzzRender` | 203,728,929 | 5,249 | PASS |

The `png` fuzzer, which stopped after 13 minutes on `e63f04f` (v0.2.0) on a very dense graph, now ran the full plan.
No new seeds to add. The job's fuzz cache was removed.

### 2026-12-14, `5ef368e` (branch `click-links`), M5 Pro (finished)

Campaign for clickable flowchart nodes (`click … href`, ADR 0014), submitted with `fuzzboard submit`. Mac mini M5 Pro,
2026-12-14 01:40 – 07:40, 6.0 h wall-clock, 4 processes per fuzzer: 24 core hours (6 h × 4) per fuzzer. No failures.

| Fuzzer | Executions | New inputs | Result |
|---|---|---|---|
| `mermaid` `FuzzRender` | 1,097,880,976 | 7,483 | PASS |
| `pdf` `FuzzRender` | 405,665,342 | 6,162 | PASS |
| `png` `FuzzRender` | 204,582,416 | 5,425 | PASS |

No new seeds to add. The job's fuzz cache was removed.

### 2026-12-14, release v0.3.0

Released from the merge of the branch `click-links` into `main`; its library code is that of `5ef368e`, which was
fuzzed for 72 core hours without a failure (entry above), on top of 72 core hours without a failure on `80f5839`. Since
`5ef368e` only documentation has changed.

### 2026-12-14, `3558825`, pgx1 (finished, two slow inputs)

Campaign for the look of linked labels (ADR 0015), submitted with `fuzzboard submit`. pgx1 (linux/arm64, GB10),
start 2026-12-14 11:45, 6 processes per fuzzer (18 in total, so core hours are wall-clock × 6 × 10/18), planned
7 h 12 min wall-clock each (24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 11:45–18:57 | 24.0 | 1,959,495,454 | 8,162 | PASS |
| `pdf` `FuzzRender` | 11:45–15:13 | 11.6 | 216,487,089 | 5,625 | stopped: time limit of one input (`afec771c9df3264e`) |
| `png` `FuzzRender` | 11:45–15:34 | 12.7 | 150,640,140 | 4,948 | stopped: time limit of one input (`8ae466155dc78be5`) |

Both inputs are dense flowcharts with `&` chains and without links. They finish, but slowly, and the fuzzer's worker
gave up waiting (`panic: deadlocked!`). v0.3.0 draws both to the same SVG, byte for byte, in the same time, so the
slowness is not new. Measured on the owner's MacBook Air M4 with plain `go test`:

- `pdf` `afec771c9df3264e` (240 bytes, 932 text elements): 7.2–7.5 s, about three quarters of it in the layout.
- `png` `8ae466155dc78be5` (164 bytes): 3.0 s; the drawing is 5493 × 10834 px, and most of the time is PNG encoding.

Both inputs were added to `testdata/fuzz`. The job's fuzz cache was removed.

### 2026-12-14, release v0.3.1

The library code is that of `3558825` (entry above). Since then only documentation and the two new seeds have changed.
The owner decided to release with the two slow inputs as a known limit, because v0.3.0 is equally slow on them.

### 2026-12-15, `9991366`, M5 Pro (finished, one slow input)

Campaign for the faster layout of dense graphs (ADR 0016), submitted with `fuzzboard submit`. M5 Pro (darwin/arm64),
start 2026-12-15 13:11, 4 processes per fuzzer (12 in total), planned 6 h wall-clock each (24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 13:11–19:11 | 24.0 | 1,193,225,248 | 7,433 | PASS |
| `pdf` `FuzzRender` | 13:11–14:05 | 3.6 | 12,977,160 | 2,239 | stopped: time limit of one input (`c4e2f3d91cdb56dc`) |
| `png` `FuzzRender` | 13:11–19:11 | 24.0 | 247,188,595 | 5,578 | PASS |

### 2026-12-15, `f08d300`, pgx1 (finished, one slow input)

Campaign for links in entity relationship and class diagrams and `WithLinks` (ADR 0017), submitted with
`fuzzboard submit`. pgx1 (linux/arm64, GB10), start 2026-12-15 14:33, 6 processes per fuzzer (18 in total, so core
hours are wall-clock × 6 × 10/18), planned 7 h 12 min wall-clock each (24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 14:33–21:45 | 24.0 | 1,913,179,964 | 7,897 | PASS |
| `pdf` `FuzzRender` | 14:33–14:46 | 0.7 | 4,549,246 | 1,144 | stopped: time limit of one input (`283290840d40c5aa`) |
| `png` `FuzzRender` | 14:33–21:45 | 24.0 | 469,817,244 | 6,164 | PASS |

### 2026-12-15, `704310d`, pgx2 (finished, one slow input)

Campaign for nested self-loops (LAY-034), the candidate for v0.3.2, submitted with `fuzzboard submit`. pgx2
(linux/arm64, GB10), start 2026-12-15 14:40, 6 processes per fuzzer (18 in total, so core hours are wall-clock × 6 ×
10/18), planned 7 h 12 min wall-clock each (24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 14:40–21:52 | 24.0 | 1,852,263,721 | 7,968 | PASS |
| `pdf` `FuzzRender` | 14:40–15:10 | 1.7 | 8,477,755 | 2,016 | stopped: time limit of one input (`f186451a3c8bc961`) |
| `png` `FuzzRender` | 14:40–21:52 | 24.0 | 328,055,884 | 5,872 | PASS |

The three `pdf` inputs are of the same kind as `afec771c9df3264e` from the `3558825` campaign: a one-line flowchart
whose `&` lists give 920–984 edges, each at least 16 ranks long (about 15,000 ranks of edges in all), between 31–35
nodes. They finish, but the worker gave up waiting after 10 s (`panic: deadlocked!`). Measured on the owner's MacBook Air
M4 with plain `go test` on `704310d`: `c4e2f3d91cdb56dc` 7.8 s, `283290840d40c5aa` 5.0 s, `f186451a3c8bc961` 8.0 s.
All three were added to `testdata/fuzz`. The jobs' fuzz caches were removed.

### 2026-12-16, `43d28c7`, pgx2

Campaign for the limit on the total length of a graph's edges (ADR 0018), the candidate for v0.3.2, submitted with
`fuzzboard submit`. pgx2 (linux/arm64, GB10), go1.26.6, start 2026-12-16 00:16, 6 processes per fuzzer (18 in total, so
core hours are wall-clock × 6 × 10/18), planned 7 h 12 min wall-clock each (24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 00:16–07:28 | 24.0 | 1,738,465,926 | 8,024 | PASS |
| `pdf` `FuzzRender` | 00:16–07:28 | 24.0 | 499,345,004 | 6,752 | PASS |
| `png` `FuzzRender` | 00:16–07:28 | 24.0 | 338,806,863 | 5,964 | PASS |

72 core hours, 2,576,617,793 executions, no failure. No new seeds. The job's fuzz cache was removed.

### 2026-12-16, `a7e24df`, M5 Pro (finished, two slow inputs)

Campaign for the compact layout (LAY-036, ADR 0019) and the removal of needless jogs (LAY-035), the candidate for
v0.3.3, submitted with `fuzzboard submit`. M5 Pro (darwin/arm64), go1.26.6, start 2026-12-16 07:41, 4 processes per
fuzzer (12 in total), planned 6 h wall-clock each (24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 07:41–13:41 | 24.0 | 1,303,124,997 | 7,593 | PASS |
| `pdf` `FuzzRender` | 07:41–08:37 | 3.7 | 14,277,269 | 2,617 | stopped: time limit of one input (`08dc5457ba806341`) |
| `png` `FuzzRender` | 07:41–12:11 | 18.0 | 148,937,141 | 5,071 | stopped: time limit of one input (`ccf9b034bb6cd0cf`) |

Both inputs are one-line flowcharts whose `&` lists give hundreds of edges over many ranks, within the limits of
ADR 0018. The worker gave up waiting after 10 s (`panic: deadlocked!`). Measured on the owner's MacBook Air M4 with
plain `go test`: 3.8 and 4.0 s on `a7e24df`, 0.7 and 0.9 s on v0.3.2; the difference was the removal of needless
jogs (LAY-035), now faster and limited to 10,000 tries per layout level (ADR 0020): 1.2 and 1.3 s. Both inputs
were added to `testdata/fuzz`. The job's fuzz cache was removed.

### 2026-12-16, `32875b1`, pgx1

Campaign for the faster and limited removal of needless jogs (LAY-035, ADR 0020) with the compact layout (LAY-036),
the candidate for v0.3.3, submitted with `fuzzboard submit`. pgx1 (linux/arm64, GB10), go1.26.6, start 2026-12-16
14:55, 6 processes per fuzzer (18 in total, so core hours are wall-clock × 6 × 10/18), planned 7 h 12 min wall-clock
each (24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 14:55–22:07 | 24.0 | 1,768,239,614 | 8,113 | PASS |
| `pdf` `FuzzRender` | 14:55–22:07 | 24.0 | 583,865,660 | 6,759 | PASS |
| `png` `FuzzRender` | 14:55–22:07 | 24.0 | 349,544,231 | 5,989 | PASS |

72 core hours, 2,701,649,505 executions, no failure. No new seeds. The job's fuzz cache was removed.

### 2026-12-31, `9738ff0`, P16

Campaign for the centred one-style label lines and the `-font-bold` and `-font-italic` flags (COM-011), the
candidate for v0.3.4, submitted with `fuzzboard submit`. P16 (linux/amd64, i9-13980HX), go1.27.5, start 2026-12-31
18:21, 5 processes per fuzzer (15 in total, so core hours are wall-clock × 5 × 8/15), planned 9 h wall-clock each
(24 core hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 18:21–03:21 | 24.0 | 775,255,932 | 7,632 | PASS |
| `pdf` `FuzzRender` | 18:21–03:21 | 24.0 | 180,883,088 | 6,033 | PASS |
| `png` `FuzzRender` | 18:21–03:21 | 24.0 | 86,219,756 | 4,836 | PASS |

72 core hours, 1,042,358,776 executions, no failure. No new seeds. The job's fuzz cache was removed.

### 2027-01-01, `f3edaef`, P16

Campaign for the links and anchors in railroad diagrams and `WithLinkStyle` (COM-012 to COM-014), the candidate for
v0.3.5, submitted with `fuzzboard submit`. P16 (linux/amd64, i9-13980HX), go1.27.5, start 2027-01-01 21:16, 5
processes per fuzzer (15 in total, so core hours are wall-clock × 5 × 8/15), planned 9 h wall-clock each (24 core
hours per fuzzer).

| Fuzzer | From–to (CET) | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|
| `mermaid` `FuzzRender` | 21:16–06:16 | 24.0 | 829,199,598 | 7,657 | PASS |
| `pdf` `FuzzRender` | 21:16–06:16 | 24.0 | 180,356,069 | 6,031 | PASS |
| `png` `FuzzRender` | 21:16–06:16 | 24.0 | 82,455,789 | 4,915 | PASS |

72 core hours, 1,092,011,456 executions, no failure. No new seeds. The job's fuzz cache was removed.
