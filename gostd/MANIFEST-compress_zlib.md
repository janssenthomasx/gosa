# MANIFEST — compress/zlib (task 170, wave 2, splice position 35)

- File: `compress_zlib.sla` — **881 lines, 33,175 B**
- sha256: `1569d72e03c52ba1ff4d9338dfb364e23df560472e6213ef64800441a76c2683`
- Oracle: Go 1.27.2 `compress/zlib` — `reader.go` (181 lines,
  sha256 `4c669325ef280fa8dba1878b667577bb0229c0f1b91b98c2dea9165b9430254c`)
  and `writer.go` (205 lines,
  sha256 `431b74cbb248b4399fbcc43df0055b06c73978f16734f99cd57f6ec631b34df5`),
  mirrored under `wave2-oracle/compress_zlib/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/compress/zlib/`,
  box 25027) on 2026-11-29 ~01:5x CST.
- Splice: `splice35_zlib.sla` — **44,056 lines**,
  sha256 `1ab2f549fe0a1e9323dca14cd96f318069968c78efb7a2ffd3bbfe7c0cc132f0`
  (base `splice34_lzw.sla` 43,176 lines,
  sha256 `45b1276373bfb444741f8a3eef7fd6b56daca7a450d4ff4a9432a963a9486011`;
  builder `build35_zlib.py`
  sha256 `3013fc33ef73c4446a3f2d75aa83b9c1f9f6d532345960353402d5554a52cfb7`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already in the
  base), 0 `@extern` dropped, 22 word-boundary `ptr` rewritten to
  `*GosError`; manifest `splice35_zlib.json`
  sha256 `13aa8bfd75a376916147c89a97aa8dc6e5c89a07bc9acb04c84e52542dfe52f0`).
- Status: 35-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化). Installed 0.1.8 control fails
  with the known `UseAfterMove: raw` (expected, stale plugin).
  Single-file check fails as an R1 artefact (parse error at :349, the
  first struct literal of a sibling-defined type, `GosFlateWriter`
  nested in the `GosZlibWriter` literal — the identical text passes
  inside the splice).

## Public API (14)

Writer (Go `zlib.Writer`):

| fn | Go source |
|---|---|
| `go_zlib_new_writer() -> GosZlibWriterResult` | `zlib.NewWriter` |
| `go_zlib_new_writer_level(level: i64) -> GosZlibWriterResult` | `zlib.NewWriterLevel` |
| `go_zlib_new_writer_level_dict(level: i64, dict: &Vec<u8>) -> GosZlibWriterResult` | `zlib.NewWriterLevelDict` |
| `go_zlib_writer_write(w: &GosZlibWriter, data: Vec<u8>) -> GoIoResult` | `(*Writer).Write` |
| `go_zlib_writer_flush(w: &GosZlibWriter) -> ptr` | `(*Writer).Flush` |
| `go_zlib_writer_close(w: &GosZlibWriter) -> ptr` | `(*Writer).Close` |
| `go_zlib_writer_reset(w: &GosZlibWriter) -> void` | `(*Writer).Reset` |
| `go_zlib_writer_bytes(w: &GosZlibWriter) -> Vec<u8>` | corpus accessor for the accumulated compressed bytes |

Reader (Go `zlib.Reader`):

| fn | Go source |
|---|---|
| `go_zlib_new_reader(src: &Vec<u8>) -> GosZlibReaderResult` | `zlib.NewReader` |
| `go_zlib_new_reader_dict(src: &Vec<u8>, dict: &Vec<u8>) -> GosZlibReaderResult` | `zlib.NewReaderDict` |
| `go_zlib_reader_read(r: &GosZlibReader, buf: &Vec<u8>, off: i64, n: i64) -> GoIoResult` | `(*Reader).Read` |
| `go_zlib_reader_close(r: &GosZlibReader) -> ptr` | `(*Reader).Close` |
| `go_zlib_reader_reset(r: &GosZlibReader, src: &Vec<u8>, dict: &Vec<u8>) -> ptr` | `(*Reader).Reset` |

Demo (1):

| fn | Go source |
|---|---|
| `go_zlib_demo_roundtrip() -> GoIoResult` | corpus example (level-6 roundtrip over 1,456 bytes, dict roundtrip, level-1 header check, 6 error paths) |

## Helpers (26, all `__go_zlib_*`)

- Predicates: `__go_zlib_is_nil`, `__go_zlib_is_eof`,
  `__go_zlib_no_eof`.
- Big-endian helpers: `__go_zlib_be_u16`, `__go_zlib_be_u32`,
  `__go_zlib_put_be_u32`.
- Vec helpers: `__go_zlib_vec_slice_u8`, `__go_zlib_vec_append`,
  `__go_zlib_vec_eq`.
- Adler-32: `__go_zlib_adler32_update`, `__go_zlib_adler32`.
- Errors: `__go_zlib_err_checksum` (900120),
  `__go_zlib_err_dictionary` (900121),
  `__go_zlib_err_header` (900122),
  `__go_zlib_err_level` (900123),
  `__go_zlib_err_closed` (reuses flate's 900093),
  `__go_zlib_demo_mismatch_err` (plain error, no target id).
- Writer: `__go_zlib_write_header`, `__go_zlib_drain_flate`.
- Reader: `__go_zlib_new_reader_struct`, `__go_zlib_read_full`,
  `__go_zlib_read_header`, `__go_zlib_check_trailer`.
- Demo: `__go_zlib_demo_data`, `__go_zlib_demo_dict`,
  `__go_zlib_demo_wrong_dict`.

## Structs (4)

- `GosZlibWriter` (level, dict, wrote_header, closed, out,
  compressor, has_compressor, flate_mark, digest, err),
  `GosZlibWriterResult`.
- `GosZlibReader` (src, pos, decompressor, has_decompressor,
  deflate_start, digest, err), `GosZlibReaderResult`.

## Constants (9)

- `GO_ZLIB_NO_COMPRESSION` 0, `GO_ZLIB_BEST_SPEED` 1,
  `GO_ZLIB_BEST_COMPRESSION` 9, `GO_ZLIB_DEFAULT_COMPRESSION` -1,
  `GO_ZLIB_HUFFMAN_ONLY` -2 (copied from flate, as Go does).
- `GO_ZLIB_DEFLATE` 8, `GO_ZLIB_MAX_WINDOW` 7,
  `GO_ZLIB_ADLER_MOD` 65521, `GO_ZLIB_CMF` 120.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **77491** — writeHeader level switch default
  (`panic("unreachable")`, Go writer.go).
- Reserved, not attached: 77492–77495.

## Error target ids (verified free corpus-wide)

- Live: **900120** "zlib: invalid checksum", **900121** "zlib:
  invalid dictionary", **900122** "zlib: invalid header",
  **900123** "zlib: invalid compression level: %d".
- Reserved, not attached: 900124–900129.
- Reused (not claimed here): `go_io_eof`,
  `go_io_err_unexpected_eof`, flate's writer-closed error (900093).
