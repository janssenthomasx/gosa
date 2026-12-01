# MANIFEST — encoding/base32 (wave-2, splice 80)

Package: encoding/base32 (CENSUS-170.md §7 line 296, third package past
the tsgo closure — the closure writable queue is EMPTY (unicode was the
last); census order continues with ascii85, encoding/asn1, then
encoding/base32, then encoding/csv). Prefix go_encoding_base32_*. Pure
encoding — no base-gap blockers. Depends on the landed errors/strconv/
io/bytes helpers in the base splice (go_errors_*, go_strconv_format_int,
go_io_eof, go_io_err_unexpected_eof, go_bytes_equal).
Base: splice79_asn1.gsa (244,977 lines, sha256 55573000bae49d5b8ec460e76db387b46a98b56b842d224aba4dc3f76700a871).
Splice: splice80_base32.gsa, 256,800 lines, sha256 0e4d31ef050f42a201e6c7a8df2f74f4518af24bdb6113449eaee801e7e0251e.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice80_base32.gsa." Log check80_fresh.log (2 lines, 8242d60312414b111d1f01be088dc5add363ffc447c903c48bced6eed86db694). Run finished 2026-12-01 ~09:33 CST (~14 min for the 257k-line splice; the two earlier runs failed rc=1 on UseAfterMove and were fixed — see below).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED — "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check80_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1 — byte-identical to the ascii85 and asn1 installed logs; same stale binary, same expected message). Reason: the stale 0.1.8 predates the .gsa frontend registration (landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the old binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Type Check Error: failed to verify types: Undefined call: go_strconv_format_int (error.UndefinedVariable)". Log check80_single.log (2 lines, 5a3c536762962dd8ac5f9d307fd8ac82650599c74870fc9068052797d05e9868). Reconciliation: `fn go_strconv_format_int` IS defined in the splice80 base (line 1201, from strconv, verified by grep on the box 2026-12-01); the single-file check has no access to sibling-defined helpers, so the stop is the R1 seam, not a defect. All other cross-package refs are likewise defined in the splice80 base: GosError (line 48), go_errors_nil (66), go_errors_new (81), go_errors_target_id (158), go_errors_error_string (170), go_io_eof (7146), go_io_err_unexpected_eof (7188), go_bytes_equal (8008). The fresh splice check (rc=0) is the authoritative result.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/base32_body.gsa | 905 | 2481160a7d56ee1406a265011f0d7091cb8d04ebfd387a7cabf398fec12774dc |
| wave2/base32_demo.gsa | 10918 | b09ec6fee37c7a4d8247efceb9d31563379e69829e3c728b8375f161da35fec3 |
| wave2/base32.gsa | 11823 | c6688c21972ad8dcbdbaa72a591eabab6bbed74f73f1747e120327e0763e3b04 |
| wave2/assemble80.py | 20 | 599d8eb8816dafae2a7c716007c53e9eed427d94117cdd45b82e0790575c7862 |
| wave2/build80_base32.py | 76 | 5a0eecc16d92dce3aab0c8425fa3def2b781891a5173f6c6ead81ddc2adee2db |
| wave2/run80_base32.sh | 41 | a7d7303b784c565f225108cd6001a9f7c40612658c1765f49a0d45c81fefd7e2 |
| wave2/splice80_base32.json | 21 | 2bb5b05752620b2f8f4d334174ff393a2cee236502faff6fdc9369725f0e04ef |

Note: base32.gsa is the concatenation of body (905) + demo (10918) = 11823.
Assembled file pulled from the box to local byte-identical (same sha
c6688c21...). The splice80 was built on the box from base splice79
(244,977 lines, 55573000...) + base32.gsa (11823 lines, c6688c21...);
the json records transforms imports_dropped 0, extern_dropped 0,
ptr_rewritten 0 (no new imports, no externs, no bare `ptr` locals in
this package).
Check logs (box wave2/): check80_fresh.log (2 lines, 8242d603...),
check80_installed.log (1 line, 23541ded...), check80_single.log
(2 lines, 5a3c5367...), run80.log (33 lines, a9d00c06578e9f36eddc5a1fc44643572ce87237a10f688b122db2a5046ab224).

## Counts

- 20 public fns go_encoding_base32_* — std_encoding, hex_encoding,
  new_encoding, with_padding, encode, append_encode,
  encode_to_string, encoded_len, decode, append_decode,
  decode_string, decoded_len, corrupt_input_error, new_encoder,
  encoder_write, encoder_close, new_decoder, decoder_read,
  new_reader, new_writer. (new_reader/new_writer are corpus adapters
  for the value-struct Reader/Writer; the other 18 are Go's full
  public surface for this package.)
- 23 internal helpers __go_encoding_base32_* in the body (clone_u8,
  cat2, slice, empty_u8, strip_newlines, 6 message builders, 2
  alphabet builders, corrupt, demo_fail, empty_encoding,
  make_encoding, encode_raw, encoded_len_raw, decoded_len_raw,
  decode_inner, read_filtered, read_encoded_data).
- 6 demo fns go_encoding_base32_demo_* + 197 demo lit helpers
  __go_encoding_base32_lit_* + 2 demo encoding helpers
  (__go_encoding_base32_demo_std_nopad/_hex_nopad) + 1 demo_fail
  helper; 248 fns total in base32.gsa (20 public + 23 internal +
  6 demo + 197 lit + 2 demo helpers, verified by grep).
- 16 structs (GosEncodingBase32Encoding, NewEncodingResult,
  EncodeResult, DecodeResult, DecodeInnerResult, AppendDecodeResult,
  Writer, Reader, Encoder, EncoderWriteResult, EncoderCloseResult,
  Decoder, DecoderReadResult, ReadEncodedDataResult,
  FilteredReadResult, DemoResult).
- Demos 6, **2,216 checks**: encode 112, lengths 108, decode 162,
  corrupt 64, encoder 704, decoder 1066. (Verified by grep: 2,216
  `demo_fail` call sites in base32_demo.gsa.) Demo inputs are the
  model outputs (pure-Python transliteration of Go 1.27.2, XCHECK 0
  mismatches vs real Go) — see below; the encoder/decoder demos are live runs of
  the model streaming state machines, and the decoder demo checks
  EOF by target id 900010 + message "EOF" and UnexpectedEOF by
  target id 900015 + message "unexpected EOF" (the ascii85 demo's
  EOF check `target_id != 900010` is inverted — it asserts NOT-EOF
  while expecting EOF; demos are type-checked only, so it never
  fired there; this package's check is written correctly).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/encoding/base32/)

- gen_cases_base32.py (329 lines, 904a9df0...), cases_base32.json
  (1,335 cases, 4c13f353...), model_base32.py (471 lines, dad96cf4...),
  mimic_base32.go (266 lines, 60b35a4a...), xcheck_base32.py
  (53 lines, bbac2203...), gen_body_base32.py (934 lines, d0b36f66...),
  gen_demo_base32.py (447 lines, 774eac51...). All under
  wave2-oracle/base32/ (local + box mirror).
- Cases 1,335, model 73,351 values, **XCHECK 0 mismatches** (ALL-OK).
  184 error cases. Ops: encode 200, encode_to_string 200, decode 312,
  decode_string 312, decoded_len 68, encoded_len 64, decoder 69,
  encoder 60, new_encoding 12, with_padding 18, append_encode 10,
  append_decode 10.
- Model is a pure-Python transliteration of Go 1.27.2 base32.go; the
  mimic is a standalone `go run` program calling the real package
  (NewEncoding/WithPadding panic paths recovered via defer/recover;
  Go 1.27's NewEncoding/WithPadding return only *Encoding — no error
  return). The reference encoder in gen_cases was cross-checked
  against Python stdlib base64.b32encode/b32hexencode: 0 mismatches
  on all 200 encode cases.
- Determinism verified: model re-run byte-identical (model_out.json
  cf5c543d...), mimic re-run byte-identical (mimic_out.json
  4befdd92...).
- XCHECK history: first run 21 mismatches, all in the model (fixed,
  not Go): (1) NewEncoding rejects '\r' as well as '\n' — Go checks
  both per byte, in order, before the duplicate check; (2) EncodedLen
  with NoPadding rounds the partial group UP
  (n/5*8 + (n%5*8+4)/5), the model had floored (n*8//5). After the
  fixes: 0 mismatches on the final 1,335-case set (the case list grew
  by 6 during the work: +2 decode/+2 decode_string for bare "v",
  and the append_decode inputs were corrected — see deviations).

## Deviations from Go (verified by model + mimic + XCHECK)

- **decode() error positions use olen - len(src) arithmetic, NOT
  n + j** (Go's code): missing padding -> olen - j (e.g. Decode("MY")
  reports byte 0); not enough padding -> olen (e.g. "MY=====" reports
  byte 7); incorrect padding -> olen - len(src) + k - 1 (e.g.
  "MY==A===" reports byte 3, one before the bad char); dlen 1/3/6
  with padding -> olen - len(src) - 1 (e.g. "M=======" reports byte
  1); invalid symbol -> olen - len(src) - 1. The model and the corpus
  reproduce these exactly; the mimic (real Go) confirms them.
- **switch dlen has NO case for 1/3/6**: with padding they are errors
  (pad branch); with NoPadding they silently produce ZERO bytes (e.g.
  Decode("MZX") = 0 bytes, nil error; "MZXW6YTBMZX" = "fooba" only).
  An early model draft wrote b0/b1 for dlen 3/6 (the `>=` trap) and
  was caught by spot-checking before XCHECK.
- **The pad branch compares in == byte(enc.padChar)**: with NoPadding
  (-1) that byte is 0xFF, so a 0xFF input byte CAN enter the pad branch
  (e.g. Decode("MZXW6Y\xff", NoPadding) errors at byte 7 = olen).
- **A '=' after a full quantum is an invalid symbol, not trailing
  data**: Decode("MY======MY======") errors at byte 2 (the '=' at j=2
  sees 13 bytes remaining, not < 8, so the pad branch is not entered
  and decodeMap['='] = 0xFF). The streaming decoder's behaviour
  differs by read size: big reads pull the trailing quantum into buf
  and discard it (EOF next), small reads hit `nn > 0 && d.end` and
  return CorruptInputError(0) — both reproduced exactly.
- **EncodedLen with NoPadding rounds UP** (see XCHECK history).
- **decode() ignores nothing after end**: the outer loop exits when
  end is set; any bytes after a completed padded quantum are never
  examined by Decode itself (the '=' case above errors only because
  the '=' is encountered INSIDE the first quantum's window).
- **Encoder Close does NOT set e.err**: Write after Close succeeds
  in Go (the doc comment says otherwise; the code rules) — verified
  by the oracle (encoder cases with `after` chunks) and reproduced
  in the corpus.
- **Decoder Read details**: nn cap = (len(p)+4)/5*8 clamped to
  [8, 1024] (the read size depends on len(p)); NO early d.end return
  (after end, the next Read still calls readEncodedData — >0 bytes
  gives CorruptInputError(0), 0 bytes gives EOF); decode into
  d.outbuf when nw > len(p), else directly into p; the stored d.err
  is returned with the LAST set of decoded bytes. At decode time in
  Read, d.err is always nil (readEncodedData either succeeded or we
  returned early), so Go's `if err != nil && (d.err == nil ||
  d.err == io.EOF)` reduces to `if err != nil` in the corpus.
- **AppendDecode truncates** the decoded value to decodedLen of the
  pad-trimmed length (Go sizes the dst that way and would panic if
  decode wrote more; XCHECK shows it never does).
- **The "MFRGGZDFY===" RFC vector is WRONG**: it is not a valid
  base32 string ('Y' then '=' at j=1 is corrupt at byte 9); the
  correct "foobar" encoding is "MZXW6YTBOI======" (verified against
  Python stdlib base64). The case generator initially used the wrong
  vector for two append_decode cases; corrected before the final
  XCHECK run.
- **NewEncoding/WithPadding panics become result-struct errors**
  (message is the identity, NO target ids — the asn1 precedent).
  CorruptInputError is a plain GosError with the exact Go message,
  NO target id (the ascii85 precedent).
- **No target ids live** in this package. Reused, NOT claimed:
  900010 io.EOF, 900015 io.ErrUnexpectedEOF. Next target id: 900451.
  900429 stays unassigned. Panics: none live (77644-77647 reserved).

## Fresh-check iterations (writer rules learned)

- Iteration 1 (rc=1): UseAfterMove on `rest` in decoder_read's
  leftover-out branch — `len(rest)` was used after `rest` was moved
  into the struct literal field `Decoder.out`. Fix: hoist
  `rest_len = len(rest)` BEFORE building the literal. (The known
  "struct-literal field moves value, hoist first" rule — it bites
  again whenever a moved value is read afterwards, not just at
  construction.)
- Iteration 2 (rc=1): UseAfterMove on `buf0` in decoder_read — 
  `len(buf0)` was used in the read_encoded_data call argument AFTER
  `buf0` was moved into `dec_a`. Fix: hoist `buf0_len = len(buf0)`
  BEFORE building dec_a. (First attempt placed the hoist after the
  literal — still a use-after-move; the hoist must precede the move.)
- Iteration 3 (rc=0 PASS). The checker reports one error at a time;
  both were the same class (read-after-move into a struct literal).
  New writer rule: **any value moved into a struct literal must have
  ALL of its reads (len(), indexing, comparisons) hoisted before the
  literal is built — including reads inside later call arguments.**
- The installed (rc=1 stale) and single-file (rc=1 R1 seam) results
  are unchanged across all three iterations and are expected, not
  defects.

## Push checklist (for the parent — DO NOT push from here)

- Base: gosa main a46e80ad (encoding/asn1 landed). STAGING: 139
  entries; base32 entries insert after FILE line 119 (the asn1
  entries) -> 141 entries, 225 total lines.
- Land exactly 3 files: gostd/encoding_base32.gsa (base32.gsa,
  11,823 lines, c6688c21...), gostd/MANIFEST-encoding_base32.md
  (this file), gostd/STAGING-SHA256-MANIFEST.md (remote base +
  2 lines + trailer).
- Next census package after base32: encoding/csv (CENSUS-170.md §7;
  verify the line first-hand before dispatching).
