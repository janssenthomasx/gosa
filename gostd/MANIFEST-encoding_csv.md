# MANIFEST — encoding/csv (wave-2, splice 81)

Package: encoding/csv (CENSUS-170.md §7 line 298, fourth package past
the tsgo closure — the closure writable queue is EMPTY (unicode was the
last); census order continues with ascii85, encoding/asn1, encoding/base32,
then encoding/csv, then the next census package). Prefix go_encoding_csv_*.
Pure CSV — no base-gap blockers. Depends on the landed errors/strconv/
io/bytes/unicode helpers in the base splice (go_errors_*, go_strconv_format_int,
go_io_eof, go_bytes_equal, go_bytes_index_byte, go_bytes_index_rune,
go_bytes_index_any, go_bytes_contains_rune, go_bytes_contains_any,
go_unicode_is_space, __go_utf8_decode, __go_utf8_append).
Base: splice80_base32.gsa (256,800 lines, sha256 0e4d31ef050f42a201e6c7a8df2f74f4518af24bdb6113449eaee801e7e0251e).
Splice: splice81_csv.gsa, 258,988 lines, sha256 dc10b368170968bf1eb72084f935b5a691e4ecfcb67119b488d7748cfc8f34f4.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice81_csv.gsa." Log check81_fresh_mine.log (2 lines, 03abd67cfa215d27318d44dc1f975c7d587d9b8412caddb7a0a598b6f112a29d). Run finished 2026-12-01 ~12:17 CST (~13 min for the 259k-line splice; four earlier runs failed rc=1 and were fixed — see below).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED — "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check81_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1 — byte-identical to the ascii85, asn1 and base32 installed logs; same stale binary, same expected message). Reason: the stale 0.1.8 predates the .gsa frontend registration (landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the old binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Type Check Error: failed to verify types: Undefined call: __go_utf8_decode (error.UndefinedVariable)". Log check81_single.log (2 lines, 87fb60777637afd32e019cff6c174224b17da7518b7b993017f7dd38143d7da3). Reconciliation: `fn __go_utf8_decode` IS defined in the splice81 base (line 1079, from the utf8 surface, verified by grep on the box 2026-12-01); the single-file check has no access to sibling-defined helpers, so the stop is the R1 seam, not a defect. All other cross-package refs are likewise defined in the splice81 base: GosError (line 48), go_errors_nil (66), go_errors_new (81), go_errors_target_id (158), go_errors_error_string (170), go_io_eof (7146), go_bytes_equal (8008), go_bytes_index_byte (8074), go_bytes_index_rune (8084), go_bytes_index_any (8058), go_bytes_contains_rune (7939), go_bytes_contains_any (7934), go_unicode_is_space (232105), __go_utf8_append (1129), go_strconv_format_int (1201). The fresh splice check (rc=0) is the authoritative result.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/csv_body.gsa | 844 | ee9e713003553be56815b7d63a11a869c2f41b06ba16b40d42dcab93f3023691 |
| wave2/csv_demo.gsa | 1344 | 88b47331af7d30c9c4516151c173b2734f17bc618d2e18453394f9899f2c9795 |
| wave2/csv.gsa | 2188 | 35e32d7fea1aba115c86b60d597ef847b4cf2f5ad22d2d62215c14f27475a880 |
| wave2/assemble81.py | 19 | d3f12aab03f80660b17466020f1a65b7c017b8ba2477e296e042f6f24c0e8e30 |
| wave2/build81_csv.py | 76 | abd84d3a0a37d9f60af30429f73e68194da170cafd9fadb963ef3365cbea3fff |
| wave2/run81_csv.sh | 41 | b0ba2636cbab7008ceefa426ef5d43fa0ff61e05f3e7da5998355fdd06c4ee95 |
| wave2/splice81_csv.json | 21 | a2899a9b57e484e4444692d5c4efa7f6b4f27971a48691f80328920d4c2a1204 |

Note: csv.gsa is the concatenation of body (844) + demo (1344) = 2188.
Assembled file built on the box from the same body/demo (shas match local).
The splice81 was built on the box from base splice80 (256,800 lines,
0e4d31ef...) + csv.gsa (2188 lines, 35e32d7f...); the json records
transforms imports_dropped 0, extern_dropped 0, ptr_rewritten 0 (no new
imports, no externs, no bare `ptr` locals in this package).
Check logs (box wave2/ + local copies): check81_fresh_mine.log (2 lines,
03abd67c...), check81_installed.log (1 line, 23541ded...),
check81_single.log (2 lines, 87fb6077...), assemble81.log,
build81_csv.log.

## Counts

- 27 public fns go_encoding_csv_* — err_bare_quote, err_extraneous_quote,
  err_field_count, parse_error_error, parse_error_unwrap, parse_error_new,
  new_reader, new_reader_opts, reader_set_comma, reader_set_comment,
  reader_set_fields_per_record, reader_set_lazy_quotes,
  reader_set_trim_leading_space, reader_set_reuse_record, reader_read,
  reader_read_all, reader_field_pos, reader_input_offset, new_writer,
  new_writer_opts, writer_set_comma, writer_set_use_crlf, writer_write,
  writer_write_all, writer_flush, writer_error, writer_bytes. (The
  reader/writer setters, new_reader_opts/new_writer_opts, reader_input_offset
  and writer_bytes are corpus adapters for the value-struct Reader/Writer;
  new_reader/new_writer/read/read_all/field_pos/write/write_all/flush/error
  plus the ParseError surface are Go's full public surface for this package,
  modulo the value-struct adaptation — see deviations.)
- 33 internal helpers __go_encoding_csv_* in the body (12 message builders
  lit_*, empty_u8, empty_record, empty_records, clone_u8, clone_record,
  append_vec, slice, bytes_equal, valid_delim, length_nl, next_rune,
  rune_len, first_non_space, parse_error_msg, parse_error_new,
  err_invalid_delim, read_line, read_record, field_needs_quotes,
  write_record, demo_fail).
- 6 demo fns go_encoding_csv_demo_* + 81 demo lit helpers
  __go_encoding_csv_lit_* + 8 demo helpers (records_equal, record_equal,
  rec1, rec2, rec3, records1, records2, records_empty); 155 fns total in
  csv.gsa (27 public + 33 internal + 6 demo + 81 lit + 8 demo helpers,
  verified by grep).
- 11 structs (GosEncodingCsvPosition, GosEncodingCsvParseError,
  GosEncodingCsvReader, GosEncodingCsvWriter, GosEncodingCsvReadLineResult,
  GosEncodingCsvReadRecordResult, GosEncodingCsvReaderReadResult,
  GosEncodingCsvReaderReadAllResult, GosEncodingCsvReaderFieldPosResult,
  GosEncodingCsvWriterWriteResult, GosEncodingCsvDemoResult).
- Demos 6, **186 checks**: read_basic 45, read_opts 32, read_errors 31,
  write_basic 25, write_opts 21, roundtrip 32. (Verified by grep: 186
  `demo_fail` call sites in csv_demo.gsa, per-demo counts matching the
  `n:` in each demo's return.) Demo inputs are the model outputs
  (pure-Python transliteration of Go 1.27.2, XCHECK 0 mismatches vs real
  Go) — see below. The read_errors demo checks ParseError messages
  byte-for-byte and EOF by target id 900010 (the correct direction —
  unlike the flagged ascii85 demo inversion).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/encoding/csv/)

- gen_cases_csv.py (192 lines, 9244e0d6...), cases_csv.json
  (122 cases, 7aacd8a8...), model_csv.py (499 lines, 51b2b4c3...),
  mimic_csv.go (269 lines, 5379bb94...), xcheck_csv.py
  (53 lines, ec83d879...), gen_body_csv.py (817 lines, d1b4b753...),
  gen_demo_csv.py (599 lines, 4dbe5264...), spot.py (16 lines,
  cd7a9356...). All under wave2-oracle/csv/ (local + box mirror).
- Cases 122, model 6,194 values, **XCHECK 0 mismatches** (ALL-OK).
  85 error cases. Ops: read 80, read_all 6, field_pos_oob 3, write 23,
  write_all 5, parse_error 5.
- Model is a pure-Python transliteration of Go 1.27.2 reader.go +
  writer.go; the mimic is a standalone `go run` program calling the
  real package. Spot-checks verified by the coordinator: CRLF offsets,
  bare-\r field, field-count error + continue to next record,
  lazy-quotes `"a"b\n` → field `a"b\n`, unterminated quote ErrQuote at
  column 10, comment skipping, multi-byte (euro) comma/comment.
- Determinism verified: model re-run byte-identical (model_out.json
  46bd6d64...), mimic re-run byte-identical (mimic_out.json
  75ba8949...). My re-runs: model_out_mine.json 46bd6d64... (identical),
  mimic_out_mine.json 75ba8949... (identical); XCHECK on the fresh pair
  122 cases / 6,194 values / 85 err cases / 0 mismatches, ALL-OK.
- XCHECK history: the model was fixed three times during oracle work
  (all in model_csv.py, before the final run): (1) nil-vs-empty record
  — Go returns a nil record when zero fields complete before an error
  (dst stays nil); with ReuseRecord a non-nil dst stays non-nil empty
  — the model tracks dst nil-ness; (2) read_all returns nil records
  (not []) when nothing was read; (3) mimic bytesToInts always returns
  a non-nil slice (empty out is [] in JSON, never null). One early
  model determinism diff was a stale model_out.json from before the
  read_all nil fix; re-runs after the fix are byte-identical. The
  final 122-case XCHECK ran 0 mismatches on the first full run.

## Deviations from Go (verified by model + mimic + XCHECK)

- **Reader/Writer are value structs, not interfaces**: NewReader takes
  the whole input Vec<u8> (io.Reader is a descriptor in this corpus —
  binary/base32 precedent); the Writer accumulates into a sink Vec<u8>
  read back with Bytes(). NewReaderOpts/NewWriterOpts, the six reader
  setters, the two writer setters, Reader.InputOffset and Writer.Bytes
  are corpus adapters for this shape. Read/ReadAll/Write/WriteAll
  return result structs (the reader/writer is threaded through).
- **Errors are plain GosError messages (asn1/base32 precedent)**: the
  message is the identity, NO new target ids. io.EOF is reused as
  900010. The three sentinel messages (bare quote, extraneous/missing
  quote, wrong number of fields) and the invalid-delimiter and
  FieldPos-out-of-range messages are plain go_errors_new strings.
  ParseError is ported as a struct with Error()/Unwrap(); its Error()
  renders the exact Go format ("parse error on line %d, column %d: %s",
  "record on line %d; parse error on line %d, column %d: %s", and the
  short "record on line %d: wrong number of fields" form).
- **FieldPos out-of-range panic becomes an error return** (Go panics;
  the corpus returns line 0, column 0 + the exact Go panic message as
  a GosError). FieldPos and InputOffset take `&GosEncodingCsvReader`
  (observer fns — the go_strings_builder_len precedent); Writer.Error
  and Writer.Bytes take `&GosEncodingCsvWriter` for the same reason.
- **ReuseRecord aliasing is NOT modeled**: Read returns a fresh record
  each time (values identical; the aliasing is unobservable through
  the corpus surface — the demo's reuse case checks values only).
  last_record is stored (cloned) for shape fidelity.
- **Writer sink never errors** (documented admission): Go writes to an
  io.Writer that can fail; the corpus sink is a Vec<u8> that cannot.
  Writer.Flush is a no-op; Writer.Error always returns nil (the
  sticky-error field is kept for shape fidelity and is always nil).
- **TrailingComma is accepted but has no observable effect** in the
  corpus (Go's readRecord never consults it on the read path in
  1.27.2 — it is a write-side hint the corpus writer does not need;
  kept as a struct field for shape fidelity).
- **No target ids live** in this package. Reused, NOT claimed:
  900010 io.EOF. Next target id: 900451. 900429 stays unassigned.
  Panics: none live (77644-77647 reserved).
- **23243: REAL.** The executed round-trip surface is the oracle:
  model (pure-Python transliteration) vs mimic (real Go 1.27.2),
  XCHECK 122 cases / 6,194 leaf values / 0 mismatches, re-run by me
  with byte-identical outputs. Demos are type-checked, never executed
  (the standard 23243 note) — the demo expected values are the model
  outputs, so the demos assert exactly what the oracle verified.

## Fresh-check iterations (writer rules learned)

- Iteration 1 (rc=1, parse error, fast fail): "Unexpected prefix token:
  semicolon" at splice81:257296 — a `while` loop closed with `};`.
  Rule (already in the writer rules, violated in the READER/WRITER
  sections of the generator while the HELPERS section had it right):
  **`while` closes with bare `}`, only an `if` as a statement closes
  with `};`.** Fix: 7 while-closers in gen_body_csv.py (read_record
  line loop, parse loop, quoted inner loop, read_all loop,
  write_record field loop, write inner rest loop, write_all loop)
  and 3 in gen_demo_csv.py (records_equal outer/inner, record_equal)
  changed from `};` to `}`. A structural brace checker (while/if
  stack, else-aware) now verifies both files: no bad closers, no
  unclosed blocks.
- Iteration 2 (rc=1): "checkExpr failed at call __go_utf8_decode with
  2 args (error.TypeMismatch)" — two errors in one: (a) next_rune /
  first_non_space passed a `&Vec<u8>` borrow where __go_utf8_decode
  takes Vec<u8> by value (fix: clone the vec inside the helpers);
  (b) rune_len / write_record treated __go_utf8_append as returning
  Vec<u8>, but it returns void (fix: call it as a bare statement —
  the landed code calls it exactly that way, e.g. splice81 lines
  1651/1778/2782, and the shared-buffer semantics are proven by
  go_bytes_join's __go_b_append). New writer rule: **check every
  cross-package helper's return type before using its result — void
  append fns are called as bare statements, never assigned.**
- Iteration 3 (rc=1): "checkExpr failed at call
  __go_encoding_csv_bytes_equal with 2 args (error.TypeMismatch)" —
  parse_error_msg passed a temporary (the lit fn's return value)
  where the helper takes `&Vec<u8>` (fix: bind the lit to a let
  first, then pass `&fc`). All 13 cross-package signatures were then
  verified against the splice definitions (index_rune/index_any/
  contains_rune/contains_any/is_space/format_int/error_string/
  target_id/io_eof/errors_new/errors_nil/bytes_equal/index_byte —
  all match the call sites). New writer rule: **never borrow a
  temporary return value — bind it to a let first (this is the same
  rule as the value version; it applies to `&` params too).**
- Iteration 4 (rc=1): "LoopConditionalConsume: binding `cur` declared
  before the loop cannot be consumed by push element argument inside
  the loop body" — the quoted-field inner loop pushed `cur` (declared
  before the loop) into `fields` at its three exit points. Fix: push
  a clone (`fields.push(__go_encoding_csv_clone_u8(&cur))`); the
  field_positions pushes were also changed to fresh struct literals
  built from field_pos's fields (reads only, safe whether or not the
  struct is Copy). New writer rule: **a binding declared before a
  loop must never be consumed (moved) inside the loop body — push a
  clone, or consume it after the loop exits (the ascii85
  LoopConditionalConsume precedent).**
- Iteration 5 (rc=0 PASS). The checker reports one error at a time;
  each iteration fixed exactly one error class. The installed (rc=1
  stale) and single-file (rc=1 R1 seam) results are unchanged across
  all five iterations and are expected, not defects.

## Push checklist (for the parent — DO NOT push from here)

- Base: gosa main 380301f5 (encoding/base32 landed). STAGING: 141
  entries; csv entries insert after FILE line 121 (the base32
  entries) -> 143 entries, 228 total lines.
- Land exactly 3 files: gostd/encoding_csv.gsa (csv.gsa,
  2188 lines, 35e32d7f...), gostd/MANIFEST-encoding_csv.md
  (this file), gostd/STAGING-SHA256-MANIFEST.md (remote base +
  2 lines + trailer).
- Next census package after csv: check CENSUS-170.md §7 first-hand
  before dispatching (do not assume the next line).
