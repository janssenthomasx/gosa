# MANIFEST — text/tabwriter (task 170, segment 4)

- Package: `text/tabwriter` (Go 1.27.2, source `tabwriter.go`, 601 lines,
  sha256 `202c00a1…`).
- Port file: `gostd/text_tabwriter.gsa` — **1,925 lines, 115,793 bytes,
  sha256 `b7669d03f1f7d417982d14c0149d39d247f50f483b4fb0f539e355ef1c83e70f`**.
- Census: `WAVE2-TABWRITER-CENSUS-170.md` (185 lines, sha `79fac02b…`).
- Segment report: `WAVE2-TABWRITER-170.md`.
- Landed: gosa main, commit <TBD — filled in by the push>.
- Gosla count after this landing: **85/180**.

## Public API (ported)

- `Writer` (struct): `Init`, `Flush`, `Write` — all taking/returning by
  value, errors threaded as `*GosError` return values (see handlePanic).
- `NewWriter` — constructor (Init over a fresh Writer).
- `const Escape = '\xff'` (255u8).
- Flags: `FilterHTML = 1`, `AlignRight = 2`, `DiscardEmptyColumns = 4`,
  `TabIndent = 8`, `StripEscape = 16`, `Debug = 32`.
- No f64, no reflection, no generics, no OS/net in the port.

## Imports (all landed)

- `fmt` — **not used by the port.** The census planned 1 call site
  (`go_fmt_sprintf` for the panic message), but `go_fmt_sprintf` with
  GosVal string args double-frees (see the Sprintf note below), so the
  panic message is built by direct byte concatenation and the port
  calls no fmt symbol at all.
- `io` — `Writer` + `ErrShortWrite` (target id 900014) are named in the
  census but **unreachable through the sink** (see G2); no io symbol is
  called.
- `unicode/utf8` — `go_utf8_rune_count` (1 call site: `updateWidth`).

## Design (deviations from a literal port, all deliberate)

- **G2 writer kind — csv-style sink.** The port writes into an
  `out: Vec<u8>` sink threaded by return value (`write0` appends to the
  sink and returns it); there is no `GosIoWriter`. `GosIoWriter`'s only
  kinds are DISCARD/MULTI/OFFSET and it silently drops unknown kinds, so
  it cannot model a byte sink. Consequence: `write0` is infallible and
  `ErrShortWrite` (900014) is unreachable; no new target id.
- **G1 defer/recover — handlePanic hand-modeled.** The emitter has no
  defer/recover (standalone queue item, Muse 29183 — not a defect).
  `Write`/`Flush` thread errors by return value (`*GosError`, nil =
  success): on error `Flush` resets the writer state (Go's handlePanic
  resets on "Flush"), `Write` does not. The panic message
  (`tabwriter: panic during <op> (<err>)`) is built by direct byte
  concatenation (see the Sprintf note below) and returned as the
  error string. The 2 panic tests
  are modeled-equivalence: the demo compares the produced message
  against the Go oracle's recovered panic string. Actual panic
  propagation through a failing writer is unportable (the sink never
  fails; no defer/recover in the emitter) — recorded as an omission.
- **Flags are arithmetic.** SLA has no bitwise `&`/`|` on i64 (probe
  Q2 fails to type-check). A flag is set iff `(flags / bit) % 2 == 1`
  (flags ≥ 0, bit a power of two); clearing is subtract-if-set. Demo
  flag expressions are computed in Python as sums.
- **Go slices → copy-loop helpers.** SLA has no `[:n]`/`[0:]` syntax
  (the census claim "reslice is proven (csv)" is WRONG — csv.gsa has
  zero `[:` uses). The port uses `__go_tabwriter_slice_*` helpers +
  `Vec::new()` resets.
- **Go switches → if/else chains.** SLA has no `switch` (zero uses
  corpus-wide). `Write`'s ch-switch and `startEscape`/`endEscape`
  are if/else chains.
