# MANIFEST — crypto/hkdf (task 170, wave 2, splice position 48)

- File: `crypto_hkdf.sla` — **972 lines, 45,510 B**
- sha256: `3c0b0a981be3b33e8f952a1d9f3b39914aef3670067c116d0158e247f7408b87`
- Oracle: Go 1.27.2 `crypto/hkdf` — `hkdf.go` (84 lines,
  sha256 `7d9bc6828e075daecfaaabe5015e910fadc0a4264064b8b54962d07df778cb9d`),
  mirrored under `wave2-oracle/crypto_hkdf/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/hkdf/`,
  box 25027) on 2026-11-29 ~10:1x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (1 file, 84 lines; test files were not mirrored as
  oracle sources — the RFC 5869 vectors in
  `hkdf_test.go` were reproduced by the mimic program
  instead). `hkdf.go` itself delegates to
  `crypto/internal/fips140/hkdf` (not mirrored as an
  oracle source: it is an internal implementation
  package, not part of the `crypto/hkdf` API surface;
  the RFC 5869 algorithm was re-implemented directly
  from the RFC and checked against Go's observable
  behaviour). The Go mimic program
  `gohkdf-mimic.go` (110 lines,
  sha256 `eef0708d508648e6c544149572ff55979fdd7dea9183a3ab7b07c66ecf1a82e4`)
  calls Go's real `hkdf.Extract`, `hkdf.Expand` and
  `hkdf.Key` on the RFC 5869 test cases 1–7
  (SHA-256 x3, SHA-1 x4), the SHA-512 X-vectors, the
  255 * HashLen limits, the zero-length cases, the
  empty-secret case, and the nil-salt / nil-info cases;
  its output `gohkdf-mimic.out` (38 lines,
  sha256 `f99955e466b8e70e352527f2fd2a9b3b733db3c32c8f9c629eac6ce80cfd979c`)
  is the oracle record (see WAVE2-CRYPTO-HKDF-170.md).
  The Python model `hkdf_model.py` (249 lines,
  sha256 `feca540aaabfb1c28a25d0d458387152b12b3926dd868a8678e008795f172420`)
  re-implements HKDF over hashlib HMAC and reproduces
  every Go vector: MIMIC-ALL-OK (38 checks, 0
  failures); it also carries a line-for-line
  transliteration of this file's in-file SHA-1,
  checked against hashlib.sha1 on 12 vectors
  including the 55/56/64/65/119/120/127/128 block
  boundaries: SHA1-PY-OK.
- Splice: `splice48_hkdf.sla` — **61,392 lines**,
  sha256 `646b80934b2923bc2d19b857e558160c680d93235e27d86bd98d37f11e94d0b2`
  (base `splice47_elliptic.sla` 60,420 lines,
  sha256 `8af76ee0f6dfc520ae79831710b26579e3c45708bc0137ee71aea5ad75268379`;
  builder `build48_hkdf.py` (71 lines)
  sha256 `009167d6702a87cd7b220e7f1fe5fb57dfb8ec49d14bf922f1627828c65aadb9`;
  transforms: 0 `@import` dropped, 0 `@extern` dropped,
  4 word-boundary `ptr` rewritten (1 `err: ptr` field
  + 3 `-> ptr` returns); the `ptr` -> `*GosError`
  rewrite is the ①-fix aftermath (errors.sla now uses
  `*GosError` throughout; see WAVE2-CRYPTO-HKDF-170.md);
  manifest `splice48_hkdf.json`
  sha256 `55a52a65984ef31775585a746ea9fa673d624bd06cac9aa9045fc9e41c11540c`).
