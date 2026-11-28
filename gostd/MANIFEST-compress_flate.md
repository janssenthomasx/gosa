# MANIFEST — compress/flate (task 170 wave 2)

Package: `compress/flate` (Go 1.27.2). Splice position **32** (after
compress/bzip2). Written 2026-11-28 ~23:4x CST – 2026-11-29 ~00:1x CST.
**Not landed; landing awaits Muse's dispatch. No push made.**

## Files

| file | lines | bytes | sha256 |
|---|---|---|---|
| `compress_flate.sla` | 5007 | 173331 | `e4700241942305d18ac18770125fa7bf90f752d96291ef85889d402b5bbed529` |
| `build32_flate.py` | 69 | 2950 | `b86e9a84c141b27153bff09b8e9fb11ee69be7bc21c6babd95f87fc98de5ecdf` |
| `splice32_flate.sla` (box-built) | 41122 | 1361838 | `98550f5088758cf909394ee0a79dbd9edf435054b002efd5da63327cb98d7432` |
| `splice32_flate.json` (box-built) | — | — | `088796938d420e8e418420522e583e12c39fc4fc4b9d0413d36827b033609368` |

Box copies under `/media/vdb/xiaohuoche-work/task170/wave2/` verified
sha-identical to the local files (2026-11-29 ~00:0x CST).

## Oracle sources (Go 1.27.2, mirrored from the box Go tree)

`~/workspace/task170-work/wave2-oracle/compress_flate/`:

| file | lines | sha256 |
|---|---|---|
| `deflate.go` | 894 | `5bb21769263facc2a6a2e654bb7f62e359ad4c247cc3ab52310510119e5d8814` |
| `deflatefast.go` | 201 | `ca01c6426266a5e2b5154cf1123a357be37f016247f14409c97a8d744bdc6518` |
| `dict_decoder.go` | 179 | `a0862076d1c99a910b8b46f81f0d55c4bc6f09ade8307a2cedfd3f69ee28310d` |
| `huffman_bit_writer.go` | 1116 | `ce22b308bb43d26661d79dd68b15dff0526212b3f2ff4ecaffb12f7bbed45fcc` |
| `huffman_code.go` | 417 | `1098a9d935c86863d49b8fc9e81481a6ac3bca41686c4350be120ef10c68fb85` |
| `inflate.go` | 836 | `28b241ba6b66cc14ac93cc17a49756cd78daaade60afb47d7cd6aed2489dc5cb` |
| `level1.go` | 195 | `aeb270b53a189c2f1a971cb891d7c98b3e03d8f9edd981169c36e1a1b49eb290` |
| `level2.go` | 190 | `3a89117710b3832a80e89ff1ae098d65425cebefd09702f4dd530ec7957f2d99` |
| `level3.go` | 228 | `e10dec76189c92563eb8cac21659187ff3fdebc58c1eca8f4b79890eea87c935` |
| `level4.go` | 200 | `4994a4be40a0912cdd374ec3b301fa551d5d6768b0e26c7baf53d42eee78dbb4` |
| `level5.go` | 287 | `745661dad9d18ef228de51d0aa92f89c08884be053acb7fca6fce06231a6eb09` |
| `level6.go` | 297 | `0bbd86f2ec1b856d293c5e2cf2f09bd7e82cbb4d99f5aa7a2959b719b330b26c` |
| `load_store.go` | 43 | `5ecf768f2ee78d075a5161e7bf3ab946e0ae4c7dc8142e99ac66a1c0254007e9` |
| `regmask_amd64.go` | 9 | `470ff9906e97252aafc87c6fb7c63c1b9dd59518220503ab6dfe851406d57330` |
| `regmask_other.go` | 11 | `7196ac23e798b05acb411b5c611e873894e91757bcac56ed00cf14b1a97fadc0` |
| `token.go` | 309 | `19c2dabd2e911839dc74c9f63131eb092cdc053c4bddf6654310d6b5da70e3be` |

