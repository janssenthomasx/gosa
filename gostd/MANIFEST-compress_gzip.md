# MANIFEST — compress/gzip (task 170, wave 2, splice position 33)

- File: `compress_gzip.sla` — **1,068 lines, 40,171 B**
- sha256: `87057bbeb355e07265bdfa9cccced510f55acd38ecc3e2d783fa3a91fa6d866a`
- Oracle: Go 1.27.2 `compress/gzip` — `gzip.go` (258 lines,
  sha256 `15564f213c583a22e79da0611c173c28ead54fa6651ad9bc7797938048e77ba0`)
  and `gunzip.go` (290 lines,
  sha256 `5886344b7fd61358d430872ab735653b16a314c87dab1f0bde4d8d9db0381ec4`),
  mirrored under `wave2-oracle/compress_gzip/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/compress/gzip/`,
  box 25027) on 2026-11-29 ~00:3x CST.
- Splice: `splice33_gzip.sla` — **42,189 lines**,
  sha256 `06a73706f31d5bc92856d6b3c7297fafc532e726fdaa1445a8e57e61535f7bb8`
  (base `splice32_flate.sla` 41,122 lines,
  sha256 `98550f5088758cf909394ee0a79dbd9edf435054b002efd5da63327cb98d7432`;
  builder `build33_gzip.py`
  sha256 `9cd1c74db73e8060e907fa02a6f51941d9624433e1721e4435cb25b49fbb96a1`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already in the
  base), 0 `@extern` dropped, 25 word-boundary `ptr` rewritten to
  `*GosError`; manifest `splice33_gzip.json`
  sha256 `9e71f9b6e5f215a010a69912f6fd9375311a6e2bdfeeb8f76bd494ee87c7e098`).
- Status: 33-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化). Installed 0.1.8 control fails
  with the known `UseAfterMove: raw` (expected, stale plugin).
  Single-file check fails as an R1 artefact (parse error at :407, the
  first struct literal of a sibling-defined type, `GosFlateWriter` —
  the identical text passes inside the splice).

## Public API (14)

Writer (Go `gzip.Writer`):

| fn | Go source |
|---|---|
| `go_gzip_new_writer() -> GosGzipWriterResult` | `gzip.NewWriter` |
| `go_gzip_new_writer_level(level: i64) -> GosGzipWriterResult` | `gzip.NewWriterLevel` |
| `go_gzip_new_writer_header(level: i64, h: &GosGzipHeader) -> GosGzipWriterResult` | corpus convenience (Go has no such constructor; callers set `w.Header` before the first Write) |
| `go_gzip_writer_write(w: &GosGzipWriter, data: Vec<u8>) -> GoIoResult` | `(*Writer).Write` |
| `go_gzip_writer_flush(w: &GosGzipWriter) -> ptr` | `(*Writer).Flush` |
| `go_gzip_writer_close(w: &GosGzipWriter) -> ptr` | `(*Writer).Close` |
| `go_gzip_writer_reset(w: &GosGzipWriter) -> void` | `(*Writer).Reset` (no destination: the output IS `w.out`, see D0) |
| `go_gzip_writer_bytes(w: &GosGzipWriter) -> Vec<u8>` | corpus accessor for the accumulated member bytes |

Reader (Go `gzip.Reader`):

| fn | Go source |
|---|---|
| `go_gzip_new_reader(src: &Vec<u8>) -> GosGzipReaderResult` | `gzip.NewReader` |
| `go_gzip_reader_reset(r: &GosGzipReader, src: &Vec<u8>) -> ptr` | `(*Reader).Reset` |
| `go_gzip_reader_multistream(r: &GosGzipReader, ok: bool) -> void` | `(*Reader).Multistream` |
| `go_gzip_reader_read(r: &GosGzipReader, buf: &Vec<u8>, off: i64, n: i64) -> GoIoResult` | `(*Reader).Read` |
| `go_gzip_reader_close(r: &GosGzipReader) -> ptr` | `(*Reader).Close` |

Demo (1):

| fn | Go source |
|---|---|
| `go_gzip_demo_roundtrip() -> GoIoResult` | corpus example (level-6 roundtrip + multistream + 4 error paths) |

## Helpers (29, all `__go_gzip_*`)

Predicates (3): `is_nil`, `is_eof`, `no_eof`. Little-endian (4):
`le_u16`, `le_u32`, `put_u16`, `put_u32`. Vec (3): `vec_slice_u8`,
`vec_append`, `vec_eq`. Header (1): `empty_header`. Errors (6):
`err_checksum`, `err_header`, `err_level`, `err_extra_too_large`,
`err_non_latin1`, `err_closed` (reuses the flate writer-closed error,
target 900093). Writer (3): `write_string`, `write_header`,
`drain_flate`. Reader (6): `new_reader_struct`, `read_byte`,
`read_full`, `read_string`, `read_header`, `check_trailer`. Demo (3):
`demo_mismatch_err`, `demo_name`, `demo_comment`.

## Structs (7)

`GosGzipHeader`, `GosGzipWriter`, `GosGzipWriterResult`,
`GosGzipReader`, `GosGzipReaderResult`, `GosGzipHeaderResult`,
`GosGzipByteResult`.

## Constants (16)

