# MANIFEST — crypto (task 170, wave 2, splice position 39)

- File: `crypto.sla` — **962 lines, 26,983 B**
- sha256: `eb4454dfe7dde06fc62c96b05ac12c511849f5ad5038585e9daa7c165817915f`
- Oracle: Go 1.27.2 `crypto` — `crypto.go` (296 lines,
  sha256 `7b5753c2d0c3a5cddc5b01e9b5a48cb4bcddb1d4c2cd8eae8d5d8b9a4dcf2de6`),
  mirrored under `wave2-oracle/crypto/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/`,
  box 25027) on 2026-11-29 ~03:1x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (`crypto.go`; the sub-packages aes, cipher, ... come later
  in census order). Test files are not oracle sources.
- Splice: `splice39_crypto.sla` — **46,518 lines**,
  sha256 `08404abd296863ae2f610cc29863d4b051fd54690b4deea800c185a7129c3643`
  (base `splice38_ring.sla` 45,557 lines,
  sha256 `36ae0b6fda52420f637115cfb5ac0c83e4e517a7ec3321ac6f7ce53d660e0739`;
  builder `build39_crypto.py`
  sha256 `7d1f1a516454b86fa25dc6abd4be7e323eb9b1d8457fedd2c21d087363053e27`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already in the
  base), 0 `@extern` dropped, 4 word-boundary `ptr` rewritten
  (3 `err: ptr` fields + 1 `-> ptr` return; 1 more `ptr` in a
  comment was rewritten harmlessly — count is 4 code sites);
  manifest `splice39_crypto.json`
  sha256 `9b2f8c518416b63722308ecd829c4dfa6c14dae46ab9502e614b1e24784729ec`).
- Status: 39-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), first try, 0 fix iterations.
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin). Single-file check
  stops at `Undefined call: go_strconv_itoa` — the strconv.sla seam
  (this file calls sibling-defined `go_strconv_itoa`,
  `go_bytes_equal`, `go_hash_box_write` / `go_hash_box_sum` /
  `go_hash_new_box_fnv`, `go_errors_new_with_id` /
  `go_errors_nil`, `__go_err_node`, `go_val_nil`, and uses
  sibling-defined `GosVal` / `GosHashBox`); a single-file-only
  artefact, same class as the earlier R1 struct-literal artefact.
  The splice is the acceptance check and it passes.

## Public API (14)

Hash / registry / SignerOpts (Go `crypto`, interface package;
a Hash is an i64; the registry is caller-held):

| fn | Go source |
|---|---|
| `go_crypto_hash_string(h: i64) -> Vec<u8>` | `Hash.String` |
| `go_crypto_hash_size(h: i64) -> i64` | `Hash.Size` |
| `go_crypto_hash_func(h: i64) -> i64` | `Hash.HashFunc` |
| `go_crypto_new_registry() -> GosCryptoRegistry` | package `hashes` table (caller-held) |
| `go_crypto_register_hash(reg, h, ctor) -> void` | `RegisterHash` |
| `go_crypto_hash_available(reg, h) -> bool` | `Hash.Available` |
| `go_crypto_hash_new(reg, h) -> GosHashBox` | `Hash.New` |
| `go_crypto_hash_unavailable_error_string(h) -> Vec<u8>` | `hashUnavailableError.Error` |
| `go_crypto_hash_unavailable_error(h) -> ptr` | `hashUnavailableError` (typed, id 900145) |
| `go_crypto_signer_opts_hash(h) -> GosCryptoSignerOpts` | `SignerOpts` (Hash form) |
| `go_crypto_signer_opts_hash_func(opts) -> i64` | `SignerOpts.HashFunc` |
| `go_crypto_sign_message(...) -> GosCryptoSignResult` | `SignMessage` |
| `go_crypto_demo_hash_table() -> bool` | hash table demo |
| `go_crypto_demo_registry_sign() -> bool` | registry + SignMessage demo |

