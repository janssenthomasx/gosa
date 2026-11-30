# MANIFEST — encoding/binary (wave-2, splice 71)

Package: encoding/binary (CENSUS-170.md line 297, "二进制编码：定长 + varint；ByteOrder 接口", prefix go_encoding_binary_*).
Base: splice70_io_fs.sla (194,907 lines, sha256 d23b12b6e4b1477ab211a758b1748ec9a17ef1b592a1fbb43e4fcf927c0fa3db).
Splice: splice71_encoding_binary.sla, 205,526 lines, sha256 9b76bee087e03f6e462b9d2b6da1c9fe7a28198948fd614eaf8b440e71b4d185.
Fresh check (603232ac plugin): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice71_encoding_binary.sla." Log check71_fresh.log (1 line, b904d4173ef81af2b0f9bf822443ce15051f1c4c86049a99589d77e130dea7d0).
Installed control (0.1.8): rc=1, EXPECTED — known 1009 raw ("UseAfterMove: identifier `raw` was already consumed"). Log check71_installed.log (1 line, 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2, byte-identical to every previous batch).
Single-file check: rc=1, EXPECTED R1 seam — "Undefined call: go_errors_new_with_id". Log check71_single.log (1 line, 01e9dcbc97439ea9fcc5ba8f046d8082f4eff48ed8d040c8af89c922a52c6a1f). Reconciliation: `go_errors_new_with_id(msg: Vec<u8>, target_id: i64) -> *GosError` IS defined in the splice71 base (line 94, verified by grep on the box 2026-11-30); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/encoding_binary.sla | 10619 | 4b3f91f6e226f4091164742e0fe61b62c6784f5405fd2dbcd9677a99ab8fcce8 |
| wave2/encoding_binary_body.sla | 644 | 1b67863c3adab44ba0f2e295087a671223df588c91888c575b888f9806e563df |
| wave2/encoding_binary_demo.sla | 7095 | 650aaa6f3b376dded1db0f4bc34106660596e453b33944584e10999d456cb6ae |
| wave2/encoding_binary_tables.sla | 2880 | 36043b88545bf2c7d013f62b4cbcab5fc7ed168b1e8e8df02ee34dd7bdec91a6 |
| wave2/assemble71.py | 31 | 9de4b5a135886918d3cd47097555aa50119330c02afd2f6467bea688364ddf1e |
| wave2/build71_encoding_binary.py | 77 | a50a184ab26372d02676d053ccb52a17224ee8bc1a6848c45fd7a2cbf5577a5a |
| wave2/run71_encoding_binary.sh | 36 | a175d2bd2cdf0991cea0f3b4398a7d84a8cef8d04152044f737dc12af9ba64ff |
| wave2/splice71_encoding_binary.json | 21 | ed0088d3c99fde414f0621c02a386f2f12c07ff8756b64151104bf4f599ef5c5 |

Note: tables 2880 lines is 168 distinct literal byte-vector fns
(deduped by hex, <=32 bytes) + 32 message/name lits + fixed-name long
buffers (seq_le/slices_le) + 30 invalid_<op>_<kind> message lits + 18
vec-lit builders + 108 per-kind codec fns (12 per kind x 9 kinds), from
wave2-oracle/encoding_binary/gen_encoding_binary.py (508 lines,
0084da5b4b7956fa0d3e72bdcaa2092f5a4038cfcbf2fa17caded86895243e4e);
demo 7095 lines is 6 demos (2087 checks total, n = 266/313/938/288/
193/89, counted by script against fail-site counts) from
wave2-oracle/encoding_binary/gen_demo71.py (633 lines,
aa4409c9dfe27721f5f05b18a60411de30484bb14abcb24cc3ba17446d5be00f).
Assembled file reproduced locally byte-identical to the box build
(same sha 4b3f91f6...).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/encoding/binary/)

| file | lines | sha256 |
|---|---|---|
| binary.go | 1036 | fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df |
| varint.go | 164 | 8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726 |
| native_endian_little.go | 14 | b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f |
| native_endian_big.go | 14 | cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8 |