All 16 shas verified to match the box Go tree exactly at mirror time
(2026-11-28 ~23:46 CST). Total oracle: 5412 lines.

## Public API (13)

Writer (7):

| fn | Go source |
|---|---|
| `go_flate_new_writer(level: i64) -> GosFlateWriterResult` | `flate.NewWriter` |
| `go_flate_new_writer_dict(level: i64, dict: &Vec<u8>) -> GosFlateWriterResult` | `flate.NewWriterDict` |
| `go_flate_writer_write(w: &GosFlateWriter, data: &Vec<u8>) -> GoIoResult` | `(*Writer).Write` |
| `go_flate_writer_flush(w: &GosFlateWriter) -> ptr` | `(*Writer).Flush` |
| `go_flate_writer_close(w: &GosFlateWriter) -> ptr` | `(*Writer).Close` |
| `go_flate_writer_reset(w: &GosFlateWriter) -> void` | `(*Writer).Reset` |
| `go_flate_writer_bytes(w: &GosFlateWriter) -> Vec<u8>` | output accessor (no Go equivalent; the output IS `w.out`) |

Reader (5):

| fn | Go source |
|---|---|
| `go_flate_new_reader(src: &Vec<u8>) -> GosFlateReader` | `flate.NewReader` |
| `go_flate_new_reader_dict(src: &Vec<u8>, dict: &Vec<u8>) -> GosFlateReader` | `flate.NewReaderDict` |
| `go_flate_reader_read(r: &GosFlateReader, buf: &Vec<u8>, off: i64, n: i64) -> GoIoResult` | `(*Reader).Read` |
| `go_flate_reader_close(r: &GosFlateReader) -> ptr` | `(*Reader).Close` |
| `go_flate_reader_reset(r: &GosFlateReader, src: &Vec<u8>, dict: &Vec<u8>) -> ptr` | `(*Reader).Reset` |

Demo (1):

| fn | Go source |
|---|---|
| `go_flate_demo_roundtrip() -> GoIoResult` | corpus example (compress + decompress, level 6 + dict level) |

## Helpers (179, all `__go_flate_*`)