- **Fixed arrays are `[u8; 8]`; `padbytes` is a `Vec<u8>`.** `[8]u8`
  is a syntax error (UnexpectedTypeToken); the working spelling is
  `[u8; 8]` (field + literal both parse). BUT a `[u8; 8]` field inside
  a by-value struct segfaults on copy (gdb: the 8-byte copy used the
  array VALUE 0x2e2e… as a source pointer), so `padbytes` is a
  `Vec<u8>` (8 copies of padchar, built in `Init`).
- **Cells are stored FLAT, not nested.** The port first used
  `lines: Vec<Vec<Cell>>` (the Go shape). In the mini-splice that
  crashed: a cell pushed by `terminate_cell` was visible in the
  caller right after the return but read as len 0 by the next
  by-value call (`add_line`) — a by-value staleness / codegen defect
  (small standalone probes of the same pattern all pass; it needs
  the large-program context). The port now stores `cells:
  Vec<Cell>` + `line_cells: Vec<i64>` (cell count per line) +
  `cur_line_n: i64` (cells in the current line); `line_cells` holds
  CLOSED lines only and the current line is implicit (`reset` does
  NOT call `add_line` — an `add_line` there pushed a spurious empty
  line), and `flush_no_defers` seals the current line before
  `format` so the line count is exact. This is a workaround for a
  compiler defect; the minimal repro is queued for Kit's defect
  team via Muse (Muse 28914 channel).
- **`len()` is unsigned — guards must not subtract.** `len(x) - 1`
  underflows to a huge value when `len(x) == 0`, so `column <
  len-1` took the wrong branch on an empty line and indexed
  `line[0]` (panic 32, the Vec OOB guard). Guards are written
  without subtraction (`len(line) > column + 1`,
  `len(cline) <= column + 1`).
- **Last line writes `buf[pos:]`, not `buf[pos:pos+cell.size]`.**
  Go writes all remaining bytes; after `terminate_cell` resets
  `b.cell` to size 0 the cell-size form writes nothing and drops
  trailing text. The port slices `pos` to `len(b.buf)`.
- **Sprintf + GosVal args double-free (compiler defect, worked
  around).** `go_fmt_sprintf` with no args works, but with a
  `Vec<GosVal>` string arg it aborts `free(): invalid pointer`
  inside Sprintf (probe3: "arg pushed" then abort). The by-value
  copy of a `Vec<GosVal>` shares the inner `Vec<u8>` buffers and
  both copies free them. The panic message is plain bytes, so it
  is built by direct concatenation (`__go_tabwriter_append_bytes`)
  and the port calls no fmt symbol. The defect is queued for Kit's
  defect team via Muse (Muse 28914 channel); the Sprintf probes
  are in `probe_sprintf*_ms.gsa` (test vehicle only).
- **All Vec helpers are functional** (return Vec, rebind at every call
  site) per the segment-3 finding: void by-value Vec helpers are
  no-ops and trip UseAfterMove at build time. This includes the
  port's own `__go_tabwriter_*` append helpers.
- **Errors are `*GosError`, never bare `ptr`**, so the file is
  identical under the splice transform and standalone.
- **`addLine` capacity is not modeled.** Go's `addLine` reuses the
  previous line's capacity; the port always appends a fresh empty
  line. Contents are identical; capacity is unobservable.
- **`dump()` is debug-only and not ported.**
- **No tilde character anywhere in the file** (builder assert).

## Panics (gostd block)

- `77657` — `Init` with a negative minwidth/tabwidth/padding.
- `77658` — `writePadding` "internal error" (non-tab branch with n < 0).
- No new target ids (ErrShortWrite 900014 unreachable through the sink).

## Census corrections (found first-hand at writer phase)

1. `[8]u8` is a syntax error; the working spelling is `[u8; 8]`.
2. Slice syntax `[:n]` / `[0:]` does not exist in SLA; the census
   "reslice is proven (csv)" claim is wrong.