## Helpers (30, all `__go_crypto_*`)

- String literals (22): one per Hash name (20, MD4..MLDSAMu),
  plus `__go_crypto_lit_unknown_hash_value` and
  `__go_crypto_lit_unavailable` (the two message prefixes).
- `__go_crypto_append` (append one Vec<u8> onto another —
  the corpus append idiom, `+=` does not parse for Vec).
- `__go_crypto_digest_size` (Go's `digestSizes` table;
  -1 for an unlisted id).
- `__go_crypto_registry_find` (index of h in the registry,
  or -1).
- Demo helpers (5): `__go_crypto_demo_new_fnv32a` /
  `__go_crypto_demo_new_fnv32` (fnv test-double ctors, kinds
  11 / 10, offset basis 2166136261),
  `__go_crypto_demo_msg_abc` (the bytes "abc"),
  `__go_crypto_demo_sign` (returns the digest as the
  signature), `__go_crypto_demo_sign_message` (returns a
  fixed one-byte signature).

## Structs (5)

- `GosCryptoRegistry` (ids: Vec<i64>, ctors: Vec<fn() -> GosHashBox>)
  — Go's package-level `hashes` table, lowered to a caller-held
  value (the corpus has no globals; ids and ctors stay parallel;
  a re-registration overwrites, as in Go).
- `GosCryptoSignerOpts` (kind: i64, hash: i64) — Go's
  `SignerOpts` interface lowered to a value; kind 0 is a plain
  Hash (HashFunc returns `hash`).
- `GosCryptoSignResult` (sig: Vec<u8>, err: ptr) — Go's
  `(signature []byte, err error)` return of Sign / SignMessage.
- `GosCryptoDecryptResult` (plain: Vec<u8>, err: ptr) — Go's
  `(plaintext []byte, err error)` return of Decrypter.Decrypt;
  a frontend lowering target, no gostd fn constructs it
  (crypto.go defines no decrypt helper).
- `GosCryptoEncapsulateResult` (shared_key: Vec<u8>,
  ciphertext: Vec<u8>) — Go's `(sharedKey, ciphertext []byte)`
  return of Encapsulator.Encapsulate; a frontend lowering
  target, no gostd fn constructs it.
- (`GosHashBox` is defined in hash.sla, not here; this file
  uses it as the hash-instance box.)

## Demos (2, check-verified only)

- `go_crypto_demo_hash_table() -> bool` — every digest size
  sums to 752; HashFunc is the identity; the String() lengths
  pin the name table (SHA-256 is 7 bytes, ML-DSA mu is 31 bytes
  in UTF-8, unknown 99 is 21, unknown 0 is 20).
- `go_crypto_demo_registry_sign() -> bool` — register,
  overwrite, New/Available, and all three SignMessage branches
  (MessageSigner direct, hash-and-sign, hash == 0), plus the
  unavailable-hash error (target id 900145).

## Constants (21)

- `GO_CRYPTO_MD4` = 1 .. `GO_CRYPTO_MLDSA_MU` = 20, in Go's
  order (MD4, MD5, SHA1, SHA224, SHA256, SHA384, SHA512,
  MD5SHA1, RIPEMD160, SHA3_224, SHA3_256, SHA3_384, SHA3_512,
  SHA512_224, SHA512_256, BLAKE2S_256, BLAKE2B_256, BLAKE2B_384,
  BLAKE2B_512, MLDSAMu), plus `GO_CRYPTO_MAX_HASH` = 21.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **77508** (Size of unknown hash), **77509** (New of
  unregistered hash), **77510** (RegisterHash of unknown hash),
  **77511** (RegisterHash of MLDSAMu).
- Reserved, not attached: none (all four claimed codes are live).

## Error target ids (verified free corpus-wide)

- Live: **900145** (`hashUnavailableError`, attached to the
  typed GosError returned by `go_crypto_hash_unavailable_error`).
- Reserved, not attached: 900146–900149.
