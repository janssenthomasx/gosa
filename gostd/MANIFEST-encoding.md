# MANIFEST — encoding (wave-2, splice 68)

Package: encoding (CENSUS-170.md line 293, BinaryMarshaler 等接口定义, prefix go_encoding_*).
Base: splice67_plan9obj.sla (184,108 lines, sha256 5da65cc33af80b871bd319c3e69dd8487b3512fcb4b6c098f5490d7008f54837).
Splice: splice68_encoding.sla, 186,133 lines, sha256 817cc25d22f0b3249fa447b47880aaffa84d36cf47eca503ff52305b189a9e17.
Fresh check (603232ac plugin): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice68_encoding.sla." Log check68_fresh.log (1 line, e45e3d97dd992a775517395024e5b4b71daf90673baa5738b5bfceec1337eba5).
Installed control (0.1.8): rc=1, EXPECTED — known 1009 raw ("UseAfterMove: identifier `raw` was already consumed"). Log check68_installed.log (1 line, 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2, byte-identical to every previous batch).
Single-file check: rc=1, EXPECTED R1 seam — "Undefined call: __go_b_append". Log check68_single.log (1 line, be06bdc109890ca6295241549c6557a64e829ed8490244d967a451ed35d96d5b, same sha as dwarf/elf/gosym/macho's single log). Reconciliation: `__go_b_append` IS defined in the base splice68 (line 7829, `fn __go_b_append(dst: Vec<u8>, src: Vec<u8>) -> void`, verified by grep on the box 2026-11-30 ~07:0x); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/encoding.sla | 2021 | 150e175440a4236ec9dd7ea8a78e282b716c637aeb69ef1835a8132ffc5c273c |
| wave2/encoding_body.sla | 441 | bf195d78698cde6e80bd025622c32ca7f9b7af05609d7716c662b381122dd916 |
| wave2/encoding_demo.sla | 583 | 3e2b9a3972b5fc348bc6837679636c91d412c62cf5dde99f64b1b64a553198ae |
| wave2/encoding_tables.sla | 1002 | 4908ff6a93da26c45267e6b9ac1a102ed6ed8aaf3d84001ac32a638fe226cb6c |
| wave2/build68_encoding.py | 74 | f0b90b6c9cd1b7abe110f43e76ad002d2c0e0ee2caef010311564a7206935557 |
| wave2/run68_encoding.sh | 36 | d0daf84ec4495fa7debf2f8f2710d4623a70f30f3f7673aef4136b33b33ee640 |
| wave2/assemble68.py | 30 | 76fadc52a255c47360c88225a1b5a9197b0addfcac206c5cb3bbb8a0edb977e0 |
| wave2/splice68_encoding.json | 21 | 51ae6ed9ae4c70b8d96107e86ea5c1d32f60ae97e3ef26e0b0f03eea05974dec |

Note: tables 1002 lines is 48 generated literal fns (interface names,
method names, Go declaration signatures, error-message parts, demo
literals) from wave2-oracle/encoding/gen_encoding_tables.py (96 lines,
272a31ffcc9fca5a6b08148bdc83f7d0e67bb8078cba6b4735891d7ca946e123);
demo 583 lines includes 6 demos (141 checks total, counted by hand and
verified by script — every demo's `if` count equals its claimed `n`).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/encoding/)

| file | bytes | sha256 |
|---|---|---|
| encoding.go | 3425 | aacbbaa46c79ac0a47469a880b51b8e967e5dba80e2ea39ec0d6ec72441db08c |

Go's encoding package is a single 78-line file defining six interfaces
and nothing else — no functions, no concrete types, no consts. The oracle
file was sha-verified against the box Go tree (backup entry 31.59.138.83).
Local copy in wave2-oracle/encoding/.

## Python model

encoding_model.py (342 lines, d353b21170f04d403aa64a42b5f34ff476d5c90d997a8ce07b3f99187db8eb79):
**MODEL-ALL-OK, 191 keys, 0 failures** — first-principles model of the
interface table (6 interfaces in Go declaration order, 1 method each with
the exact Go signature text), interface lookup incl. 4 bad names,
method-by-index incl. index 1/-1 errors, has_method, implements (counter
all 6 true; text-only text 3 true, binary 3 false; unknown → 900401;
empty/partial sets), counter binary vectors (0, 1, -1, 42, -7,
0x0102030405060708, I64_MAX, I64_MIN), binary unmarshal incl. 9-byte
(first 8 used) and short/empty → 900402, binary round-trips, text vectors
+ unmarshal incl. "+42", "007", "12a"/""/" 42"/"42 "/"1_0" syntax errors
and int64 overflow range errors → 900403 with the exact strconv messages,
text round-trips, append identity (AppendX(nil)==MarshalX) + prefix
preservation, text-only marshal/unmarshal/append.
Output expectations.json (b7f59f583fe0a19efbf377fa145e21e98fc59d50cdf5dade99527322d82abaa4,
191 keys).

## Go mimic

goencoding-mimic_test.go (391 lines, 0ae1ceb8e1616946d9e5121a6e42989ac9b96c672b25ea7663892be515f9e02c):
**MIMIC-ALL-OK, go test PASS** on the box (output goencoding-mimic.json,
785b8b53300c131c3a075dbba350d6ee1ab769eb5fbd59774cdcd85aeb8a15a1, 11453 bytes).
Runs the real Go 1.27.2 encoding interfaces (stdlib, no vendored copy)
with compile-time interface assertions on the counter + textOnly demo
types, the interface table via reflect over the real encoding interfaces,
and the same 191 keys (incl. the binary/text round-trips with t.Fatalf
guards — the executed 23243 coverage). fmtErr maps io.ErrUnexpectedEOF →
["unexpected EOF"], *strconv.NumError syntax → [900403, full message],
range → [900403, full message]. Model vs mimic cross-check (xcheck.py,
38 lines, 2a7dcc1c9c7b94d2be9028c8059f62072af2511f1698706ac53501c0ac0c2ef0):
**XCHECK-ALL-OK, 191 keys** (skipped model-only: none; mimic-only: none).
Mimic lives on the box:
 /media/vdb/xiaohuoche-work/task170/wave2-oracle/encoding/mimic/.

## Public API (33 go_encoding_* fns; 96 fns, 12 structs, 4 consts total)

Descriptors (6): binary_marshaler, binary_unmarshaler, binary_appender,
text_marshaler, text_unmarshaler, text_appender. Table/lookup:
interfaces, interface_named, interface_method_count, interface_method,
interface_has_method, implements. Method sets: method_set_new,
method_set_add, counter_method_set, text_only_method_set. Counter (all
six methods): counter_new, counter_marshal_binary,
counter_unmarshal_binary, counter_append_binary, counter_marshal_text,
counter_unmarshal_text, counter_append_text. Text-only (three text
methods): text_only_new, text_only_marshal_text,
text_only_unmarshal_text, text_only_append_text.
Demos (6): demo_interfaces (31 checks), demo_lookup (21),
demo_implements (16), demo_counter_binary (31), demo_counter_text (32),
demo_text_only (10) — 141 checks total.

## Codes claimed (corpus-wide free checks 2026-11-30 ~07:0x CST)

Panics LIVE: none. Reserved: 77640–77643. Target ids LIVE: 900401
(unknown interface name, message `encoding: unknown interface "X"`),
900402 (UnmarshalBinary short input, message "unexpected EOF"), 900403
(UnmarshalText strconv error — message is the full Go strconv.Atoi
error, see deviation 4), 900404 (method index out of range, message
`encoding: method index <i> out of range`). Reserved: 900405+.
(Grep-collision-checked against the landed corpus + CENSUS-170.md before
assigning; the only hits were forward references in the plan9obj
report/landing. 900001/900002 are NOT claimed here — they belong to the
landed strconv helper, which this batch only calls.)

## Disclosed deviations (model/corpus vs Go)

1. **No implicit interface satisfaction.** Go interfaces are satisfied
   implicitly by any type with the methods; the corpus has no implicit
   satisfaction: conformance is checked explicitly with
   go_encoding_implements over a method set.
2. **Unmarshal returns a fresh value, not a receiver write.** Go's
   UnmarshalBinary/UnmarshalText are methods on a receiver the caller
   owns; the corpus returns a fresh value struct instead
   (GosEncodingCounterResult / GosEncodingTextOnlyResult) — same bytes
   in, same value out.
3. **UnmarshalBinary ignores trailing bytes.** Go's binary.Read reads
   exactly 8 bytes and ignores the rest; the corpus UnmarshalBinary
   likewise decodes the first 8 bytes and ignores any trailing bytes
   (model key binary_unmarshal.long_9b).
4. **UnmarshalText message uses the strconv error verbatim.** The
   landed strconv's NumError wrap msg carries the full message since
   the 2026-11-30 fix (Muse 23685), so the corpus uses
   go_errors_error_string(r.err) verbatim as the 900403 message
   (`strconv.Atoi: parsing "12a": invalid syntax`). Before that fix
   the msg lacked the cause suffix and the corpus reconstructed it
   via go_errors_unwrap; that reconstruction is removed now (it would
   double the suffix). See WAVE2-STRCONV-FIX-170.md.
5. **No file IO, no other marshal surface.** The encoding package has no
   other marshal surface; the executed round-trip coverage is the counter
   binary/text round-trips in the model + Go mimic + XCHECK (191 keys)
   and demos 4–5 (63 checks).

## Fix 2026-11-30 (Muse 23685, with the strconv NumError fix)
- `go_encoding_counter_unmarshal_text` simplified: the strconv error
  string is now used verbatim as the 900403 message. The old
  unwrap-and-append reconstruction is removed — it would double the
  ": <cause>" suffix now that `__go_sc_num_error` carries it.
- encoding.sla: 2026 lines (e948c788…) → 2021 lines
  (150e175440a4236ec9dd7ea8a78e282b716c637aeb69ef1835a8132ffc5c273c).
  No codes change; model/mimic/XCHECK expectations unchanged (191
  keys, re-run green). `__go_encoding_msg_colon_space` is now unused
  (kept; unused helpers are harmless in the corpus).
- Lands in the same commit as the strconv fix (WAVE2-STRCONV-FIX-170.md).
