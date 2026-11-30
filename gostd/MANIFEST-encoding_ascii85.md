# MANIFEST — encoding/ascii85 (wave-2, splice 78)

Package: encoding/ascii85 (CENSUS-170.md §7 line 294, FIRST package past
the tsgo closure — the closure writable queue is EMPTY (unicode was the
last); census order continues with ascii85, then encoding/asn1).
Prefix go_encoding_ascii85_*. Pure encoding — no base-gap blockers.
Depends on the landed errors/strconv/bytes/io helpers in the base
splice (go_errors_*, go_strconv_format_int, go_bytes_equal, go_io_eof).
Base: splice77_unicode.gsa (233,457 lines, sha256 150a4292d6f661ece72eae1b38af1e1be9974eb938f19f583447c3a3e509bae8).
Splice: splice78_ascii85.gsa, 235,706 lines, sha256 ae329748193ce9f81998d9ec6f26bc7e8116e6ddc30138081f28a0a7fa36c278.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice78_ascii85.gsa." Log check78_fresh.log (2 lines, 259b2f28b7e38352d9eeeb2feecf39b8c5e7c5d06f7fa6fdbcf7a8af40cb9de4). Run started 02:21, finished ~02:31 (~10 min for the 235k-line splice).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED — "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check78_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1 — byte-identical to the unicode installed log; same stale binary, same expected message). Reason: the stale 0.1.8 predates the .gsa frontend registration (landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the old binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Type Check Error: failed to verify types: Undefined call: go_strconv_format_int (error.UndefinedVariable)". Log check78_single.log (3 lines, 5a3c536762962dd8ac5f9d307fd8ac82650599c74870fc9068052797d05e9868). Reconciliation: `go_strconv_format_int(v: i64, base: i64) -> Vec<u8>` IS defined in the splice78 base (line 1201, verified by grep on the box 2026-12-01); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect. (The demo's other cross-package helper, `go_bytes_equal`, is likewise defined in the splice78 base at line 8008, same as splice77.)

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/ascii85_body.gsa | 525 | 36c3b79252a7c42febd8eb27b6d5ac3eebf3a2ff6614d47fb8cd117e5b3467a4 |
| wave2/ascii85_demo.gsa | 1724 | 508fb33ce331c8f316d404fd5ca749a91ca7e4ec09d17dedfd8d48c3405c6695 |
| wave2/ascii85.gsa | 2249 | e1587021fc74cefd51d894213ea3d9b0493e505dbe69ef65d3fd49e64ac75983 |
| wave2/assemble78.py | 20 | 77e517f119878f9ac15849028116243bb66561eb90ebd0bee0613b6cc41bfd41 |
| wave2/build78_ascii85.py | 76 | ba3f4cafa653d8a83671215d70182665ffd1ad651b3e2c19fdc6031162925ac3 |
| wave2/run78_ascii85.sh | 41 | 961a28f8eba31a0e5b4a0ed289dae62cde19c223d70aa9af2cfa15c2a96d23db |
| wave2/splice78_ascii85.json | 21 | 28ad7aea6f7ccf9d653c27e6e622153387b6ef227c9270e847aa922903d9a5aa |

Note: ascii85.gsa is the concatenation of body (525) + demo (1724) = 2249.
Assembled file pulled from the box to local byte-identical (same sha
e1587021...). The splice78 was built on the box from base splice77
(233,457 lines, 150a4292...) + ascii85.gsa (2249 lines, e1587021...);
the json records transforms imports_dropped 0, extern_dropped 0,
ptr_rewritten 0 (no new imports, no externs, no bare `ptr` locals in
this package).

## Counts

- 11 public fns go_encoding_ascii85_* (CorruptInputError, Encode,
  MaxEncodedLen, Decode, NewReader, NewWriter, NewEncoder,
  EncoderWrite, EncoderClose, NewDecoder, DecoderRead).
- 10 internal helpers __go_encoding_ascii85_* in the body
  (encode_raw, decode_raw, clone_u8, cat2, slice, empty_u8,
  filter_space, corrupt, demo_fail, demo_fail_err).
- 6 demo fns go_encoding_ascii85_demo_* + 49 demo lit helpers
  __go_encoding_ascii85_lit_*; 76 ascii85 fns total in splice78
  (11 public + 10 internal + 6 demo + 49 lit, verified by grep).
- 10 structs (GosEncodingAscii85EncodeResult,
  GosEncodingAscii85DecodeResult, GosEncodingAscii85Writer,
  GosEncodingAscii85Reader, GosEncodingAscii85Encoder,
  GosEncodingAscii85EncoderWriteResult,
  GosEncodingAscii85EncoderCloseResult, GosEncodingAscii85Decoder,
  GosEncodingAscii85DecoderReadResult, GosEncodingAscii85DemoResult);
  0 consts (Go's ascii85 has no exported consts).
- Demos 6, **239 checks**: encode 24, maxlen 16, decode 56,
  corrupt 48, encoder 21, decoder 74. Fail sites 240 (239 checks +
  1 definition). Demo inputs are the model outputs (first-principles
  Python, XCHECK 0 mismatches vs real Go 1.27.2) — see below; the
  streaming demos (encoder/decoder) run the live model Encoder/
  Decoder for their expected values.

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/encoding/ascii85/)

| file | lines | sha256 |
|---|---|---|
| ascii85.go | 307 | 59f9d6933aec45b8c7ed5bbe760c15c2f340ae6802a799788e24159fb8ecb342 |
| ascii85_test.go | 211 | c942690d26a7e70ab00c5c12c7fc1edcf37cf5e99932be95055e2eab1844f994 |

The oracle copies live in wave2-oracle/ascii85/ (local + box,
sha-verified identical — the box copies were mirrored from the Go
source tree itself, same shas).

## Python model + mimic + XCHECK

- gen_cases_ascii85.py (217 lines, 0a7e2120...) +
  cases_ascii85.json (6349d82d..., 195,936 bytes): **258 cases**
  (seed 20261130). Op breakdown: encode 48, maxlen 16, decode 160,
  encoder 16, decoder 18. Encode inputs: empty, 1–9 zero bytes,
  "Man ", the 337-byte BigText, bytes(range(256)). Decode inputs:
  the BigText encoding (plain + whitespace-padded), "z"/"zz",
  "!!!!"/"!" partial groups, short caps (0/4/8), corrupt inputs
  (see below). Encoder/decoder scenarios: single/multi-chunk writes,
  empty writes, trailing "AB", 256-byte range, read sizes
  0/1/2/4/10/4096, 2048 spaces + "z", corrupt "!!!!!v", empty input.
- model_ascii85.py (259 lines, 131f2b99...) + model_out.json
  (76b9ce9c..., 160,724 bytes): **MODEL-ALL-OK, 258 cases, 14,523
  values** (scalar = 1 value, list element = 1 value per value key).
  Pure-Python transliteration of ascii85.go (encode_raw/decode_raw
  + Encoder/Decoder state machines, incl. the exact loop-top
  `len(dst)-ndst < 4` early return, the 816-byte interior chunk, the
  1024-len(buf) decoder read bound, and the flush-iff-readErr rule).
- mimic_ascii85.go (144 lines, 583b98d2...) + mimic_out.json
  (2837c3e8..., 239,325 bytes): **MIMIC-ALL-OK, 258 cases** (real
  Go 1.27.2 on the box; ops mirror the model exactly, incl. the
  streaming Encoder/Decoder and the CorruptInputError messages).
- xcheck_ascii85.py (32 lines, f01c0b7f...): **XCHECK-ALL-OK,
  258 cases, 0 mismatches** (compares values dict + err string
  case by case; exit 0 only on zero mismatches).
- Determinism verified first-hand: model re-run reproduces
  model_out.json byte-identically (76b9ce9c...); mimic re-run on the
  box reproduces mimic_out.json byte-identically (2837c3e8...);
  XCHECK re-run after the fix iterations: "cases: 258 mismatches: 0
  / XCHECK: ALL-OK".
- Transfer note: cases/model files were transferred to the box in
  50 KB chunks with per-part sha verification (scp/sftp broken on
  25027); final box copies sha-verified identical.

## Panics / target ids

- Panics: NONE live (reserved from 77648). Go's ascii85 has one
  panic surface (Encoder flush past a full dst — see Deviations);
  the corpus does not panic there, and no other Go panic is
  reachable from the ported API.
- Target ids: NONE live. CorruptInputError is positional and
  carries NO target id (base64 precedent — the position is part of
  the value; message built via go_strconv_format_int). 900429 stays
  unassigned. Next target id: 900451. Next panics: still from
  77648. Reused, NOT claimed: 900010 io.EOF (the decoder's EOF
  signal, defined by the landed io package).
- 23243: REAL — encode→decode + stream round-trips are the
  executed test (model + mimic executed on every case; the demos
  assert the same round-trips against XCHECK-verified expected
  values).

## Deviations from Go (all deliberate, corpus-side)

- Encode returns a fresh Vec<u8> wrapped in EncodeResult {encoded,
  n} (Go writes into a caller-supplied dst; encoding/binary
  precedent — the corpus has no caller-owned dst buffers).
- Decode takes a dst CAPACITY (i64) instead of a dst buffer; the
  loop-top `len(dst)-ndst < 4` early return is modeled exactly, and
  ndst/nsrc stop at the last complete group when flush=false.
- CorruptInputError is positional, plain GosError with NO target id
  (base64 precedent); message "illegal ascii85 data at input byte N"
  built via go_strconv_format_int.
- Streaming NewEncoder/NewDecoder ARE ported as value structs
  threaded through result structs (encoding/binary precedent — NOT
  base64's 77414 admission); encoder interior chunk 816 =
  1024/5*4; decoder reads up to 1024-len(buf) bytes per iteration,
  flush iff readErr set, whitespace compaction when Decode yields
  nothing.
- Write after Close succeeds (Go's code does not flag it — the doc
  claim is not enforced, verified by the oracle).
- Flush past a full dst: Go PANICS, corpus appends and returns the
  flush bytes (documented deviation, NOT cased — flush cases use
  ample capacity).
- MaxEncodedLen domain n >= 0 (Go's formula (n+3)/4*5 is ported
  exactly on that domain).
- NOT ported: nothing else. Encode/MaxEncodedLen/Decode/
  CorruptInputError/NewEncoder/Encoder.Write/Encoder.Close/
  NewDecoder/Decoder.Read/NewReader/NewWriter are all ported; the
  Reader/Writer are thin wrappers over Decoder/Encoder (as in Go).

## Fix iterations

- Body generator (gen_body_ascii85.py, 551 lines, 5d787a26...):
  2 fixes, all generator-side, none in the model or the Go data.
  Pre-first-check (1): encoder_write hoists `len(rest)` to rest_len
  before a call that moves rest. Post-first-check (1): the fresh
  gosla check failed with LoopConditionalConsume — decoder Read
  moved the pre-loop `read_err` binding into `err` by assignment
  inside the loop body; fixed by returning read_err directly in the
  result struct literal (struct-field use of a *GosError is Copy,
  probe78 (f) pattern). Body regenerated 526 → 525 lines
  (36c3b792...); the next fresh check passed that error. No
  corpus-side workaround was needed; the defect was in the
  generator, not the compiler.
- Demo generator (gen_demo_ascii85.py, 314 lines, 9f549569...):
  3 fixes, all post-first-check, found when the fresh check failed
  with "checkExpr failed at call go_encoding_ascii85_encode with 1
  args (error.TypeMismatch)": (1) lit() returned the bare helper
  NAME without `()` — every lit use passed a fn value instead of a
  Vec<u8>; fixed by returning name + "()"; (2) `__go_b_eq` was
  undefined — replaced with the base-defined `go_bytes_equal`
  (splice78 line 8008); (3) the encode demo redeclared `let r` 12
  times in one scope (shadowing) — prefixed r0..r11. Demo
  regenerated (1724 lines, 508fb33c...), check count unchanged
  (239). The TypeMismatch was the known trap (a fn returning a
  struct where the caller expects Vec<u8> surfaces at the outermost
  call) — here the arg was a fn value, not a Vec<u8>.
- Model/mimic: 0 fixes — XCHECK 0 mismatches on the first run.
- Probes (rc=0 in the fresh env on the box): probe78.gsa (118
  lines, 61234a1c...) — (a) hoist-fields rebuild, (b) two Vec fields
  of the same struct local in one literal, (c) u64 ascii85 math
  (v%85, v/85, byte(v>>24)), (d) field borrow &enc.buf, (e) if/else
  chain + while + continue, (f) *GosError is Copy (same err local
  used twice in one struct literal). Log probe78.log (295 bytes,
  4ca37500...). First probe run failed rc=1 "Undefined call:
  go_errors_nil" — the standalone probe lacks errors.sla; fixed
  with a probe-local stub (the real splice uses errors.sla's ptr
  version).
- run78 note: the SSH session dropped twice mid-fresh-check (run 1
  ~230 s, run 2 ~273 s, "Connection closed by remote host"); the
  box-side script survived both times; re-polled, never blind
  re-ran. Run 1 fresh check failed LoopConditionalConsume (read_err);
  run 2 failed TypeMismatch at encode (demo); run 3 fresh check
  rc=0 PASS (log check78_fresh.log 259b2f28..., run78 out
  4c678f88...).

## Go semantics verified from box source (for the record)

- Encode: 4-byte groups → 5 base-85 chars (most-significant digit
  first); an all-zero group encodes as the single char 'z'; a
  trailing partial group of k bytes (1..3) is zero-padded to 4 and
  emits k+1 chars. MaxEncodedLen(n) = (n+3)/4*5.
- Decode: ASCII whitespace is skipped before grouping; 'z' expands
  to 4 zero bytes only at a group boundary; a partial final group
  of 2–4 chars is padded with 'u' (84) and yields len-1 bytes;
  flush=false stops at the last complete group (ndst/nsrc report
  the stop point); any other invalid byte (incl. '~', control
  bytes, 0x80+, 'v' at a group start) yields CorruptInputError at
  that input byte position. CorruptInputError.Error() is "illegal
  ascii85 data at input byte N".
- Encoder: buffers until 4 bytes are available; Write consumes
  input in multiples of 4 (interior chunk 816 = 1024/5*4); Close
  flushes the remainder (1–3 bytes → 2–4 chars) plus any buffered
  full groups; Write after Close succeeds (verified by the oracle —
  Go's code does not flag it).
- Decoder: Read(p_len) returns up to p_len decoded bytes; reads the
  underlying reader in chunks of up to 1024-len(buf) bytes; flush
  is set only when the underlying read returned an error (incl.
  EOF); a CorruptInputError is sticky (kept in dec.err/read_err and
  returned on later reads); EOF is reported only after all buffered
  data has been drained.