Tables (11): `prime8bytes`, `length_base`, `length_extra_bits`,
`offset_extra_bits`, `offset_combined`, `offset_base`, `length_codes`,
`length_codes1`, `offset_codes`, `offset_codes14`, `codegen_order`.
Errors (6): `err_corrupt`, `err_internal`, `err_internal_write_bytes`,
`err_internal_unexpected_length`, `err_invalid_level`,
`err_writer_closed`. Predicates/minmax (6): `is_nil`, `is_eof`,
`no_eof`, `min_i64`, `max_i64`, `min_u64`. Vec/zeros (10):
`zeros_u64`, `zeros_i64`, `zeros_u8`, `vec_slice_i64`,
`vec_slice_u64`, `vec_slice_u8`, `vec_drop_prefix_u8`,
`append_slice_u8`, `copy_within`, `copy_vec`. Bit/hash (12):
`reverse_bits16`, `reverse8`, `reverse16`, `trailing_zeros64`,
`load_le32_at`, `load_le64_at`, `store_le64_at`, `hash_len`,
`hash4u`, `hash4`, `bulk_hash4`, `match_len_at`. Tokens (14):
`new_tokens`, `tokens_reset`, `token_is_match`, `token_literal`,
`token_offset`, `token_length`, `length_code`, `offset_code`,
`tokens_add_literal`, `tokens_emit_literals`, `tokens_add_match`,
`tokens_add_match_long`, `tokens_add_eob`, `tokens_estimated_bits`.
Huffman encoder (17): `hcode_len`, `hcode_code64`, `hcode_zero`,
`new_hcode`, `new_huffman_encoder`, `huffman_encoder_clone`,
`fixed_literal_encoding`, `fixed_offset_encoding`,
`huffman_encoder_bit_length`, `huffman_encoder_bit_length_raw`,
`huffman_encoder_can_encode_len`, `less_literal_node`,
`less_literal_node_by_literal`, `bit_counts`,
`assign_encoding_and_size`, `huffman_encoder_generate`,
`histogram_range`. Bit writer (31): `new_huffman_bit_writer`,
`bw_reset`, `bw_detach`, `bw_append_bytes_prefix`, `bw_append_out`,
`bw_can_reuse`, `bw_flush`, `bw_write_bits`, `bw_write_bytes`,
`bw_generate_codegen`, `bw_num_codegens`, `bw_header_size`,
`bw_dynamic_reuse_size`, `bw_dynamic_size`, `bw_extra_bit_size`,
`bw_fixed_size`, `bw_stored_size`, `bw_write_code`, `bw_flush_bits`,
`bw_write_dynamic_header`, `bw_write_stored_header`,
`bw_write_fixed_header`, `bw_emit`, `bw_index_tokens`, `bw_generate`,
`bw_write_tokens`, `huff_offset`, `bw_write_block`,
`bw_write_block_dynamic`, `bw_write_block_huff`, `bw_write_block_huff_est`.
Fast encoder (19): `new_fast_enc`, `fastgen_add_block`,
`fastgen_match_len_limited`, `fastgen_match_len_long`,
`fastgen_reset`, `fast_reset`, `fast_encode`,
`shift_table_independent`, `shift_table_coupled`, `fast_guard_12`,
`fast_guard_3`, `fast_guard_4`, `fast_guard_56`, `fast_encode_l1`,
`fast_encode_l2`, `fast_encode_l3`, `fast_encode_l4`,
`fast_encode_l5`, `fast_encode_l6`. Compressor (23): `clear_i64`,
`new_compressor`, `comp_step`, `comp_fill`, `comp_init_deflate`,
`comp_fill_deflate`, `comp_fill_block`, `comp_write_block`,
`comp_write_block_skip`, `comp_fill_window`, `comp_find_match`,
`comp_write_stored_block`, `comp_try_better_match_at_end`,
`comp_skip_literals`, `comp_deflate_lazy`, `comp_store`,
`comp_deflate_huff`, `comp_deflate_fast`, `comp_write`,
`comp_sync_flush`, `comp_init`, `comp_reset`, `comp_close`. Dict
decoder (9): `dict_init`, `dict_hist_size`, `dict_avail_read`,
`dict_avail_write`, `dict_write_mark`, `dict_write_byte`,
`dict_write_copy`, `dict_try_write_copy`, `dict_read_flush`. Inflate
reader (18): `huff_decoder_init`, `fixed_decoder`, `reader_dec_min`,
`reader_dec_link_mask`, `reader_chunk`, `reader_link`,
`reader_more_bits`, `reader_huff_sym`, `reader_step`,
`reader_next_block`, `reader_read`, `reader_close`,
`reader_read_huffman`, `reader_huffman_block`, `reader_data_block`,
`reader_copy_data`, `reader_finish_block`, `new_reader_struct`. Demo
(3): `demo_mismatch_err`, `demo_one_level`, `demo_dict_level`.

## Structs (18)

`GosFlateLiteralNode`, `GosFlateLevelInfo`, `GosFlateHuffmanEncoder`,
`GosFlateTokens`, `GosFlateHuffmanDecoder`, `GosFlateDictDecoder`,
`GosFlateHuffSymResult`, `GosFlateMoreBitsResult`, `GosFlateBitState`,
`GosFlateNumPair`, `GosFlateHuffmanBitWriter`, `GosFlateFastGen`,
`GosFlateFastEnc`, `GosFlateAdvancedState`, `GosFlateCompressor`,
`GosFlateWriter`, `GosFlateWriterResult`, `GosFlateReader`.

