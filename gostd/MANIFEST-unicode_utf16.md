# MANIFEST — unicode/utf16 (wave-2, splice 72)

Package: unicode/utf16 (CENSUS-170.md, tsgo-closure queue 4, prefix go_unicode_utf16_*).
Base: splice71_encoding_binary.sla (205,526 lines, sha256 9b76bee087e03f6e462b9d2b6da1c9fe7a28198948fd614eaf8b440e71b4d185).
Splice: splice72_unicode_utf16.sla, 206,629 lines, sha256 03ae87412b6050a28157c829b36c138195622e00cf609f9440ebecdf1fb08a5f.
Fresh check (603232ac plugin): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice72_unicode_utf16.sla." Log check72_fresh.log (1 line, c7ea005a61a56e1e88ac137eaf79550abadbcf66e1d8f40f149c17bdddecf020).
Installed control (0.1.8): rc=1, EXPECTED — known 1009 raw ("UseAfterMove: identifier `raw` was already consumed"). Log check72_installed.log (1 line, 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2, byte-identical to every previous batch).
Single-file check: rc=1, EXPECTED R1 seam — "Undefined call: go_errors_nil". Log check72_single.log (1 line, e45e4c246273b5bf018dcb0a6f9e33b0117a62cf86533199b087e05ccdb0f203). Reconciliation: `go_errors_nil() -> *GosError` IS defined in the splice72 base (line 66, verified by grep on the box 2026-11-30); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/unicode_utf16.sla | 1103 | 47f1b1bd34cea1b7ad93f0d6909106a2dca5993b61c9feab1ded701ab691bc63 |
| wave2/unicode_utf16_body.sla | 198 | 7e5fa25fdd92e12e52c538b7b0bfc7ce4673a3f9ffc732427cab03204c6cf460 |
| wave2/unicode_utf16_demo.sla | 443 | 66a4cac464f76c82e1ab247b83180bf31d4b6cb3b12b4d1db314abdceb8dd285 |
| wave2/unicode_utf16_tables.sla | 462 | 249b53b8358cc6efbeb63dbcf067a0a642d67834360c5e15d7fb4dde0dc86b71 |
| wave2/assemble72.py | 31 | b43fa316f99f170f4611fb268ad3aa9c88e5c21ce20fbefe102f7f2ddbb5033c |
| wave2/build72_unicode_utf16.py | 77 | 3e8df8db8ed0fafc0d6b43a6750dabfa54913abd6763930854bc9121a0364f72 |
| wave2/run72_unicode_utf16.sh | 36 | 2628aac85161d58c67123d14bfeb6d5984580ed06abd7eeaad8fa5e61600552b |
| wave2/splice72_unicode_utf16.json | 21 | 25e7d9c7e14f8bfb8ac340ef2ff3734f7ecf9055fd224887d4c6366688c6baa3 |

Note: tables 462 lines is 1 empty vec lit + 9 enc_in + 9 enc_out + 9 enc_rt
+ 9 append-builder fns + 9 dec_in + 9 dec_out literal fns, from
wave2-oracle/unicode_utf16/gen_unicode_utf16.py (177 lines,
5da5927af4d432517bdb2dd1db70688fc2cc7e4593964b3ee185bc4799248b08);
demo 443 lines is 6 demos (123 checks total, n = 16/12/45/14/18/18,
counted by script against fail-site counts). Assembled file reproduced
locally byte-identical to the box build (same sha 47f1b1bd...).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/unicode/utf16/)

| file | lines | sha256 |
|---|---|---|
| utf16.go | 144 | 6b8b3037015f41351d4a323513b57b8ac90caa69f69be31eaf02ca2a4632d0cd |
| utf16_test.go | 273 | 92b0a97f88bf05cdedf96b32aa2cc9d46a191c01303056c995ebd692aa8736d0 |

Go's unicode/utf16 is a single 144-line file: IsSurrogate, DecodeRune,
EncodeRune, RuneLen, Encode, AppendRune, Decode (+ unexported decode).
The oracle files were sha-verified against the box Go tree (backup entry
31.59.138.83). Local copies in wave2-oracle/unicode_utf16/ (utf16.go,
utf16_test.go).

## Python model

unicode_utf16_model.py (70 lines, 52fc2dee5564a91587513daa188857359ad3f1b7e142ff0af34d857c2584ad0a)
+ utf16_ref.py (163 lines, 54e39a0a9446d41fd4c58870286814b006b40252298fc04b7c179c196b800870):
**MODEL-ALL-OK, 104 keys, 0 failures** — first-principles model of the
whole package (is_surrogate/decode_rune/encode_rune/encode_rune_rt/
rune_len/encode/append_rune/decode/roundtrip). Every Go-test vector in
utf16_test.go is asserted against the model (encode.bmp_surrogates,
decode.pairs, encode_rune, decode_rune, rune_len, is_surrogate all
match verbatim).

