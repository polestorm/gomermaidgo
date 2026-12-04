# Test log

Releases, fuzzing campaigns and test corpus runs, oldest first. Entries are appended, never edited. Fuzzing time is
given both as wall-clock time and as core hours (processes × wall-clock time); the fuzz targets are described in
[fuzzing.md](fuzzing.md).

## Releases

| Version | Date | Commit | Fuzzing before release |
|---|---|---|---|
| v0.1.0 | 2026-11-23 | `6f0820b` | none recorded |
| v0.1.1 | 2026-11-25 | `d719352` | none recorded |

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
