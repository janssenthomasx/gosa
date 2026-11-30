# MANIFEST — encoding/asn1 (wave-2, splice 79)

Package: encoding/asn1 (CENSUS-170.md §7 line 295, second package past
the tsgo closure — the closure writable queue is EMPTY (unicode was the
last); census order continues with ascii85, then encoding/asn1, then
encoding/base32). Prefix go_encoding_asn1_*. Pure DER encode/decode —
no base-gap blockers. Depends on the landed errors/math-big/unicode/
unicode-utf16/strconv/bytes helpers in the base splice (go_errors_*,
go_math_big_int_*, go_unicode_utf16_*, go_strconv_format_int,
go_bytes_equal).
Base: splice78_ascii85.gsa (235,706 lines, sha256 ae329748193ce9f81998d9ec6f26bc7e8116e6ddc30138081f28a0a7fa36c278).
Splice: splice79_asn1.gsa, 244,977 lines, sha256 55573000bae49d5b8ec460e76db387b46a98b56b842d224aba4dc3f76700a871.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice79_asn1.gsa." Log check79_fresh.log (2 lines, c9310f04cf749a1f88178f8233e8115f296b7282f673dc7525684f94b81dbf8a). Run finished 2026-12-01 ~07:31 CST (~12 min for the 245k-line splice).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED — "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check79_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1 — byte-identical to the ascii85 and unicode installed logs; same stale binary, same expected message). Reason: the stale 0.1.8 predates the .gsa frontend registration (landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the old binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Syntax Error: failed to parse asn1.gsa:4516:55: error.SyntaxError ... 4516 | let __go_encoding_asn1_nest_0 = GosMathBigInt { neg: false, abs: Vec::new() }; ... found '{', expected semicolon". Log check79_single.log (9 lines, 8e03db23bd8cfba15839a0dda2e7b3ce05c504f4a06761eec6fb001528eb92f3). Reconciliation: `struct GosMathBigInt` IS defined in the splice79 base (line 206721, from math_big.gsa, verified by grep on the box 2026-12-01); the single-file check has no access to sibling-defined types, so the parser cannot parse a struct literal for an undefined type — the stop is the R1 seam, not a defect. All other cross-package refs are likewise defined in the splice79 base: GosError (line 48), go_math_big_int_string (209855), go_unicode_utf16_decode (205666), go_strconv_format_int (1201), go_bytes_equal (8008). The fresh splice check (rc=0) is the authoritative result.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/asn1_body.gsa | 7085 | 3a558b9d154c591b3c768ec73521ac0901020564168dd317d3e5fe0530caf50e |
| wave2/asn1_demo.gsa | 2186 | 2c611c68cda506967c9fbf90ddacab3b681beaba732b4dc0e30432961db68882 |
| wave2/asn1.gsa | 9271 | 9cb6342166331fa433497bf0bca781a9f5b160a75d65edcb168ee06b9dc9feb7 |
| wave2/assemble79.py | 20 | f0fb5d8fde10d88ae0389058e61f59e5d9e76e2a070da86d3084cbfd1f0ea0a3 |
| wave2/build79_asn1.py | 76 | 820eaae55ed12797f4b9f3addffbad37a14632529d15a33af455a9e5f4791e66 |
| wave2/run79_asn1.sh | 41 | b62d7df6c151d197277ebc19ab1e308d6be79c0b1ebadc9844858fe0da64684d |
| wave2/splice79_asn1.json | 21 | 5989979a56e4963937ab48ee1a72a62d9e5cefed943f9a76071a548aab56f739 |

Note: asn1.gsa is the concatenation of body (7085) + demo (2186) = 9271.
Assembled file pulled from the box to local byte-identical (same sha
9cb63421...). The splice79 was built on the box from base splice78
(235,706 lines, ae329748...) + asn1.gsa (9271 lines, 9cb63421...);
the json records transforms imports_dropped 0, extern_dropped 0,
ptr_rewritten 0 (no new imports, no externs, no bare `ptr` locals in
this package).
Check logs (box wave2/): check79_fresh.log (2 lines, c9310f04...),
check79_installed.log (1 line, 23541ded...), check79_single.log
(9 lines, 8e03db23...), run79_asn1.out (40 lines, b3ee3642...).

## Counts

- 72 public fns go_encoding_asn1_* — parse_tag_and_length,
  parse_base128_int, parse_bool, parse_int64, parse_int32,
  parse_bigint, parse_bitstring, parse_oid, parse_enum, parse_string,
  parse_time, parse_generalized_time, bitstring_at,
  bitstring_right_align, oid_equal, oid_string, marshal_bool,
  marshal_int, marshal_int32, marshal_bigint, marshal_bytes,
  marshal_string, marshal_string_with_type, marshal_oid,
  marshal_bitstring, marshal_enum, marshal_null, marshal_flag,
  marshal_raw, marshal_seq, marshal_set, marshal_time,
  marshal_time_generalized, marshal_string_slice, marshal_struct_s1
  ..s6, marshal_struct_params_s1..s6, unmarshal_bool, unmarshal_int,
  unmarshal_int32, unmarshal_bigint, unmarshal_bytes, unmarshal_string,
  unmarshal_oid, unmarshal_bitstring, unmarshal_enum, unmarshal_time,
  unmarshal_raw, unmarshal_any, unmarshal_seq_raw,
  unmarshal_string_slice, unmarshal_struct_s1..s6,
  unmarshal_struct_params_s1..s6.
- 213 internal helpers __go_encoding_asn1_* in the body (parse/make
  field machinery, time engine, DER primitives, string validators,
  error builders, byte helpers, struct field parsers/marshalers).
- 6 demo fns go_encoding_asn1_demo_* + 111 demo lit helpers
  __go_encoding_asn1_lit_* + 1 demo_fail helper; 403 fns total in
  asn1.gsa (72 public + 213 internal + 6 demo + 111 lit + 1 demo_fail,
  verified by grep).
- 48 structs (GosEncodingAsn1Time, GosEncodingAsn1RawValue,
  GosEncodingAsn1BitString, GosEncodingAsn1Any, GosEncodingAsn1Params,
  GosEncodingAsn1S1..S6, ~30 result structs, GosEncodingAsn1TagResult,
  GosEncodingAsn1DemoResult, and helpers); 58 consts (class/tag codes,
  field-kind codes, any-kind codes, time layout codes).
- Demos 6, **361 checks**: marshal 74, unmarshal 99, parse 91,
  struct 49, params 24, errors 24. Fail sites 362 (361 checks +
  1 definition). Demo inputs are the model outputs (pure-Python
  transliteration of Go 1.27.2, XCHECK 0 mismatches vs real Go) —
  see below; the struct/params demos are ROUND-TRIPS (marshal, check
  DER vs model, then unmarshal the corpus output and check fields)
  because unmarshal_struct S3/S5 have no success cases (see
  deviations).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/encoding/asn1/)

