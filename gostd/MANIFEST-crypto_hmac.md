# MANIFEST — crypto/hmac (task 170, wave 2, splice position 49)

- File: `crypto_hmac.sla` — **984 lines, 50,732 B**
- sha256: `cd1c0bb2dfe0006155274efd624877152f4201e24af3e5bd18d2ec7ac6ea454f`
- Oracle: Go 1.27.2 `crypto/hmac` — `hmac.go` (65 lines,
  sha256 `91ce21eb1c6889f5e30ac98fcf2846d5c75e76cf3aa9ea9a74f9724a49b10d20`),
  mirrored under `wave2-oracle/crypto_hmac/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/hmac/`,
  box 25027) on 2026-11-29 ~10:5x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (1 file, 65 lines; test files were not mirrored as
  oracle sources — the RFC 2202 / RFC 4231 vectors in
  `hmac_test.go` were reproduced by the mimic program
  instead). `hmac.go` itself delegates to
  `crypto/internal/fips140/hmac` (not mirrored as an
  oracle source: it is an internal implementation
  package, not part of the `crypto/hmac` API surface;
  the RFC 2104 algorithm is implemented by reusing
  the landed generic HMAC `__go_hkdf_hmac` and checked
  against Go's observable behaviour). The Go mimic
  program `gohmac-mimic.go` (113 lines,
  sha256 `035e3d3d221d1ed2ca1d77af05f054d2f74fbc91ee8973c93a67b8e8c335c1d7`)
  calls Go's real `hmac.New` / `Write` / `Sum` /
  `Reset` on the RFC 2202 cases 1–7 (SHA-1), the RFC
  4231 cases 1–7 (SHA-256, SHA-512), the chunked-Write
  / Sum-twice / Reset streaming checks, and the
  empty-key / empty-message cases; its output
  `gohmac-mimic.out` (31 lines,
  sha256 `b939cf42ad38c63bbe5510e3b64b9a6ffc8be800edf8c46a6d2d9e275461bf35`)
  is the oracle record (see WAVE2-CRYPTO-HMAC-170.md).
  The Python model `hmac_model.py` (144 lines,
  sha256 `8312f4bf5b59d66bce00e05ad1112ab143532e96b8d9d9566a3865ddb8a5cd2d`)
  re-implements HMAC over hashlib.hmac and reproduces
  every Go vector: MIMIC-ALL-OK (31 checks, 0
  failures); it also generates the demo vectors
  (`hmac_vecs.sla`, 40 leaf fns).
- Splice: `splice49_hmac.sla` — **62,376 lines**,
  sha256 `b63f3bb42e171a75f94f5848a8813794bd0bc0e39d845e1c5bfe5dfd57953fb1`
  (base `splice48_hkdf.sla` 61,392 lines,
  sha256 `646b80934b2923bc2d19b857e558160c680d93235e27d86bd98d37f11e94d0b2`;
  builder `build49_hmac.py` (71 lines)
  sha256 `3a76b6a9532e7b9dc469559a809469395eba2033b904cf0f14a519cdd227c877`;
  transforms: 0 `@import` dropped, 0 `@extern` dropped,
  5 word-boundary `ptr` rewritten (2 `err: ptr` fields
  + 3 `-> ptr` returns); the `ptr` -> `*GosError`
  rewrite is the ①-fix aftermath (errors.sla now uses
  `*GosError` throughout; see WAVE2-CRYPTO-HMAC-170.md);
  manifest `splice49_hmac.json`
  sha256 `5b8d6f7e62390508a1588455bbf735afece81ef6e7c55770fa199fc039ea0b6c`).
- Status: 49-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), first try, **0 fix iterations**
  (see WAVE2-CRYPTO-HMAC-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin; log sha
  `46bfe001…` — byte-identical to the dsa/ecdh/ecdsa/ed25519/
  elliptic/hkdf batches' installed controls). Single-file check stops at
  `Undefined call: go_errors_new_with_id` (errors.sla seam
  artefact, same class as R1: the helper is defined in
  errors.sla, not in this file; reconciled in three steps
  in the report) — a single-file-only artefact, not a
  defect. The splice is the acceptance check and it passes.

## Public API (8 API + 5 demos)

The hash is selected by Go crypto.Hash id (crypto.sla
consts: GO_CRYPTO_SHA1 = 3, GO_CRYPTO_SHA256 = 5,
GO_CRYPTO_SHA512 = 7). Only SHA-1 / SHA-256 / SHA-512
are supported; any other id returns error 900251.
Returns are result structs with an `err: ptr` field
(local spelling; the splice builder rewrites it to
`*GosError`), nil = `go_errors_nil()` — the io.sla /
aes.sla / dsa.sla / ecdh.sla / ecdsa.sla / ed25519.sla /
elliptic.sla / hkdf.sla discipline:

| fn | Go source |
|---|---|
| `go_crypto_hmac_new(hash_id: i64, key: &Vec<u8>) -> GosHmacResult` | `hmac.New` |
| `go_crypto_hmac_write(h: &GosHmac, data: &Vec<u8>) -> ptr` | `h.Write` |
| `go_crypto_hmac_sum(h: &GosHmac) -> GosHmacBytesResult` | `h.Sum(nil)` |
| `go_crypto_hmac_reset(h: &GosHmac) -> void` | `h.Reset` |
| `go_crypto_hmac_size(hash_id: i64) -> i64` | `h.Size()` |
| `go_crypto_hmac_block_size(hash_id: i64) -> i64` | `h.BlockSize()` |
| `go_crypto_hmac_compute(hash_id: i64, key: &Vec<u8>, msg: &Vec<u8>) -> GosHmacBytesResult` | one-shot convenience (New + Write + Sum) |
| `go_crypto_hmac_equal(a: &Vec<u8>, b: &Vec<u8>) -> bool` | `hmac.Equal` |
| `go_crypto_hmac_demo_rfc2202() -> bool` | demo: RFC 2202 cases 1–7 (SHA-1), Go vectors |
| `go_crypto_hmac_demo_rfc4231_256() -> bool` | demo: RFC 4231 cases 1–7 (SHA-256), Go vectors |
| `go_crypto_hmac_demo_rfc4231_512() -> bool` | demo: RFC 4231 cases 1–7 (SHA-512), Go vectors |
| `go_crypto_hmac_demo_streaming() -> bool` | demo: chunked Write, Sum twice, Reset, sizes, empty key/msg |
| `go_crypto_hmac_demo_errors() -> bool` | demo: unsupported hash + Equal |

## Helpers (48, all `__go_hmac_*` except the reused splice helpers)

- Error message (byte-built, 1 message + 1 err fn,
  inline in this file): `__go_hmac_msg_unsupported_hash`
  ("hmac: unsupported hash", 22 bytes, corpus-chosen:
  Go's HMAC has no unsupported-hash error — it takes a
  hash constructor). The `__go_hmac_err_unsupported_hash`
  builder returns `go_errors_new_with_id(msg, id)`
  (target id 900251). Its byte count was verified by
  decoding the pushed bytes before the build.
- Hash selection: `__go_hmac_is_supported`
  (SHA-1/SHA-256/SHA-512).
- Demo helpers: `__go_hmac_demo_compute_eq` /
  `__go_hmac_demo_sum_eq` (call one public fn, assert
  nil error + `go_bytes_equal` against the expected
  vector); `__go_hmac_chunk_hi` / `__go_hmac_chunk_there`
  / `__go_hmac_chunk_dd` (chunk builders for the
  streaming demos).
- Demo vectors (40 leaf fns, `hmac_vecs.sla`,
  430 lines, sha256 `dee7ec247bf37b8910780f10da6c486ce90625813a5ae65d1d242fc72f5d3081`,
  generated by `hmac_model.py` from
  `gohmac-mimic.out`): per RFC case, `key` / `data`
  (inputs) and `mac_sha1_*` / `mac_sha256_*` /
  `mac_sha512_*` (expected outputs); cases 6/7 have
  both the 80-byte RFC 2202 key and the 131-byte RFC
  4231 key; the empty-key / empty-message / both-empty
  SHA-256 MACs.
- Reused from the splice (not re-implemented):
  `__go_hkdf_hmac` (generic HMAC, RFC 2104),
  `__go_hkdf_hash_size` (20/32/64),
  `__go_hkdf_block_size` (64, 128 for SHA-512),
  `__go_dsa_clone_u8`, `go_bytes_equal`,
  `go_errors_nil` / `go_errors_new_with_id` /
  `go_errors_target_id`, `GO_CRYPTO_SHA1` /
  `GO_CRYPTO_SHA256` / `GO_CRYPTO_SHA512` /
  `GO_CRYPTO_MD5` / `GO_CRYPTO_SHA224` /
  `GO_CRYPTO_SHA384` (crypto.sla).

## Codes claimed

- Panics LIVE: none. Reserved: 77564–77567.
- Error target ids LIVE: 900251 unsupported hash.
  Reserved: 900252–900255.
- Collision check: grepped the staging dir + wave2
  for 77564–77567 and 900251–900255 — no other package
  claims them (the only hits are this file, its
  manifest, and splice49, which contains this file).
  (Beware the false positive in the i64-max literal
  9223372036854775807, whose digit runs include
  77580/77572 — neither is a claimed code.)

## Counts

- 61 fns total: 13 `go_crypto_hmac_*` (8 public API +
  5 demos), 48 `__go_hmac_*` (8 in the body + 40
  generated vector leaf fns).
- 3 structs: `GosHmac`, `GosHmacResult`,
  `GosHmacBytesResult`.
- 1 const: the error target id 900251.
- 0 panics live; 0 test doubles in the HMAC path.

## Design points

- No new hash implementation: the algorithm is the
  landed generic HMAC `__go_hkdf_hmac` (RFC 2104:
  long keys hashed first, pads from key bytes xored
  with 0x36 / 0x5c); this file adds only the
  hash.Hash streaming shape and the Equal helper.
- Streaming is buffered, not incremental: the corpus
  has no incremental hash state (the landed SHA-1 /
  SHA-256 / SHA-512 are one-shot fns), so GosHmac
  stores the message and Sum runs the one-shot HMAC
  over the whole buffer. The observable result is
  identical to Go's streaming HMAC; the demos assert
  chunked-Write == one-shot, Sum-twice, and Reset.
  This is a stated deviation in evaluation, not in
  output.
- The public fns validate before computing: an
  unsupported hash id errors 900251 on New and
  Compute (Go has no such error — it takes a hash
  constructor); Size / BlockSize return -1 for an
  unsupported id.
- Long keys are hashed first inside `__go_hkdf_hmac`;
  the RFC 4231 cases 6/7 (131-byte key, over both the
  64-byte and the 128-byte block) exercise the
  long-key path for SHA-256 and SHA-512; the RFC 2202
  cases 6/7 (80-byte key) exercise it for SHA-1.
- FIPS-only-mode gates are not ported (build-time
  switches, no SLA equivalent): Go panics in FIPS
  140-only mode for keys shorter than 112 bits or
  non-SHA-2/SHA-3 hashes; the corpus accepts any key
  length (including empty) and SHA-1/SHA-256/SHA-512,
  as the non-FIPS Go code does.
- Equal is constant-time in the cipher shape
  (length mismatch is unequal, the full length is
  always scanned); the demos assert equal / unequal /
  different-length.
- Demos assert the live error id 900251 (New with
  MD5/SHA-224/SHA-384, Compute with MD5, Size/BlockSize
  with MD5) and all 40 vector fns: every RFC case is
  asserted via Compute, case 1 also via the streaming
  API, and the streaming demo asserts chunked Write,
  Sum twice, Reset, the 3-chunk split, sizes, and the
  empty-key / empty-message / both-empty MACs.
