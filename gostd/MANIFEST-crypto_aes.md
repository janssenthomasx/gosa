# MANIFEST — crypto/aes (task 170, wave 2, splice position 40)

- File: `crypto_aes.sla` — **696 lines, 22,031 B**
- sha256: `d730d8fe69decc4cce863eca3a07f555f502b2d104a635ef2748ef830501bb8d`
- Oracle: Go 1.27.2 `crypto/aes` — `aes.go` (48 lines,
  sha256 `582ccec90f9838939c00400941e427f7c305362bd96d91528a64b68bafaf72e6`),
  mirrored under `wave2-oracle/crypto_aes/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/aes/`,
  box 25027) on 2026-11-29 ~03:4x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (`aes.go`; `aes_test.go` is a test file and was not mirrored
  as an oracle source). The cipher algorithm itself lives in
  Go's `crypto/internal/fips140/aes` (an internal package, not
  in census scope); this file ports the FIPS 197 algorithm
  directly, which is what that implementation computes.
- Splice: `splice40_aes.sla` — **47,214 lines**,
  sha256 `9d9537d66fdb423e6749aa49bd1559c06364b2dc5ee7801f1c960c9bb273fdb7`
  (base `splice39_crypto.sla` 46,518 lines,
  sha256 `08404abd296863ae2f610cc29863d4b051fd54690b4deea800c185a7129c3643`;
  builder `build40_aes.py`
  sha256 `2285b2dc01b18a6c5f654030d0ddad4b96c113b89c6b3335ce8145c29d9d74f5`;
  transforms: 0 `@import` dropped (crypto_aes.sla has no
  `@import` lines), 0 `@extern` dropped, 3 word-boundary `ptr`
  rewritten (1 `err: ptr` field + 1 `-> ptr` return; 1 more
  `ptr` in a comment was rewritten harmlessly — count is 3
  code sites);
  manifest `splice40_aes.json`
  sha256 `de086f945dbed7ad2e52d82e91eefa560430147767ed96cc6ed9c5aeca8f1086`).
- Status: 40-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), first try, 0 fix iterations.
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin). Single-file check
  stops at `Undefined call: go_strconv_itoa` — the strconv.sla seam
  (this file calls sibling-defined `go_strconv_itoa`,
  `go_bytes_equal`, `go_errors_new_with_id` /
  `go_errors_nil` / `go_errors_target_id`, and uses
  sibling-defined `GosVal` only through those fns); a single-file-only
  artefact, same class as the earlier R1 struct-literal artefact.
  The splice is the acceptance check and it passes.

## Public API (10)

BlockSize / KeySizeError / NewCipher (Go `crypto/aes`; the
`cipher.Block` interface is lowered to the value type
`GosAesBlock` plus named fns, since `crypto/cipher` comes
later in census order):

| fn | Go source |
|---|---|
| `go_aes_block_size() -> i64` | `BlockSize` (= 16) |
| `go_aes_key_size_error_string(k: i64) -> Vec<u8>` | `KeySizeError.Error` |
| `go_aes_new_key_size_error(k: i64) -> ptr` | `KeySizeError` (typed, id 900150) |
| `go_aes_new_cipher(key: Vec<u8>) -> GosAesCipherResult` | `NewCipher` |
| `go_aes_block_encrypt(b, src: Vec<u8>) -> Vec<u8>` | `Block.Encrypt`, fresh-output form |
| `go_aes_block_decrypt(b, src: Vec<u8>) -> Vec<u8>` | `Block.Decrypt`, fresh-output form |
| `go_aes_encrypt(dst, src: Vec<u8>, b) -> Vec<u8>` | `Block.Encrypt(dst, src)` (Go's form) |
| `go_aes_decrypt(dst, src: Vec<u8>, b) -> Vec<u8>` | `Block.Decrypt(dst, src)` (Go's form) |
| `go_aes_demo_fips197() -> bool` | FIPS-197 vectors demo |
| `go_aes_demo_key_size_error() -> bool` | KeySizeError demo |

## Helpers (21, all `__go_aes_*`)

- `__go_aes_zeros_u8` (n zero bytes).
- GF(2^8) arithmetic, all in i64 with `& 0xff` masks:
  `__go_aes_gf_mul` (reduction polynomial 0x11b),
  `__go_aes_gf_inv` (a^254 by square-and-multiply; 0 maps to 0),
  `__go_aes_rotl8` (8-bit rotate), `__go_aes_sbox`
  (affine of the inverse, FIPS 197 section 5.1.1),
  `__go_aes_inv_sbox` (inverse affine then inverse, 5.3.1).
- `__go_aes_rcon` (round constants 1, 2, 4, 8, 16, 32, 64,
  128, 27, 54 for i = 1..10).
- `__go_aes_sub_word` / `__go_aes_rot_word` (key-expansion
  word ops).
- `__go_aes_expand_key` (FIPS 197 section 5.2; 16/24/32-byte
  key to 16*(nr+1) round-key bytes, big-endian words).
- Round functions (5.1 / 5.3): `__go_aes_add_round_key`,
  `__go_aes_sub_bytes` / `__go_aes_inv_sub_bytes`,
  `__go_aes_shift_rows` / `__go_aes_inv_shift_rows`,
  `__go_aes_mix_columns` / `__go_aes_inv_mix_columns`.
- `__go_aes_encrypt_state` / `__go_aes_decrypt_state`
  (full round loops over a 16-byte state).
- `__go_aes_inv_round_keys` (decryption round keys for the
  equivalent inverse cipher: drk[0] = rk[nr], drk[nr] = rk[0],
  middle rounds InvMixColumns of rk[nr-r]).
- `__go_aes_seq_u8` (demo helper: arithmetic byte sequences).

## Structs (2)

- `GosAesBlock` (rk: Vec<u8>, nr: i64) — Go's `cipher.Block`
  lowered to a value; rk holds 16*(nr+1) expanded round-key
  bytes, round r at rk[16*r .. 16*r+16). The original key is
  NOT stored (Go's aesCipher keeps enc/dec round keys, not
  the key).
- `GosAesCipherResult` (block: GosAesBlock, err: ptr) — Go's
  `(cipher.Block, error)` return of `NewCipher`.

## Demos (2, check-verified only)

- `go_aes_demo_fips197() -> bool` — S-box spot values
  (sbox(0x53) = 0xed, sbox(0x00) = 0x63,
  inv_sbox(0xed) = 0x53); BlockSize = 16; FIPS-197 Appendix
  B/C vectors for AES-128/192/256 (same plaintext, keys
  00..0f / 00..17 / 00..1f): encrypt, compare with the
  expected ciphertext byte-by-byte, decrypt back, compare
  with the plaintext; the Go-form Encrypt/Decrypt (dst
  returned) are exercised on the 128 vector.
- `go_aes_demo_key_size_error() -> bool` — a 15-byte key is
  rejected: `err` is non-nil with target id 900150, and the
  message is 31 bytes ("crypto/aes: invalid key size 15").

## Constants (1)

- `GO_AES_BLOCK_SIZE` = 16.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **77512** (Encrypt input not full block),
  **77513** (Encrypt output not full block),
  **77514** (Decrypt input not full block),
  **77515** (Decrypt output not full block) — Go's
  `crypto/internal/fips140/aes` aes.go:100/103/115/118.
- Reserved, not attached: none (all four claimed codes are live).

## Error target ids (verified free corpus-wide)

- Live: **900150** (`KeySizeError`, attached to the typed
  GosError returned by `go_aes_new_key_size_error`).
- Reserved, not attached: 900151–900154.