- gen_cases_asn1.py (654 lines, e645ead2...), cases_asn1.json
  (7829 lines, afa82fc9...), model_asn1.py (1421 lines, abc91c2f...),
  mimic_asn1_test.go (644 lines, 78bfaf1c...), xcheck_asn1.py
  (49 lines, 9f33d83b...). All under wave2-oracle/asn1/ (local +
  box mirror).
- Cases 618, model 2,921 values, **XCHECK 0 mismatches** (ALL-OK).
  188 error cases. Ops: parse_time 72, parse_string 47,
  unmarshal_struct 25, marshal_string 24, marshal_struct 24,
  marshal_struct_params 24, taglen 22, marshal_int 19, marshal_time
  17, unmarshal_int 16, parse_int64 15, parse_int32 15,
  parse_bigint 15, unmarshal_string 15, base128 14, parse_oid 14,
  parse_bitstring 13, marshal_bigint 13, marshal_oid 13,
  unmarshal_any 13, parse_enum 12, marshal_bitstring 12,
  bitstring_at 11, unmarshal_time 11, bitstring_right_align 9,
  unmarshal_bigint 9, marshal_int32 8, unmarshal_enum 8,
  parse_bool 7, oid_string 7, marshal_enum 7, unmarshal_oid 7,
  unmarshal_bitstring 7, unmarshal_struct_params 7, oid_equal 6,
  marshal_raw 6, unmarshal_bool 6, unmarshal_raw 6, marshal_bytes 5,
  marshal_seq 5, marshal_set 5, unmarshal_int32 5,
  unmarshal_seq_raw 5, marshal_string_slice 4, unmarshal_bytes 4,
  unmarshal_string_slice 4, marshal_bool 2, marshal_flag 2,
  marshal_null 1.
- Struct shapes (fixed, known to model+mimic+corpus): S1 {A int,
  B string}; S2 {A int `optional,default:7`, B []byte, C bool};
  S3 {A string `ia5`, B int `tag:3`, C time.Time `generalized`};
  S4 {A int `explicit,tag:0`, B string `optional,printable`};
  S5 {A []int `set`, B Enumerated}; S6 {A RawValue, B int}. Params
  variants: "set", "explicit,tag:2", "tag:5", "application,tag:1".