Two precedence traps were caught by the model before any .sla was
written (both documented in utf16_ref.py and mirrored with full
parenthesization in the corpus):
- EncodeRune: Go's `surr1 + (r>>10)&0x3ff` parses as
  `surr1 + ((r>>10)&0x3ff)` (Go's & binds tighter than +); a naive
  Python transcription gives `(surr1 + (r>>10)) & 0x3ff` and is WRONG
  (first model run produced [65535, 0, 0, ...] for bmp_surrogates).
- DecodeRune: Go's `(r1-surr1)<<10 | (r2-surr2) + surrSelf` parses as
  `(((r1-surr1)<<10) | (r2-surr2)) + surrSelf` (| and + share Go
  precedence and associate left-to-right); a naive Python transcription
  gives `((r1-surr1)<<10) | ((r2-surr2)+surrSelf)` and is WRONG for the
  max pair (0xFFFFF instead of 0x10FFFF; caught by the decode.pairs
  assertion).

## Go mimic

mimic/gounicodeutf16-mimic_test.go (135 lines, fd4e94f88f64ba91aa3ddb3ba31fe65b45de2ac17997ad774a6dab56772a61b9):
**go test PASS** on the box (GO111MODULE=off, Go 1.27.2), 104 keys,
mimic json e2a9366559f31fdd3b1811427b5b1d45b435728b5178f94b9db744f188cfb6bb
(4,753 bytes). **XCHECK-ALL-OK, 104 keys** (0 model-only, 0 mimic-only,
0 mismatches) — xcheck.py (42 lines, 91551a8f5a3afc9945c99823f576f7b29053689142a6f81e4f08b2b726efddf2).

## Counts

Fns (72): 13 public go_unicode_utf16_* (7 API: is_surrogate,
decode_rune, encode_rune, rune_len, encode, append_rune, decode; 6
demos) + 4 private helpers (__go_unicode_utf16_decode_into,
__go_unicode_utf16_clone_i64, __go_unicode_utf16_vec_eq,
__go_unicode_utf16_demo_fail) + 55 tables literal/builder fns.
Demos (6): demo_is_surrogate (16 checks), demo_decode_rune (12),
demo_encode_rune (45 = 15 pairs x (r1 + r2 + round-trip)),
demo_rune_len (14), demo_encode (18 = 9 encode + 9 append),
demo_decode (18 = 9 decode + 9 encode->decode round-trips) — 123 checks
total.
Structs (2): GosUnicodeUtf16RunePair, GosUnicodeUtf16DemoResult.
Consts (6): SURR1 55296 (0xD800), SURR2 56320 (0xDC00), SURR3 57344
(0xE000), SURR_SELF 65536 (0x10000), REPLACEMENT_CHAR 65533 (0xFFFD),
MAX_RUNE 1114111 (0x10FFFF).

## Codes claimed (corpus-wide free checks 2026-11-30)

Panics LIVE: none. Reserved: 77644–77647 (path/filepath reserved them
and io/fs + encoding/binary reserved them too without claiming — still
free to claim from 77644; this batch claims none live either). Target
ids LIVE: none — the package is TOTAL (every input maps to a defined
output; invalid surrogates and out-of-range runes become U+FFFD), so
there is no error surface to stamp. Reserved: 900422+. No ids reused.

## Deviations (none vs Go semantics)

- SLA has no u16/u32 types (the encoding/binary precedent): Go rune
  rides as i64, Go uint16 rides as i64 masked to 0..0xFFFF on
  construction; []rune / []uint16 ride as Vec<i64>. All values are
  non-negative except the RuneLen -1 sentinel and negative-rune
  inputs, so i64 arithmetic matches Go exactly (verified by
  model/mimic/XCHECK on all 104 keys).
- 23243 round-trip coverage is REAL: Encode->Decode round-trips run in
  the model (roundtrip.* keys), the Go mimic, and demo 6 in the corpus
  (decode(encode(s)) asserted for every encode case) plus
  decode_rune(encode_rune(r)) in demo 3 for every encode_rune case.
  There is no marshal/write surface in this package (surrogate
  encode/decode only), so no further 23243 surface exists.

## Fix iterations (0)

First try, 0 fix iterations: fresh rc=0 PASS on the first splice72
build. (The two precedence traps above were caught in the Python
model stage, before any .sla was written — they never reached the
checker.)
