# MANIFEST — compress/lzw (task 170, wave 2, splice position 34)

- File: `compress_lzw.sla` — **988 lines, 36,055 B**
- sha256: `2873ebb60fdbd6fa9a69281817d52d57e00ab8e97497d66f1210089745e5f8ff`
- Oracle: Go 1.27.2 `compress/lzw` — `reader.go` (290 lines,
  sha256 `90cad8dbcf92c0ad4f85a783222d2fc75e0eec97e691b86e6708459595707753`)
  and `writer.go` (293 lines,
  sha256 `29aee68c542edd664acedc8b742d456369fa9a4e76777dda47651c198f13f713`),
  mirrored under `wave2-oracle/compress_lzw/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/compress/lzw/`,
  box 25027) on 2026-11-29 ~01:2x CST.
- Splice: `splice34_lzw.sla` — **43,176 lines**,
  sha256 `45b1276373bfb444741f8a3eef7fd6b56daca7a450d4ff4a9432a963a9486011`
  (base `splice33_gzip.sla` 42,189 lines,
  sha256 `06a73706f31d5bc92856d6b3c7297fafc532e726fdaa1445a8e57e61535f7bb8`;
  builder `build34_lzw.py`
  sha256 `2d981a0d2620ad0c74a714b48070383a5d69f77f50f3e5f006ed14b51e481730`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already in the
  base), 0 `@extern` dropped, 21 word-boundary `ptr` rewritten to
  `*GosError`; manifest `splice34_lzw.json`
  sha256 `8b67b1c4fc93a7bf7babcd63f0f5712c7da633704b1549fca064f6a504edb890`).
- Status: 34-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化). Installed 0.1.8 control fails
  with the known `UseAfterMove: raw` (expected, stale plugin).
  Single-file check fails as an R1 artefact (parse error at :513, the
  first struct literal of a sibling-defined type, `GoIoResult` —
  the identical text passes inside the splice).

## Public API (10)

Reader (Go `lzw.Reader`):

| fn | Go source |
|---|---|
| `go_lzw_new_reader(src: &Vec<u8>, order: i64, lit_width: i64) -> GosLzwReaderResult` | `lzw.NewReader` |
| `go_lzw_reader_read(r: &GosLzwReader, buf: &Vec<u8>, off: i64, n: i64) -> GoIoResult` | `(*Reader).Read` |
| `go_lzw_reader_close(r: &GosLzwReader) -> ptr` | `(*Reader).Close` |
| `go_lzw_reader_reset(r: &GosLzwReader, src: &Vec<u8>, order: i64, lit_width: i64) -> void` | `(*Reader).Reset` |

Writer (Go `lzw.Writer`):

| fn | Go source |
|---|---|
| `go_lzw_new_writer(order: i64, lit_width: i64) -> GosLzwWriterResult` | `lzw.NewWriter` |
| `go_lzw_writer_write(w: &GosLzwWriter, p: &Vec<u8>) -> GoIoResult` | `(*Writer).Write` |
| `go_lzw_writer_close(w: &GosLzwWriter) -> ptr` | `(*Writer).Close` |
| `go_lzw_writer_reset(w: &GosLzwWriter, order: i64, lit_width: i64) -> void` | `(*Writer).Reset` |
| `go_lzw_writer_bytes(w: &GosLzwWriter) -> Vec<u8>` | corpus accessor for the accumulated compressed bytes |

Demo (1):

| fn | Go source |
|---|---|
| `go_lzw_demo_roundtrip() -> GoIoResult` | corpus example (LSB + MSB roundtrips over 12,000 pseudo-random bytes, litWidth-2 roundtrip, 5 error paths) |

## Helpers (28, all `__go_lzw_*`)

- Predicates: `__go_lzw_is_nil`, `__go_lzw_is_eof`.
- Vec helpers: `__go_lzw_vec_slice_u8`, `__go_lzw_vec_append`,
  `__go_lzw_vec_eq`, `__go_lzw_zeros_u8`, `__go_lzw_zeros_i64`,
  `__go_lzw_zeros_u64`, `__go_lzw_min_i64`.
- Errors: `__go_lzw_err_invalid_code` (900110),
  `__go_lzw_err_unknown_order` (900111),
  `__go_lzw_err_lit_width` (900112),
  `__go_lzw_err_byte_too_large` (900113),
  `__go_lzw_err_closed` (900114),
  `__go_lzw_demo_mismatch_err` (plain error, no target id).
- Reader: `__go_lzw_new_reader_struct`, `__go_lzw_reader_init`,
  `__go_lzw_reader_read_lsb`, `__go_lzw_reader_read_msb`,
  `__go_lzw_reader_read_code`, `__go_lzw_reader_decode`.
- Writer: `__go_lzw_new_writer_struct`, `__go_lzw_writer_init`,
  `__go_lzw_writer_clear_table`, `__go_lzw_writer_write_lsb`,
  `__go_lzw_writer_write_msb`, `__go_lzw_writer_write_code`,
  `__go_lzw_writer_inc_hi`.

## Structs (5)

- `GosLzwReader` (src, pos, bits, n_bits, width, order, lit_width,
  err, clear, eof, hi, overflow, last, suffix, prefix, output, o,
  to_read, to_read_pos), `GosLzwReaderResult`,
  `GosLzwCodeResult` (code, err).
- `GosLzwWriter` (out, lit_width, order, n_bits, width, bits, hi,
  overflow, saved_code, err, table), `GosLzwWriterResult`.

## Constants (10)

- `GO_LZW_LSB` 0, `GO_LZW_MSB` 1, `GO_LZW_MAX_WIDTH` 12,
  `GO_LZW_INVALID_CODE` 65535, `GO_LZW_FLUSH_BUFFER` 4096,
  `GO_LZW_OUTPUT_SIZE` 8192, `GO_LZW_TABLE_SIZE` 16384,
  `GO_LZW_TABLE_MASK` 16383, `GO_LZW_MAX_CODE` 4095,
  `GO_LZW_WRITER_INVALID_CODE` 4294967295.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **77486** — decode hi > overflow (`panic("unreachable")`,
  Go reader.go).
- Reserved, not attached: 77487–77490.

## Error target ids (verified free corpus-wide)

- Live: **900110** "lzw: invalid code", **900111** "lzw: unknown
  order", **900112** "lzw: litWidth %d out of range", **900113**
  "lzw: input byte too large for the litWidth", **900114** "lzw:
  reader/writer is closed".
- Reserved, not attached: 900115–900119.
- Reused (not claimed here): `go_io_eof`, `go_io_err_unexpected_eof`.