- Model is a pure-Python transliteration of Go 1.27.2 asn1.go /
  marshal.go / common.go; the mimic is a Go internal test calling the
  unexported parsers directly plus Marshal/Unmarshal/
  MarshalWithParams/UnmarshalWithParams. Case 196 (parse_time
  "-100102030410Z") was resolved by reading Go's time/format.go and
  rewriting the model's time parser (stdYear "06" takes a 2-char
  window through atoi, sign allowed; range errors return immediately
  after that element; the day is validated only at the end; zone
  hour>24 / minute>60 errors; L2 still consumes a ".<digits>"
  fraction after seconds).
- Determinism verified: model re-run byte-identical (model_out.json
  5e7c7fa2...), mimic re-run byte-identical (mimic_out.json
  dd8b57f4...), XCHECK re-run 618 cases 0 mismatches
  (xcheck_asn1.log 95c29b71...). The mimic test file is placed
  temporarily at /usr/local/go/src/encoding/asn1/mimic_asn1_test.go,
  run with `go test -run TestMimicAsn1 -count=1 encoding/asn1` with
  env ASN1_CASES/ASN1_OUT, then removed (the directory contains only
  the original 5 Go files afterwards).
- 23243: the marshal/round-trip surface is REAL (executed) — via the
  model+mimic XCHECK (618 cases, 2,921 values, 0 mismatches, executed
  against real Go 1.27.2); demos are type-checked by gosla check, not
  executed (established pattern: `sa test` broken env-wide, `sa run`
  fails InvalidAddress).

## Design (Option B, settled)

- Per-type public fns, hand-written per-shape marshal/unmarshal (no
  generic reflection). Errors as plain *GosError with exact Go
  messages via go_errors_new — NO target ids for asn1 errors (the
  message is the identity, ascii85 CorruptInputError precedent).
  Panics from 77648, target ids from 900451 (900429 stays unassigned).
- BigInt via landed math/big fns (set_bytes for magnitude + neg flag;
  set_string/string for decimal). Time as GosEncodingAsn1Time struct;
  UTF-8 validation hand-written byte-level; BMPString via landed
  unicode/utf16 decode (with pre-validation, since
  go_unicode_utf16_decode maps lone surrogates to U+FFFD).
- Internal parse fns take `der: &Vec<u8>`; public unmarshal fns take
  `der: Vec<u8>` by value and pass `&der`. Per-kind parse fns return
  RestResult {value, rest, err}; struct/sequence parsers compute the
  next offset as len(inner) - len(rest). The field head computes the
  @off in "tags don't match" itself, so threading rest is exact.

## Deviations from Go (deliberate, recorded)

- parse_any has NO bigint fallback: Go's interface case calls
  parseInt64 and returns its error directly; the model's `syn("integer
  too large")` comparison is dead code because parseInt64's "integer
  too large" is a STRUCT error. ANY_BIGINT kind constant exists but is
  unreachable via parse_any.
- marshal_flag: both True and False marshal to `01 00` (Go's
  MarshalWithParams of a flag-typed bool emits the zero-length
  boolean `01 00` regardless of value; verified against the mimic).
- marshal_string_with_type with tag 30 (BMPString): emits tag 30 +
  raw UTF-8 bytes — Go's makeBody string case handles only
  IA5/Printable/Numeric and defaults to UTF8String for the body while
  makeField sets the explicit tag; verified from marshal.go.
- unmarshal_struct S3 and S5 have 0 success cases (all 3 each are
  errors — the case generator built the S3 B field (`tag:3`) as a
  universal multi-byte tag 131 instead of context-specific 0x83, so
  model and Go agree it's a "tags don't match" error; XCHECK still
  0 mismatches). unmarshal_struct_params has no ok cases for S3/S5
  and no cases at all for S4/S6. Demos 4/5 use round-trips instead.
- unmarshal_string has no params variant exercised (0 cases);
  unmarshal_string_params is NOT provided as a public fn.
- marshal_string kinds exercised: auto 8, ia5 4, printable 5,
  numeric 3, utf8 4; no bmp/teletex/videotex/visible/general/
  universal/graphic kind exercised.
- Errors are plain messages (no target ids); the message is the
  identity. No new target ids or panics allocated for asn1.

## Fix iterations (fresh-check runs on the box)

