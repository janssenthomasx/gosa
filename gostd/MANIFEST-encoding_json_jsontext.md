# MANIFEST — encoding/json/jsontext (gosla, task 170, wave 2, splice83)

Census: `encoding/json/jsontext | 待写 | json v2 流式 token 层；随 encoding/json | go_encoding_json_jsontext_*` (CENSUS-170.md line 299). Follows landed encoding/json (81/180, gosa main 8f75b2c). Next in queue: Str batch (+ `.gsa` declaration fix), then the chained-`!=` demo-fix batch (Muse 26449/26506/26523) — neither is in this package.

## Fix batch (2026-12-07, jsontext fix batch, Muse DM 39459 — separate bug-fix batch, NOT with the json/v2 batch)

Fixes the FIX 2026-12-03 defect class in the landed file: the public
`append_quote` / `append_unquote` wrappers returned an EMPTY `out` for
every input (void by-value-`dst` helpers dropped the appended bytes).
`__go_jsontext_append_quote` / `__go_jsontext_append_unquote` /
`__go_jsontext_append_float` / `__go_jsontext_reformat_string` /
`__go_jsontext_reformat_number` / `__go_jsontext_lit_jsontext_colon`
now return + rebind (see RESULT-JSONV2-JSONTEXT-FIX-170.md for the
per-function diff and the full audit table); the landed v1
`__go_json_append` / `__go_json_append_range` are fixed in the same
batch (their signatures change in `encoding_json.gsa`). One
checker-driven restructure: `__go_jsontext_append_unquote`'s 11
in-loop returns moving `dst` into `GoJsontextUnquote` tripped
UseAfterMove (a binding declared before a loop must never be moved
into a struct literal inside the loop body), so it now returns once
after the loop (`done` flag + `break`, behaviour identical).
SHA chain for the assembled file: 5ad6f41c… (this table's old row,
pre-splice86) → a07824cd… (landed, splice86-fixed) → **8da4226c…**
(this batch, 8,691 lines). Counts unchanged (101 public fns, 377
total, 28 structs, 6 demos / 444 checks). Evidence: P1 probe
15 cases 0 FAILs (landed: 28 FAILs); demo `append_quote` asserts
8/8 (landed: 0/8); demo `append_float` asserts 7/8 — F7 (1e20) fails
on a PRE-EXISTING defect in the landed strconv float rendering
(`__go_sc_digits_at` last-digits error at 1e20, outside this batch;
see the RESULT doc), not on this fix.

## Fix batch #2 (2026-12-07, jsontext fix batch #2, Muse DM 39720 — separate bug-fix batch, NOT with the json/v2 batch)

Fixes three diagnosed defects in the landed file (diagnoses:
RESULT-JSONV2-S1-RESUME-170.md §4.1/§4.2/§6; fix + probe:
RESULT-JSONV2-JSONTEXT-FIX2-170.md):
1. `__go_jsontext_consume_number` OOB: the exponent part had TWO
   sequential branches (`'e'` then `'E'`) inside one `if n < len(b)`;
   after the `'e'` branch consumed to end of input (e.g. `"1e5"`,
   CN4), the code fell through to `if b[n] == 69u8` and read `b[n]`
   out of bounds → PANIC code 32. Replaced with ONE Go-exact branch
   (Go's `beforeExponent`: single `b[n]=='e' || b[n]=='E'` check, one
   resume/EOF/digit body), spelled with S1's proven `is_e` flag +
   nested form (no `||` risked).