3. `switch` does not exist in SLA; all Go switches lower to if/else.
4. Array literals do not coerce to `Vec<u8>` (TypeMismatch); byte
   literals are explicit push sequences.
5. `Vec::from` does not exist; `bytes_from_str` is not available in
   the `.gsa` check env (sla_std/bytes.sla is not auto-loaded).
6. Bitwise `&`/`|` do not exist on i64; flag tests are arithmetic.

## Probes (all first-hand on box 25027, gosla check + build-exe + run)

- P1–P6 all pass: `[u8; 8]` field, push empty Vec as element, indexed
  push `w.lines[last].push(c)`, destructure fallback, slice helpers +
  `Vec::new()` reset, direct field push on a by-value struct param.
- Q1 array-literal→Vec fails (TypeMismatch); Q2 bitwise ops fail
  (TypeMismatch) — both recorded as gaps, worked around as above.
- R1–R4 struct-field assignment on by-value params all pass; param
  reassignment (`b = other`, `x = x + 1`, `b = f(b)`) all pass.
- Move probe: `let line = lines[0]` copies the Vec element; the source
  slot stays intact, so read-only `line := b.lines[i]` is safe.
- `UseAfterMove` on a struct-literal field (fixed in the port):
  `terminate_cell` computed `n = len(b.lines[last])` before moving `b`
  into the result struct (the literal's fields are evaluated in order).

## XCHECK (vs Go 1.27.2 oracle, box 25027)

- Table: 53 cases × 3 write modes (whole-buffer / per-byte /
  per-rune) = **159 checks**; max expected output 227 bytes
  (< 1000, G9 satisfied); max src 138 bytes.
- Examples: 3 in-memory (Init, elastic, trailingTab).
- Panic tests: 2 modeled (exact messages by direct byte concat).
- **Model vs oracle (parser level): 164 cases, 0 mismatches**
  (`XCHECK-ALL-OK`). One model fix during the run: Go's example
  runner compares `TrimSpace(stdout)` vs `TrimSpace(block)`, so the
  `// output:` block omits trailing empty lines; the model restores
  them (ExampleWriter_Init is 105 bytes, not 104).
- **Demo execution (mini-splice, 8,637 lines, sha
  `e6228fa14d0e7bc9…`): gosla check rc=0, build-exe rc=0, run rc=0,
  `TABWRITER-DEMOS-ALL-OK`** — all 53 cases × 3 modes + 3 examples
  + 2 panic models (164 checks). The clean port file is
  `text_tabwriter.gsa` sha `b7669d03f1f7d4179…` (1,925 lines).

## Test-vehicle note (NOT part of this landing)

The mini-splice (errors + strconv + strings + fmt + bytes + utf8 +
tabwriter + harness) is the XCHECK execution vehicle only. Its dep
sections are patched in the vehicle alone (functional return+rebind
for the void-append family in strings/fmt/bytes, plus rebind of
bare-statement `__go_utf8_append` calls; reused src bindings passed
as `.clone()`): the landed dep files carry the systemic void-append
family (segment-3 report §5; Muse 28914 forwarded to Kit's defect
team), which passes `gosla check` but fails `build-exe` with
UseAfterMove (trap 1009) — first hit in `go_strings_replace`, then
`go_bytes_replace`. The landed files are untouched by the vehicle
patch; a proper fix batch for those deps is a queued follow-up.
The harness also provides the three frontend-emitted contract stubs
(`go_math_float64frombits`, `go_stringer_dispatch`,
`go_host_write_stdout`), which are never called by the port.

## Line count

1,925 lines (census estimate was ~900–1,300). The excess is literal
volume: 53 cases with byte-literal push sequences (max expected 227
bytes, max src 138 bytes) plus the 3 examples and 2 panic models.
No logic was added beyond the census plan.