Go's encoding/binary is a fast path only: 9 scalar kinds (bool, i8, u8,
i16, u16, i32, u32, i64, u64) with ByteOrder (LittleEndian, BigEndian,
NativeEndian == littleEndian on amd64 per the build tags) + varint
(Uvarint/Varint/AppendUvarint/PutUvarint/ReadUvarint/...) + the
generic Read/Write/Encode/Decode/Append codec (reflection-driven in
Go, kind-coded here) + Size. The oracle files were sha-verified
against the box Go tree (backup entry 31.59.138.83). Local copies in
wave2-oracle/encoding_binary/ (binary.go, varint.go).

## Python model

encoding_binary_model.py (533 lines, eeb4e4536c7fcf8a592dc6bb183e78c2614b6031ad780f952df936ed6d12fc3d):
**MODEL-ALL-OK, 1,031 keys, 0 failures** — first-principles model of
order put/uint/append/string/gostring (+ native, first 3 vecs only);
varint put/append/uvarint/varint/read.uvarint/read.varint/roundtrip +
edges (empty, trunc, overflow 10ff.02, max 10ff.01, 11-byte overflow,
10ff.80); codec encode/decode/append/roundtrip/size (+ slice,
+ short -> 900419, + invalid -> 900421) per kind per order;
reader.read/read.slice (incl. EOF 900010 / UnexpectedEOF 900015 edges);
writer.write seq/slices; bits.encode/decode f32/f64; Go-fact keys
(codec.invalid.go.* real Go messages for string/map inputs;
order.uint.short.go.panic.* recovered panic messages "runtime error:
index out of range [1] with length 1" etc.). Model key names use short
order names le/be/native. Output expectations.json
(0d8bd0c307902310b69276ba7c7f076e5e7adf4f10b6d00dcc30ffbd62cf33a5,
1,031 keys, shape {"checks": {...}, "keys": N}). Model + XCHECK
re-run first-hand 2026-11-30 after the final tables/demo regeneration:
MODEL-ALL-OK, XCHECK-ALL-OK.

## Go mimic

goencodingbinary-mimic_test.go (645 lines, 3bc3570b82981351feee6dcf7778adbf55263aafe4bc8e07f0a78d53d9fbf1f4):
**MIMIC-ALL-OK, go test PASS** on the box (GO111MODULE=off, Go 1.27.2;
output goencodingbinary-mimic.json, 66f57a0ebec0877119663571432e867132e06e981613fbd9f6f2d2bc447546e0,
55,015 bytes, 1,031 keys). Uses real Go 1.27.2 encoding/binary with
the same fixtures; errors rendered in the model's "[value, target-id]"
shape. For admission/deviation keys the mimic records the CORPUS
behavior, not Go behavior (following the sha3 precedent: gosym/gosha3
mimic records the deviation with a comment stating what Go does) —
e.g. codec.size.invalid.f32 = -1 in the model (real Go
binary.Size(float32(0)) = 4); order.uint.short -> [0, 900419] (real
Go PANICS on short Uint16). If the mimic recorded Go behavior on
those keys, XCHECK would fail by design. Cross-check (xcheck.py,
42 lines, b0e20041d26cb35971a3a3da0bb00af95041df81e7a2e038192fd25fd12a3746):
**XCHECK-ALL-OK, 1,031 keys** (0 model-only, 0 mimic-only,
0 mismatches; strict key-by-key equality). Mimic lives on the box:
 /media/vdb/xiaohuoche-work/task170/wave2-oracle/encoding_binary/mimic/.

## Compiler probes (first-hand, box 25027, fresh 603232ac plugin, build-exe)

probe_as.sla (743409ea86c962335540e517ac4205cbccb7283c7a3fc6118a99d434270b8121)
-> outputs `-1, 255, 128, 255, -1, -72057594037927936, 1, 0`: `as`
between i64/u64/u8 WRAPS (two's complement), u64 `+` wraps, `<<` on
u64 discards overflowed bits. probe_shift.sla
(5bc26be0086b416a29508c98a7a94db9636b0a455a59617de2963c529af8895f)
-> outputs `-1, -1, -128, 255, -1`: `>>` on i64 is ARITHMETIC
(sign-extending); the sign-extension trick `((u << (64-w)) as i64)
>> (64-w)` is proven for i8/i16/i32. SLA `as` is therefore usable
for two's-complement encode/decode; signed decode uses the shift
trick. Probe files in wave2-oracle/encoding_binary/ (box copies under
/media/vdb/xiaohuoche-work/task170/wave2-oracle/encoding_binary/probe/).

## Public API (127 go_encoding_binary_* fns; 409 fns, 24 structs, 26 consts total)

Body (31): little_endian, big_endian, native_endian; order_string,
order_go_string; order_uint16/32/64, order_put16/32/64,
order_append16/32/64 (named by BITS, Go-faithful); varint 8:
append_uvarint, put_uvarint, uvarint, append_varint, put_varint,
varint, read_uvarint, read_varint; new_reader, new_writer; size,
size_slice; invalid_type (public, op as i64 code); f32_bits_encode,
f32_bits_decode, f64_bits_encode, f64_bits_decode.
Tables (90): 10 per kind x 9 kinds (bool, i8, u8, i16, u16, i32, u32,
i64, u64): encode, decode, append, encode_slice, decode_slice,
append_slice, reader_read, reader_read_slice, writer_write,
writer_write_slice. (put/get per kind are private
__go_encoding_binary_put_<k>/get_<k>.)
Demos (6): demo_order (266 checks), demo_varint (313), demo_codec
(938 = LE 468 + BE 468 + 2), demo_codec_slice (288 = LE 143 + BE 143
+ 2), demo_reader_writer (193), demo_bits_size (89) — 2087 checks
total.
Structs (24): Order, Reader, Writer, EncodeResult, WriterResult,
Bool/I64/U8/U64Result, Bool/I64/U8/U64VecResult,
Bool/I64/U8/U64ReadResult, Bool/I64/U8/U64VecReadResult,
ReadUvarintResult, ReadVarintResult, DemoResult.
Consts (26): 3 order kinds (little 0, big 1, native 2), 15 kind codes
(bool 0 .. array 14), 5 op codes (read 0, decode 1, write 2, encode 3,
append 4), 3 error ids (900419/900420/900421).

## Codes claimed (corpus-wide free checks 2026-11-30)

Panics LIVE: none. Reserved: 77644–77647 (path/filepath reserved them
and io/fs reserved them too without claiming — still free to claim
from 77644; this batch claims none live either). Target ids LIVE:
900419 ("buffer too small", Decode/Encode short buf; also Uint/Put
short-buffer deviation — Go panics there, corpus errors), 900420
("binary: varint overflows a 64-bit integer", ReadUvarint/ReadVarint),
900421 invalid type ("binary.<Op>: invalid type <kind>" for
Read/Decode, "binary.<Op>: some values are not fixed-sized in type
<kind>" for Write/Encode/Append — float32/float64/complex64/
complex128/struct/array admitted). Reserved: 900422+.
REUSED (not claimed): 900010 io.EOF, 900015 io.ErrUnexpectedEOF
(io.sla). NOT reused: 900013 ErrShortBuffer ("short buffer" — a
different text from binary's "buffer too small").

## Fix iterations (3, all corpus-side)

1. **Demo order fns named by BYTE sizes** (put2/uint2/append2) while
   the body defines them by BITS (put16/uint16/append16). Fresh rc=1:
   `Undefined call: go_encoding_binary_order_put2`. Demo-side fix:
   gen_demo71.py uses bits = size*8 for order fn names; demo
   regenerated (same 2087 checks).
2. **Bare `Vec::new()` as a call argument** + unannotated
   `let empty/out/enc/vs = Vec::new();` bindings. Fresh rc=1:
   `checkExpr failed at call __go_b_eq ... (error.TypeMismatch)`.
   Fix: typed empty-u8 lit fn `__go_encoding_binary_lit_empty_u8()`
   for all bare-Vec::new() call arguments (98 sites in the demo);
   annotated the body's two `let empty: Vec<u8> = Vec::new();`
   (put_uvarint/put_varint) and the tables' `let out/enc: Vec<u8>`
   / `let vs: Vec<<sla_t>>` bindings (gosym proven pattern).
   **This did NOT fix the failure** — same error on re-run.
3. **Tables' `append_<kind>` / `append_<kind>_slice` returned
   `GosEncodingBinaryBytesResult` (a struct) while the demo — and Go —
   treat Append as returning bare `Vec<u8>`.** Fresh rc=1, same
   `__go_b_eq ... TypeMismatch`. Found by splice bisection: demo_order
   alone PASS, +varint PASS, +codec FAIL, codec_le bool-only FAIL —
   the bool block's `__go_b_eq(go_encoding_binary_append_bool(...),
   ...)` passed a struct to a Vec<u8> parameter. Fix: generator now
   emits append fns returning `Vec<u8>` (return-form cat2, Go-faithful:
   Go's `binary.Append` returns `[]byte`, no error); the now-unused
   `GosEncodingBinaryBytesResult` struct removed from the body
   (644 lines, was 649). Fresh rc=0 PASS after this fix.
   **New writer-rule evidence:** a fn returning a struct where the
   caller expects `Vec<u8>` surfaces as `TypeMismatch` at the
   OUTERMOST call (`__go_b_eq`), with no location — bisect the demo
   by fn (order/varint/codec/...) then by kind to find it. Also:
   bare `Vec::new()` as a direct call argument is still suspect
   (fix 2 applied it as hygiene; the checker gave no location, so
   fix 2's contribution is unproven — keep the typed-lit-fn pattern
   for call arguments regardless).

## Disclosed deviations (model/corpus vs Go)

1. **Uint/Put short buffer -> error 900419, not a panic.** Go's
   ByteOrder.Uint16/32/64 and Put16/32/64 PANIC on a short buffer;
   the corpus returns the 900419 error (admission, recorded in the
   model as [0, 900419] with Go-fact keys holding the real panic
   messages).
2. **Reader does NOT advance on error.** Go's binary.Read advances
   the reader even on a short read; the corpus reader is value
   semantics — a failed read returns the reader unchanged (pos stays).
3. **Interfaces are descriptors, not dynamic dispatch.** ByteOrder is
   a descriptor struct (kind: i64) following the encoding discipline;
   no dynamic dispatch (a known compiler gap on Muse's separate
   line). The generic codec is kind-coded, not reflection-driven.
4. **f32/f64/complex/struct/array -> invalid-type error 900421.**
   Go's codec handles float32/float64 (4/8 bytes), complex, structs
   and arrays; the corpus refuses them with 900421 (admission).
   f32/f64 BITS extensions (encode/decode via u32/u64 bit patterns)
   are provided as labeled corpus extensions.
5. **Go has no order-parametric AppendUint.** binary.AppendUint16/32/
   64 are package-level and always little-endian; the corpus defines
   Append as append(b, put(order, v)...) — order-parametric.
6. **Varint edge semantics match Go exactly** (verified via the
   mimic): Uvarint on 10 continuation bytes returns (0,0) — same as
   empty; on 11 bytes returns (0,-11); ReadUvarint overflow returns
   the ACCUMULATED x (not 0) with pos advanced; ReadUvarint EOF only
   if 0 bytes read, UnexpectedEOF if partial.
7. **Go's binary.Read/Decode/Write/Encode/Append with a string value
   return the invalid-type error (not a panic)** — verified via the
   mimic's callErr Go-fact keys.
8. **23243 round-trip rule: REAL — codec/varint encode->decode
   round-trips are the executed test.** Model + Go mimic + 2087 demo
   checks include round-trip checks in demos 2 (varint append/read),
   3 (codec encode(decode(enc)) == enc per kind per order) and 4
   (slice encode/decode round-trips). No separate marshal surface
   exists beyond the codec; the round-trip coverage is the
   marshal/write surface.
9. **Splice71 was built on splice70, which contains the PRE-FIX
   errors.sla and strconv.sla** (the errors fix 1bd2bb24 and strconv
   fix 41acf43e landed after path/filepath; splice70's base was
   splice69). Acceptable by precedent (gosym's splice64 was built on
   splice63 containing the pre-fix md5; the splice is a check artifact
   only). encoding/binary calls go_errors_new_with_id (signature
   unchanged by the errors fix), go_errors_nil,
   go_errors_error_string (signature unchanged), go_strconv_itoa
   (unaffected by the NumError fix), go_bytes_clone, go_io_eof /
   go_io_err_unexpected_eof — all unaffected. The push base is
   a94e80da, not 130a893a.
10. **Return-form append helpers (Muse 23678).** A Vec<u8> passed BY
    VALUE to a helper that pushes into it does NOT propagate (the push
    only changes the callee's Vec head — probe-verified in the
    errors-fix line). New corpus code uses return-form append helpers
    (`__go_encoding_binary_cat2` return-form) or inline while-loops
    on a local Vec; `__go_b_append` / `__go_err_append` (both
    by-value) are NOT relied on for observable results.