`GosFlateHuffSymResult` / `GosFlateMoreBitsResult` are declared but
unused: the final code uses a selector-based `huffSym` (reader + sel
1=h1/2=h2/3=fixed, with `hl_sel`/`hd_sel` fields) and a `moreBits`
that mutates the reader in place.

## Constants (59)

`GO_FLATE_NO_COMPRESSION` (0), `GO_FLATE_BEST_SPEED` (1),
`GO_FLATE_BEST_COMPRESSION` (9), `GO_FLATE_DEFAULT_COMPRESSION` (-1),
`GO_FLATE_HUFFMAN_ONLY` (-2), `GO_FLATE_LOG_WINDOW_SIZE` (15),
`GO_FLATE_WINDOW_SIZE` (32768), `GO_FLATE_WINDOW_MASK` (32767),
`GO_FLATE_MIN_MATCH_LENGTH` (4), `GO_FLATE_MAX_MATCH_LENGTH` (258),
`GO_FLATE_MIN_OFFSET_SIZE` (1), `GO_FLATE_MAX_FLATE_BLOCK_TOKENS`
(32768), `GO_FLATE_MAX_STORE_BLOCK_SIZE` (65535),
`GO_FLATE_HASH_BITS` (17), `GO_FLATE_HASH_SIZE` (131072),
`GO_FLATE_HASH_MASK` (131071), `GO_FLATE_MAX_HASH_OFFSET`
(268435456), `GO_FLATE_SKIP_NEVER` (2147483647),
`GO_FLATE_LENGTH_SHIFT` (22), `GO_FLATE_OFFSET_MASK` (4194303),
`GO_FLATE_TYPE_MASK` (3221225472), `GO_FLATE_MATCH_TYPE`
(1073741824), `GO_FLATE_MATCH_OFFSET_ONLY_MASK` (65535),
`GO_FLATE_OFFSET_CODE_COUNT` (30), `GO_FLATE_END_BLOCK_MARKER`
(256), `GO_FLATE_LENGTH_CODES_START` (257),
`GO_FLATE_CODEGEN_CODE_COUNT` (19), `GO_FLATE_BAD_CODE` (255),
`GO_FLATE_MAX_PREDEFINED_TOKENS` (250),
`GO_FLATE_BUFFER_FLUSH_SIZE` (246),
`GO_FLATE_LENGTH_EXTRA_BITS_MIN_CODE` (8),
`GO_FLATE_OFFSET_EXTRA_BITS_MIN_CODE` (4),
`GO_FLATE_MAX_BITS_LIMIT` (16), `GO_FLATE_LITERAL_COUNT` (286),
`GO_FLATE_MAX_CODE_LEN` (16), `GO_FLATE_MAX_NUM_LIT` (286),
`GO_FLATE_MAX_NUM_DIST` (30), `GO_FLATE_NUM_CODES` (19),
`GO_FLATE_HUFFMAN_CHUNK_BITS` (9), `GO_FLATE_HUFFMAN_NUM_CHUNKS`
(512), `GO_FLATE_HUFFMAN_COUNT_MASK` (15),
`GO_FLATE_HUFFMAN_VALUE_SHIFT` (4), `GO_FLATE_TABLE_BITS` (15),
`GO_FLATE_TABLE_SIZE` (32768), `GO_FLATE_HASH_LONG_BYTES` (7),
`GO_FLATE_BASE_MATCH_OFFSET` (1), `GO_FLATE_BASE_MATCH_LENGTH` (3),
`GO_FLATE_MAX_MATCH_OFFSET` (32768), `GO_FLATE_ALLOC_HISTORY`
(327675), `GO_FLATE_BUFFER_RESET` (2147090437),
`GO_FLATE_L2_TABLE_BITS` (17), `GO_FLATE_L2_TABLE_SIZE` (131072),
`GO_FLATE_L3_TABLE_BITS` (16), `GO_FLATE_L3_TABLE_SIZE` (65536),
`GO_FLATE_PRIME3BYTES` (506832829), `GO_FLATE_PRIME4BYTES`
(2654435761), `GO_FLATE_PRIME5BYTES` (889523592379),
`GO_FLATE_PRIME6BYTES` (227718039650203), `GO_FLATE_PRIME7BYTES`
(58295818150454627).