- Run 1 (~06:0x): SyntaxError at splice79:242152 (`let br:
  GosEncodingAsn1BytesResult;` — a type-annotated `let` WITHOUT an
  initializer is a SyntaxError) + single-file SyntaxError at
  asn1.gsa:4516 (nested struct literal). Fixed: 19 nested struct
  literals in the body hoisted into `let __go_encoding_asn1_nest_N`
  lets, `br` initialized with a dummy BytesResult, 2 nested literals
  in the demo hoisted into `rt_s3tm` / `rt_s6rv` lets.
  NEW WRITER RULE: a struct literal may NOT be nested inside another
  struct literal's field — hoist the inner literal into a `let` first.
  A type-annotated `let` without an initializer is a SyntaxError —
  always initialize.
- Run 2 (~06:1x): Type Check Error `Undefined call:
  __go_encoding_asn1_oid_equal` — the duplicate-removal incident: the
  first body generation defined oid_equal/oid_string/bitstring_at/
  bitstring_right_align twice (leaf helpers in Part E2 + Result
  wrappers in Part H); a brace-depth-limited regex removed the WRONG
  copy for oid_equal/bitstring_at (the leaf helpers, whose bodies have
  1-level nesting) while removing the Part H copy for oid_string/
  bitstring_right_align (leaf bodies have 2-level nesting). Fixed by
  restoring the two leaf helpers and removing the Part H versions by
  exact-text match. The demo expects the leaf signatures (raw
  returns), so the leaf set is correct. LESSON: never use a
  brace-depth-limited regex to remove a fn — match exact text, and
  verify with a duplicate-count check afterwards.
- Run 3 (~06:2x): Type Check Error `checkExpr failed at call
  go_encoding_asn1_oid_equal with 2 args (error.TypeMismatch)` — the
  demo passed a bare `Vec<i64>` lit where `&Vec<i64>` was expected
  (5 call sites: vc_oid ×2, parse_oid ×2, S5 struct check ×1). The
  demo-3 oid_equal cases already bound both lits to locals and were
  fine. Fixed by changing the leaf `go_encoding_asn1_oid_equal` to
  take its args BY VALUE (matching `go_bytes_equal`, which takes
  `Vec<u8>` by value at splice78 line 8008) and dropping the `&` at
  the demo call sites; the S5 check was moved after the `sv.b` check
  so the moved-out `sv.a` is the last use of `sv`.
- Run 4 (~06:4x): Type Check Error `checkExpr failed at call
  go_encoding_asn1_bitstring_at with 2 args (error.TypeMismatch)` —
  the demo passed a struct literal where `&GosEncodingAsn1BitString`
  was expected (the compiler does not auto-borrow a struct literal
  into a reference). Fixed by changing both `bitstring_at` and
  `bitstring_right_align` to take the BitString BY VALUE (no body
  callers; only the demo). NEW WRITER RULE: a fn taking `&Struct`
  does NOT accept a struct literal — take the struct by value, or
  bind it to a local first.
- Run 5 (~07:1x–07:31): Type Check Error `UndefinedVariable:
  identifier rt_s1uvv is not defined in this scope` — in
  roundtrip_struct, `struct_value_checks` appends `v` to its argument
  itself (`%sv`), so passing `p + "uv"` produced `rt_s1uvv`; the
  value var is `<p>uv` = `<p>u` + `v`. Fixed by passing `p + "u"`.
  NEW WRITER RULE: when a helper appends a suffix to its argument,
  pass the prefix WITHOUT that suffix (double-counting is silent
  until the type checker reports the undefined name).
- Run 6 (~07:2x–07:31): **fresh rc=0 PASS.**

## Push checklist (for the parent)

- Base: gosa main 8607a7c6 (encoding/ascii85). STAGING 137 entries.
- Landing files (3): gostd/encoding_asn1.gsa (9271 lines,
  9cb63421...), gostd/MANIFEST-encoding_asn1.md (this file),
  gostd/STAGING-SHA256-MANIFEST.md (137 → 139 entries; the two new
  entry lines go after file line 117, i.e. after the ascii85 entries;
  trailer updated with the new total).
- Push via the Git Data API with a fresh-written script (never
  derived by sed from a prior batch's script); author/committer
  "Hwa Boehm" <111935024+layola13@users.noreply.github.com>; verify
  the base head 8607a7c6 by ls-remote first; read-back verify with
  ?recursive=1 after the push.
- After landing: next census package is encoding/base32; 33 writable
  remain after asn1 (103 − 1 = 102 total remaining: 33 writable +
  69 base gaps).