- Status: 48-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), after **2 fix iterations**
  (see WAVE2-CRYPTO-HKDF-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin; log sha
  `46bfe001…` — byte-identical to the dsa/ecdh/ecdsa/ed25519/
  elliptic batches' installed controls). Single-file check stops at
  `Undefined call: go_errors_new_with_id` (errors.sla seam
  artefact, same class as R1: the helper is defined in
  errors.sla, not in this file; reconciled in three steps
  in the report) — a single-file-only artefact, not a
  defect. The splice is the acceptance check and it passes.

## Public API (3 API + 5 demos)

The hash is selected by Go crypto.Hash id (crypto.sla
consts: GO_CRYPTO_SHA1 = 3, GO_CRYPTO_SHA256 = 5,
GO_CRYPTO_SHA512 = 7). Only SHA-1 / SHA-256 / SHA-512
are supported; any other id returns error 900245.
Returns are result structs with an `err: ptr` field
(local spelling; the splice builder rewrites it to
`*GosError`), nil = `go_errors_nil()` — the io.sla /
aes.sla / dsa.sla / ecdh.sla / ecdsa.sla / ed25519.sla /
elliptic.sla discipline:

| fn | Go source |
|---|---|
| `go_crypto_hkdf_extract(hash_id: i64, secret: &Vec<u8>, salt: &Vec<u8>) -> GosHkdfBytesResult` | `hkdf.Extract` |
| `go_crypto_hkdf_expand(hash_id: i64, prk: &Vec<u8>, info: &Vec<u8>, key_len: i64) -> GosHkdfBytesResult` | `hkdf.Expand` |
| `go_crypto_hkdf_key(hash_id: i64, secret: &Vec<u8>, salt: &Vec<u8>, info: &Vec<u8>, key_len: i64) -> GosHkdfBytesResult` | `hkdf.Key` |
| `go_crypto_hkdf_demo_rfc256() -> bool` | demo: RFC 5869 cases 1–3 (SHA-256), Go vectors |
| `go_crypto_hkdf_demo_rfc1() -> bool` | demo: RFC 5869 cases 4–7 (SHA-1), Go vectors |
| `go_crypto_hkdf_demo_sha512() -> bool` | demo: SHA-512 X-vectors, Go vectors |
| `go_crypto_hkdf_demo_limits() -> bool` | demo: 255 * HashLen limits, zero length, empty secret |
| `go_crypto_hkdf_demo_errors() -> bool` | demo: unsupported hash + negative length errors |

## Helpers (45, all `__go_hkdf_*` except the reused splice helpers)

- Error messages (byte-built, 3 messages + 3 err fns,
  inline in this file): `__go_hkdf_msg_too_large`
  ("hkdf: requested key length too large", 36 bytes,
  Go's exact text), `__go_hkdf_msg_unsupported_hash`
  ("hkdf: unsupported hash", 22 bytes, corpus-chosen:
  Go's HKDF has no unsupported-hash error),
  `__go_hkdf_msg_negative_length`
  ("hkdf: negative key length", 25 bytes,
  corpus-chosen: Go panics there instead). The 3
  `__go_hkdf_err_*` builders return
  `go_errors_new_with_id(msg, id)` (target ids
  900244–900246). Their byte counts were verified by
  decoding the pushed bytes before the build.
- SHA-1 in-file: `__go_hkdf_sha1_rotl` +
  `__go_hkdf_sha1` (FIPS 180-4, 32-bit limbs via u64
  + masks, in the ecdsa SHA-256 style). No landed
  package provides SHA-1 yet (crypto/sha1 is a later
  census package); checked against hashlib.sha1 on
  12 vectors (hkdf_model.py: SHA1-PY-OK).
- Hash layer: `__go_hkdf_supported` (SHA-1/SHA-256/
  SHA-512), `__go_hkdf_hash_size` (20/32/64),
  `__go_hkdf_block_size` (64, 128 for SHA-512),
  `__go_hkdf_hash` (dispatches to the in-file SHA-1,
  `__go_ecdsa_sha256`, `__go_ed25519_sha512`).
- HMAC (RFC 2104): `__go_hkdf_hmac` (generic over
  the hash layer, in the ecdsa HMAC-SHA-256 shape:
  long keys hashed first, pads from key bytes xored
  with 0x36 / 0x5c).
- Core: `__go_hkdf_extract_raw` (empty salt means
  HashLen zero bytes, exactly as Go does),
  `__go_hkdf_expand_raw` (T(i) = HMAC(PRK, T(i-1)
  || info || i), truncated to key_len; flag variables
  and `while` loops only, no `break`).
- Demo helpers: `__go_hkdf_demo_key_eq` /
  `__go_hkdf_demo_extract_eq` /
  `__go_hkdf_demo_expand_eq` (call one public fn,
  assert nil error + `go_bytes_equal` against the
  expected vector).
- Demo vectors (27 leaf fns, `hkdf_vecs.sla`,
  294 lines, sha256 `7ae5ce0e3a5934e03e68d8620b8e91537f25ba62277d3be6a596e19d00a76102`,
  generated by `hkdf_model.py` from
  `gohkdf-mimic.out`): per RFC case, `ikm` / `salt`
  / `info` (inputs), `prk` / `out` (expected
  outputs); the SHA-512 X-vectors and the
  empty-secret PRK.
- Reused from the splice (not re-implemented):
  `__go_ecdsa_sha256` (SHA-256), `__go_ed25519_sha512`
  (SHA-512), `__go_dsa_clone_u8`, `go_bytes_equal`,
  `go_errors_nil` / `go_errors_new_with_id` /
  `go_errors_target_id`, `GO_CRYPTO_SHA1` /
  `GO_CRYPTO_SHA256` / `GO_CRYPTO_SHA512` (crypto.sla).

## Codes claimed

- Panics LIVE: none. Reserved: 77560–77563.
- Error target ids LIVE: 900244 requested key length
  too large, 900245 unsupported hash, 900246 negative
  key length. Reserved: 900247–900250.
- Collision check: grepped the staging dir + wave2
  for 77560–77563 and 900244–900250 — no other package
  claims them (the only hits are this file, its
  manifest, and splice48, which contains this file).
  (Beware the false positive in the i64-max literal
  9223372036854775807, whose digit runs include
  77580/77572 — neither is a claimed code.)

## Counts

- 53 fns total: 8 `go_crypto_hkdf_*` (3 public API +
  5 demos), 45 `__go_hkdf_*` (18 in the body + 27
  generated vector leaf fns).
- 1 struct: `GosHkdfBytesResult`.
- 3 consts: the 3 error target ids.
- 0 panics live; 0 test doubles in the KDF path.

## Design points

- No new hash type: the hash is a Go crypto.Hash id,
  matching Go's `hkdf.Key(hash crypto.Hash, ...)`
  signature shape (Go takes a `func() hash.Hash`;
  the corpus takes the hash id, as the rest of the
  corpus does for hash selection).
- The public fns validate before computing: an
  unsupported hash id errors 900245 on all three
  fns; a negative key_len errors 900246 (Go panics
  there — deliberate deviation, stated in the file
  header and the report); a key_len over
  255 * HashLen errors 900244 with Go's exact text.
  A zero key_len is legal and returns an empty slice.
- Expand does NOT check the PRK length (Go's
  hkdf.go expands without checking); Extract with an
  empty salt uses HashLen zero bytes, exactly as Go
  does — so a nil salt and an empty salt behave
  identically, confirmed by the mimic (RFC3 vs RFC7
  in the model check).
- SHA-512 uses a 128-byte HMAC block; SHA-1/SHA-256
  use 64. The generic HMAC takes the block size from
  the hash layer, so the 128-byte path is exercised
  by the SHA-512 demos.
- Demos assert all 3 live error ids (900244 in the
  limits demo, 900245/900246 in the errors demo) and
  all 27 vector fns: every RFC case is asserted via
  both Extract (PRK) and Key (OKM), the SHA-512
  X-vectors via Extract + Key, and the empty-secret
  PRK via Extract in the limits demo.