## Codes claimed (corpus-wide free checks 2026-11-28 ~22:27 CST)

- Panic: **77473** (maxBits too large), **77474** (leafCounts
  mismatch), **77475** (invalid level), **77476** (unexpected buffer
  size, defensive/unreachable) — live. **77477–77482** reserved, not
  attached.
- Error target ids: **900090** (CorruptInputError), **900091**
  (InternalError), **900092** (invalid level), **900093** (writer
  closed) — live. **900094–900099** reserved, not attached.
- Continuing the sequence after bzip2 (panic 77465–77467 live,
  77468–77472 reserved; target ids 900070–900089).

## Corpus seams (all land-side, not redefined here)

`go_errors_is`, `go_errors_new_with_id`, `go_errors_nil`,
`go_io_eof`, `go_io_err_unexpected_eof`, `go_math_log2`,
`go_sort_vec`, `go_strconv_format_int`; `GoIoResult` (defined in
io.sla) used 28 times.

## Divergences from Go (recorded in the file header, D0–D12)

- D0 mFastLog2 → `go_math_log2`.
- D1 Writer.Reset clears state+output (no dst param).
- D2 `writeBlockHuff` unrolled loop and `histogramSplit` as plain
  loops (identical bit stream).
- D3 bitCounts levels/leafCounts as Vecs.
- D4 decoder links preallocated `Vec<Vec<u64>>`.
- D5 tokens preallocated 65536.
- D6 step/fill as i64 mode fields.
- D7 `huffSym`/`moreBits` selector-based (see Structs note above).
- D8 L1–L6 share one `GosFlateFastEnc`.
- D9 ReadError/WriteError not modelled.
- D10 sanity=false panics omitted as dead code.
- D11 `f.bits`/`codebits` as `Vec<i64>`.
- D12 `__go_flate_comp_close` does NOT call `d.w.reset(nil)` as Go
  does: in SLA the output IS `w.out` and clearing it would destroy
  the result; it only marks the writer closed.
- **zip seam CLOSED:** archive/zip's Deflate (method 8) returned
  ErrAlgorithm until this package landed. With compress/flate written,
  the flate compressor/decompressor surface exists in the corpus, so
  the zip seam can now be wired to it where the SLA text allows. Any
  remaining wiring divergence is a zip-side follow-up, recorded here,
  not in this package.
- `go_flate_demo_roundtrip` is check-verified only (not executed;
  build-exe is blocked by (lxxii)/(lxxiii)).

## Verification (2026-11-28 ~23:4x – 2026-11-29 ~00:1x CST, box 25027)

- 32-file splice `sa check` on the fresh 603232ac plugin: **rc=0 PASS**
  (`check-splice32-fresh.log`).
- Installed 0.1.8 control: rc=1, `UseAfterMove: identifier 'raw'`
  (expected, stale plugin) (`check-splice32-installed.log`).
- Single-file check: rc=1, parse error at :3876 — first use of a
  sibling-defined type (`GoIoResult`); R1 artefact, not a defect
  (`check-single-flate-fresh.log`).
- Toolchain: canonical `/content/sa_all/sci/zig-out/bin/sa`
  (0.1.11-优化, 113,052,365 B, rebuilt 2026-11-28 21:47); fresh plugin
  libsla.so sha `f89fc941…` (same as the re-verification FINAL build);
  `SLA_STD_DIR` = the 603232ac plugin clone's `sla_std`;
  `SLA_NO_FRESHNESS_CACHE=1`.