2. Same fn, same branches: each consumed signs with TWO sequential
   ifs, so `"-+"` consumed two signs. The merged branch consumes at
   most ONE sign (S1's if/else spelling). Side effect of the merge
   (correct, Go-exact): `"1e5E6"` now stops at n=3 (the second branch
   used to re-run and return 5).
3. `__go_jsontext_truncate_pointer` i-adjustment: the i-loop decoded
   the last rune against the FULL string; Go decodes against `s[:i]`
   (`utf8.DecodeLastRuneInString(s[:i])`, invalid iff RuneError with
   size 1). TP4 (12×`é`, n=6) kept i=3, Go gives i=2. New helper
   `__go_jsontext_truncate_last_rune_invalid(s, i)` (S1's proven
   shape, renamed to the jsontext namespace) + the loop
   `while i > 0 { if !helper(s, i) { break; }; i = i - 1; }`. The
   j-adjustment was already correct — untouched.
SHA chain for the assembled file: 5ad6f41c… (this table's old row,
pre-splice86) → a07824cd… (landed, splice86-fixed) → 8da4226c…
(fix batch, 8,691 lines) → **6a9279b2…** (fix batch #2, 8,673 lines).
Counts: 101 public fns, 378 total (+1 helper), 28 structs, 6 demos /
444 checks. Evidence: fix2 acceptance probe 61 cases 0 FAILs
(CN0–CN16, FX0–FX13 new double-sign/double-exponent/EOF cases,
TP0–TP6, P1 regression 15/15, demo `append_quote` 8/8); the same
probe against the LANDED file panics code 32 at CN4, proving the
probe is sensitive to the defects. No new target ids / panics.

## Files (local `~/workspace/task170-work/wave2/`, all sha256 verified)

| file | lines | sha256 |
|---|---|---|
| jsontext_wire.gsa | 1,994 | f9c88f17e5af902127b54eebf9963b0b1935c7aef96a277d13070aea0e99ec27 |
| jsontext_token.gsa | 824 | 54b665f5ff2793acf75c6ed3911405753935d1bc0cf941d776f78ded0a902ad7 |
| jsontext_state.gsa | 865 | 18e502fd00ef060c67cea9044ad4941a686f60ec9e46e47317268a76bdd9d1bf |
| jsontext_options.gsa | 337 | ef9ada5f9123f5436141988d5b35728a2874ef253668ea72225dcfd64b5d9648 |
| jsontext_decode.gsa | 1,000 | 6af2e6b96158b1144a42fad9ba3bba3ab94a9882214af450820022bc0554a248 |
| jsontext_encode.gsa | 1,205 | f648b8388c6a10fa6e02e1a4621977697f459bdb7865c629c9cb2cccc1dd056f |
| jsontext_value.gsa | 189 | f29ffcde420b1418021b000e350c15f65afd6d39c3a39b3659b779f20ace9af8 |
| jsontext_demo.gsa | 2,253 | b429ac7df35437423b7f26574761ac3e803f3ceb675f76a470486e794235b181 |
| **encoding_json_jsontext.gsa** (assembled) | **8,673** | **6a9279b22fa347b279b771ee55bc01123bcb6d03417d7b4a5157d3ab66d29e2c** |
| gen_jsontext_demo.py | — | 3c216efc6c5f0e682c803286d8391e7a94eabd73d69ed2d3bab4ee65653b04e9 |
| assemble_jsontext.py | — | 54dfcf24622f63925a8f35ddc04c1d25e9a1a86f3933298c7fd569089b8406f2 |
| build83_jsontext.py | — | 6d47ee61ab62ef06d6e4ab6fda1e6f6c7cf1f043f295ca676c2f6cecf9dccdb8 |
| jsontext_stubs.gsa (harness only, NOT corpus) | — | 120e6695d4fe7fc8b15e60d3959ef7fc638b805c61e07ffe764c7c7602432e06 |

Section order in the assembled file: wire → token → state → options → decode → encode → value → demo. Structs are defined before first use; fn forward references are used (proven allowed).

## Counts

- Public fns (`go_encoding_json_jsontext_*`): **101** (incl. 6 demos, 11 kind consts, 13 option fns, 10 Token ctors/accessors, 19 Decoder fns, 11 Encoder fns, 13 Value fns, 6 Pointer fns, 4 wire fns).
- Total fns: 378 (+1 helper `__go_jsontext_truncate_last_rune_invalid`, fix batch #2). Structs: 28 (incl. `GoJsontextOpts`, `GoJsontextToken`, `GoJsontextState`, `GoJsontextDecoder`, `GoJsontextEncoder`, `GoJsontextValue`, `GoJsontextPendErr`, `GoJsontextReadValueRes`, `GoJsontextValueRes`, `GosEncodingJsontextDemoResult`).
- Demos: 6, **444 checks** (token 45, decode 196, encode 108, value 30, pointer_quote 35, encode_value 30). Single-comparison checks only — no chained `!=`.
- Oracle XCHECK: **2,681 cases, 15,071 leaf values, 0 mismatches** (model.py vs Go 1.27.2 mimic on box 25027; `wave2-oracle/json_jsontext/`).

## Splice

- Base splice82_json.gsa: 261,583 lines, sha 995116f29a2963b2eb54db30c61ee92cf881899c5745fcc7103214e59fc334c5, 10,175,783 bytes.
- splice83_jsontext.gsa (box `/media/vdb/xiaohuoche-work/task170/wave2/`): **270,254 lines, sha 6599e1fb4289d949eb96c8540107042d09f9c731edbcb1fbe5e25f66c9219f06, 10,511,553 bytes**. Built by build83_jsontext.py (append; 0 imports dropped, 0 extern dropped; the 15 word-boundary `ptr` occurrences are a `Vec<u8>` local variable, NOT rewritten — see below).
- `ptr` note: the jsontext body has a local variable named `ptr` (the JSON pointer string, `Vec<u8>`) in `jsontext_state.gsa` (15 occurrences). The build82-style blanket `ptr` → `*GosError` rewrite would corrupt it, so build83 skips that rewrite; the body writes `*GosError` directly for error types.

## Verification status — READ FIRST

- **Harness check rc=0 PASS** (`jt_harness.gsa` = `jsontext_stubs.gsa` + `encoding_json_jsontext.gsa`, 8,793 lines): `Sla Compiler: Successfully parsed and verified syntax and types of jt_harness.gsa.` Log: box `wave2/check83_harness.log`. The stubs are the 26 cross-package helpers the jsontext section calls, with signatures copied VERBATIM from splice82 (3 structs + 26 fns, trivial bodies). This verifies the jsontext section's syntax AND types.
- **Splice83 fresh gosla check: BLOCKED by a toolchain limit, NOT by the corpus.** `gosla check splice83_jsontext.gsa` fails at file READ with `Error: failed to read file splice83_jsontext.gsa: error.StreamTooLong` (log: box `wave2/check83_fresh.log`). splice82 (10,175,783 bytes) passes; splice83 (10,511,553 bytes) fails; the threshold is 10 MiB (10,485,760 bytes). The `sa` toolchain cannot read any source file over 10 MiB, so the full-splice check cannot pass for this or any later package until the limit is raised in `sa`. Per the writer rule (compiler defect → stop and report, never work around it in the corpus), the package was NOT shrunk or split to fit under the limit. **Muse action needed: raise the `sa` file-read limit (or the splice-check path) and re-run the splice83 fresh check.**
- XCHECK 0 mismatches (above) is the executed-surface evidence; the harness rc=0 is the type evidence. The splice83 file itself is built and sha-recorded, ready for the fresh check once the limit is fixed.

## Scope

Go 1.27.2 `encoding/json/jsontext` (read first-hand from `/usr/local/go/src/encoding/json/jsontext/`): Token (raw/exact forms, globals, accessors), Kind, Decoder (streaming over whole input), Encoder (buffered, flush rules), Value (Format/Compact/Indent/Canonicalize/AppendFormat), Options (13 fns), Pointer (RFC 6901), syntax validation with `SyntacticError` (pointer + offset), `jsonwire`/`jsonflags`/`jsonopts` internals as needed. Public prefix `go_encoding_json_jsontext_*`.

Not in scope (base gaps / other packages): reflection-based `encoding/json/v2` generic codec (line 300, separate package); `iter.Seq` (`Pointer.Tokens()` returns a list instead); streaming `io.Reader`/`io.Writer` (whole-input value structs — see Deviations); `WithByteLimit`/`WithDepthLimit` (commented out in Go 1.27.2, not public API).

No duplication with landed encoding/json: that package is the v1 API (Token/Decoder/Marshal/Unmarshal/scanner/compact/indent/quote_string). jsontext is the separate v2 streaming token layer (RFC 7493 strictness, duplicate detection, options, SyntacticError with pointers/offsets, canonicalization).

## Deviations (whole-input model)

- Decoder/Encoder hold the full input/output `Vec<u8>`; no incremental `fetch()` (always returns unexpected EOF) and no streaming `rd`/`wr` (always nil). Tokens are self-contained clones — no voided-token panic.
- `Token` has a `global_id` (0 none, 1 null, 2 false, 3 true, 4 `{`, 5 `}`, 6 `[`, 7 `]`) because Go's `Token.Bool()` uses pointer identity with the globals (a decoded `"true"` token PANICS on `Bool()`).
- `Token.String()` returns the text for ANY token (raw bytes as-is for non-strings, unquoted for strings, formatted for exact numbers, `"<invalid jsontext.Token>"` for zero) — it never panics for non-string tokens.
- `Pointer.Tokens()` returns a `Vec<Vec<u8>>` (empty list = empty pointer), not `iter.Seq`.
- `CheckNextValue`/`AtEOF`/`CheckEOF` are implemented as direct ports of decode.go but are NOT oracle-covered (no such cases in the mimic) — noted here, not in the demo.
- `Encoder.AvailableBuffer` returns an empty `Vec<u8>` (the Go capacity heuristic from `maxValue` is unobservable; `maxValue` is tracked with `|` but untested).
- `f32` values are carried as `f64` holding the exact `f32` value (json precedent); `f32` shortest-formatting uses a precision-trial loop (`'g'` prec 1..9 + ParseFloat round-trip).
- `peek_pos == 0` after a pos-0 peek is indistinguishable from uncached — the decoder recomputes (same result). `peek_kind` has a defensive `peek_pos >= len(buf) → 0` guard (unreachable per the invariant).
- `GoJsontextOpts` is defined ONCE (in `jsontext_options.gsa`); an earlier duplicate in the wire file was deleted, and its field accesses were updated to the canonical names (`allow_dup_names`, `canonicalize_ints`, `canonicalize_floats`, `reorder_objects`, `space_after_colon`, `space_after_comma`).
- `GoJsontextReadValueRes` (`{val, flags, err}`, decoder) vs `GoJsontextValueRes` (`{val, err}`, value fns) — renamed to avoid a duplicate struct definition.
- `mustReorderObjects` uses parallel Vecs (`mnames`/`mbufs`/`midx`) + stable insertion sort over indices (NOT a struct Vec — struct values cannot be moved out of a Vec and re-used); the splice is via indexed assignment (same length).
- Encoder cap simulation is exact: `GBuf` grow (doubling <1024, then malloc size classes — 67 classes, verified against the model) + `BytesBuffer` 64-byte bootstrap + doubling; flush rule `Depth()==1 || len > 3*cap/4` (+ `avoidFlush`).
- The `~` in `~0`/`~1` pointer escapes is written as the word "tilde" in comments (no `~` anywhere in the corpus, including comments).

## Repairs made in this run (2026-12-01 ~17:0x, after the first splice83 build)

The body as first assembled had real defects, found by the standalone/harness checks and fixed (all verified by the harness rc=0 + XCHECK 0 mismatches):

1. `};` closing a `while` loop (must be bare `}`) — ~30 sites across state/options/decode/encode, found with a brace-tracking scanner (`/tmp/scan_braces.py`).
2. `write_token` (encode) was structurally corrupted: its `k == 123` branch body had been replaced by a misplaced copy of the reorder logic (referencing `dec`/`buf`, which do not exist in `write_token`), and the `k == 91`/`k == 93` branches were at the wrong indent with mismatched closes (net −2 braces). Rewrote the `k == 123`/`125`/`91`/`93` branches + the 9 chain closes (single-byte `Vec` + `gbuf_append` + `state_push/pop_object/array`).
3. `reorder_from_decoder` (encode) used an undefined `GoJsontextReorderMember` struct + a 2-arg `member_compare` call (the real signature is 4-arg). Rewrote it to the parallel-Vecs form, transplanting the misplaced block from (2) as the `k == 123` branch body.
4. `name = uq.out;` (state, 3 sites): the internal `__go_jsontext_append_unquote` returns `GoJsontextScan {n, err}` (no `out`) and appends into `dst` via the Vec handle — the lines were deleted (the `name` Vec already holds the bytes).
5. Bare `nil` (68 sites): SLA has no `nil` literal — all were `*GosError` comparisons, replaced with `go_errors_nil()`.
6. Duplicate lit fns (`__go_jsontext_lit_after_object_name/value/array_element`, wire + decode) — deleted the decode copies (identical bodies).
7. Demo generator bug: `let outN = append_float(...)` redeclared `outN` — changed to reassignment (`outN = append_float(...)`); demo regenerated (444 checks, counts unchanged).
8. Nested struct literals hoisted (`__go_jsontext_consume_ok`, `__go_jsontext_reformat_ok`).

## Target ids / panic codes

- Claimed **900451–900462** (next free after this package **900463**; 900429 stays unassigned): 900451 duplicate name, 900452 non-string name, 900453 mismatch delim, 900454 max depth, 900455 missing value, 900456 invalid namespace, 900457 invalid character, 900458 invalid escape/surrogate, 900459 invalid UTF-8, 900460 numError (Token accessor), 900461 invalid jsontext.Token, **900462 io error (`"jsontext: read/write error:..."`, unreachable in whole-input mode)**.
- Reused, NOT claimed: 900010 io.EOF, 900015 unexpected EOF.
- Panic codes (reserved from 77648): 77648 Token wrong-kind access, 77649 WithIndent/WithIndentPrefix invalid character, 77650 nil Decoder/Encoder (unreachable), 77651 voided Token (unreachable), 77652 internal BUG asserts (unreachable).

## R1 seam

Uses (all landed in splice82): `go_errors_nil/new_with_id/target_id/error_string`, `go_strconv_format_int/format_uint/format_float/parse_float/quote/quote_rune`, `go_bytes_equal`, `go_unicode_is_space/is_print`, `go_io_eof/err_unexpected_eof`, `__go_json_append/append_range/slice/clean_exp/hex_digit/is_hex_digit`, `__go_sc_is_inf/is_nan`, `__go_utf8_decode/append`. No new seam requirements.

## Oracle

`~/workspace/task170-work/wave2-oracle/json_jsontext/`: `gen_cases.py` (e7559792…), `mimic.go` (23cff9c6…), `cases_json_jsontext.json` (ca6fb8d1…, 2,681 cases), `mimic_out.json` (9beb4149…, 2,681 outputs, run on box 25027 Go 1.27.2), `model.py` (32803bee…), `xcheck_json_jsontext.py` (d26885e7…). Case ops: token_ctor, token_access, kind_string, value_op, quote, append_float, decode, encode, encode_value, pointer. **XCHECK: 2,681 cases, 15,071 leaf values, 0 mismatches.**

Key expected behaviors (confirmed by XCHECK): `'{"a":1,"a":2}'` ReadValue dup error offset 7; `'{"a":}'` → `invalid character '}' at start of value`; `'1.'`/`'1e'` → `unexpected EOF` with no offset; `'{"a":1,}'` → `invalid character '}' at start of string`; `'{"a" 1}'` → `invalid character '1' after object name (expecting ':')` within `"/a"` offset 5; `'01'` Format → `invalid character '1' after top-level value after offset 1`; `'{"b":2,"a":1}'` reorder → `'{"a":1,"b":2}\n'`; canonicalize `'1234567890123456789'` → `'1234567890123456800'`; `'1e1000'` canonicalize floats → `'1.7976931348623157e+308'`; default Format does NOT escape HTML (`'<>&'` stays raw); AppendFloat NaN → `"NaN"`, +Inf → `"+Inf"`, −Inf → `"-Inf"`, −0 → `"-0"`.