`GO_GZIP_NO_COMPRESSION` (0), `GO_GZIP_BEST_SPEED` (1),
`GO_GZIP_BEST_COMPRESSION` (9), `GO_GZIP_DEFAULT_COMPRESSION` (-1),
`GO_GZIP_HUFFMAN_ONLY` (-2), `GO_GZIP_ID1` (31), `GO_GZIP_ID2`
(139), `GO_GZIP_DEFLATE` (8), `GO_GZIP_FLAG_TEXT` (1),
`GO_GZIP_FLAG_HDR_CRC` (2), `GO_GZIP_FLAG_EXTRA` (4),
`GO_GZIP_FLAG_NAME` (8), `GO_GZIP_FLAG_COMMENT` (16),
`GO_GZIP_OS_UNKNOWN` (255), `GO_GZIP_MAX_EXTRA` (65535),
`GO_GZIP_MAX_HEADER_STRING` (512).

## Codes claimed (corpus-wide free checks 2026-11-29 ~00:2x CST)

- Panic: **none live** — this package has no panic sites.
  **77483–77485** reserved, not attached.
- Error target ids: **900100** (ErrChecksum, "gzip: invalid
  checksum"), **900101** (ErrHeader, "gzip: invalid header"),
  **900102** (invalid compression level), **900103** (Extra data is
  too large), **900104** (non-Latin-1 header string) — live.
  **900105–900109** reserved, not attached.
- Continuing the sequence after flate (panic 77473–77476 live,
  77477–77482 reserved; target ids 900090–900093 live, 900094–900099
  reserved). The writer-closed error reuses flate's target 900093
  (`__go_flate_err_writer_closed`).

## Corpus seams (all land-side, not redefined here)

`go_errors_new`, `go_errors_new_with_id`, `go_errors_nil`,
`go_errors_is`, `go_io_eof`, `go_io_err_unexpected_eof`,
`go_crc32_ieee_table`, `go_crc32_checksum_ieee`,
`go_crc32_update`, `go_strconv_itoa`, `go_time_unix`,
`go_time_unix_sec`, `go_time_after`; `GoIoResult`, `GoIoBytes`
(defined in io.sla); `GosFlateWriter`, `GosFlateReader`,
`go_flate_new_writer`, `go_flate_writer_write/flush/close/reset/bytes`,
`go_flate_new_reader`, `go_flate_reader_read/reset/close`,
`__go_flate_new_compressor`, `__go_flate_err_writer_closed`
(defined in compress/flate.sla).

## Divergences from Go (recorded in the file header, D0–D6)

- D0 Writer.Reset takes no destination (Go `Reset(w)` switches the
  underlying writer); the SLA writer owns its output buffer, so
  Reset clears state and output, keeps the level, and reuses the
  flate compressor (Go's `init` reuses it too).
- D1 The writer output is accumulated in `w.out` and exposed by
  `go_gzip_writer_bytes`; Go writes to the underlying `io.Writer`.
  The flate bytes are drained into `w.out` after each flate op
  (`flate_mark` tracks how much was already copied).
- D2 Header strings are `Vec<u8>`; `writeString` only rejects a NUL
  byte (a `u8` cannot exceed 0xff, so the Latin-1 range check is
  vacuous); `readString` keeps bytes as Latin-1 (no UTF-8 conversion
  of bytes > 0x7f, which Go does via rune decoding).
- D3 `Reader.Read` takes `(buf, off, n)` like the corpus flate
  reader (Go takes a `[]byte` slice); multistream concatenation is
  handled inside the read loop exactly as in Go.
- D4 No bufio: header/trailer bytes are read straight from the
  input `Vec<u8>` at `r.pos` (`readFull`/`readByte` helpers); the
  flate decompressor runs on a slice starting at `deflate_start`.
- D5 `time.Time` is `GoTime`; MTIME is written iff ModTime is after
  the epoch (`go_time_after`), read back via `go_time_unix(t, 0)`
  iff `t > 0`, else the zero time.
- D6 The gzip writer creates its flate compressor lazily at the
  first Write (after the header), exactly as in Go; the flate level
  constants are copied from the flate package (Go copies them too,
  so gzip importers need not import flate).
- `go_gzip_demo_roundtrip` is check-verified only (not executed;
  build-exe is blocked by (lxxii)/(lxxiii)).

## Verification (2026-11-29 ~00:3x–01:0x CST, box 25027)

- 33-file splice `sa check` on the fresh 603232ac plugin: **rc=0 PASS**
  (`check-splice33-fresh.log`, sha256 `4cc47744…`).
- Installed 0.1.8 control: rc=1, `UseAfterMove: identifier 'raw'`
  (expected, stale plugin) (`check-splice33-installed.log`, sha256
  `46bfe001…`).
- Single-file check: rc=1, parse error at :407 — first struct
  literal of a sibling-defined type (`GosFlateWriter`); R1 artefact,
  not a defect: the identical text passes inside the splice
  (`check-single-gzip-fresh.log`, sha256 `e537b31b…`).
- Toolchain: canonical `/content/sa_all/sci/zig-out/bin/sa`
  (0.1.11-优化, 113,052,365 B, rebuilt 2026-11-28 21:47); fresh plugin
  libsla.so sha `f89fc941…` (same as the re-verification FINAL build,
  both in the 603232ac clone and in the wave-2 iso-home);
  `SLA_STD_DIR` = the 603232ac plugin clone's `sla_std`;
  `SLA_NO_FRESHNESS_CACHE=1`.
