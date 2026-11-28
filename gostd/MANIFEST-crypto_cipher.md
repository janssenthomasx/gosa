# MANIFEST — crypto/cipher (task 170, wave 2, splice position 41)

- File: `crypto_cipher.sla` — **1,824 lines, 63,767 B**
- sha256: `27595f8239b840ec4269bb1facd1b4ed9e832864ae9d534e9575a7fb620b34d8`
- Oracle: Go 1.27.2 `crypto/cipher` — `cipher.go` (98 lines,
  sha256 `af744a7e24a704177bbd0bbd7cab39896583c5304aacb17bc7ee889adddc00a5`),
  `cbc.go` (207 lines,
  sha256 `044961bab9631d5c9a558dbc6e4fd4199c362d60f4887599b119ab296388c9c7`),
  `cfb.go` (102 lines,
  sha256 `3d08078f78c09549271c047a26e112d75277c4713ef5366640e6a6360701e359`),
  `ctr.go` (115 lines,
  sha256 `eab2ecce91dc7ba343ba116709c5656e5cab61bbf96fb359b3908bfd83343fb0`),
  `ofb.go` (88 lines,
  sha256 `3c91daaffeb017c010183d6a08ec7069f68394c6a28d328c08eaf4c097cfcea4`),
  `gcm.go` (373 lines,
  sha256 `1c438306f268e692037dbb2e98a34ba91b2ee23d0c452954d6ab415591f6f459`),
  `io.go` (53 lines,
  sha256 `cd32813d82194c2c24144d0622cf3cfa95b2ce0dbbe39822a2b4ff7f3e38f5d7`),
  mirrored under `wave2-oracle/crypto_cipher/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/cipher/`,
  box 25027) on 2026-11-29 ~04:0x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (7 files, 1,036 lines; test files were not mirrored as
  oracle sources). The GCM fast path lives in Go's
  `crypto/internal/fips140/aes/gcm` (an internal package, not
  in census scope); this file ports the generic fallback
  (`gcmFallback` in gcm.go) in full, which computes the same
  GCM function. The CBC/CTR/CFB/OFB fast paths
  (`cbcEncAble` / `ctrAble` / `gcmAble`, and the `aes.Block`
  fast paths in the constructors) are not separate semantics
  and are not ported.
- Splice: `splice41_cipher.sla` — **49,037 lines**,
  sha256 `a41abeade87004a06266c805bee056d01689681daa18c8defc3b7d5f46b50c43`
  (base `splice40_aes.sla` 47,214 lines,
  sha256 `9d9537d66fdb423e6749aa49bd1559c06364b2dc5ee7801f1c960c9bb273fdb7`;
  builder `build41_cipher.py`
  sha256 `fbc8051632c04b80b126a63724bea1678c1f5795866e0aab3b1e1974987ea566`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already
  present in the base), 0 `@extern` dropped, 9 word-boundary
  `ptr` rewritten (3 `err: ptr` fields + 5 `-> ptr` returns;
  1 more `ptr` in a comment was rewritten harmlessly);
  manifest `splice41_cipher.json`
  sha256 `f919fa4fa8cbbedba5be975ba886cc328dc99fc0e12082018d4ec14c460eabf5`).
- Status: 41-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), after 1 fix iteration (a
  double-borrow `go_cipher_block_size(&b)` in the four CBC
  constructors — see WAVE2-CRYPTO-CIPHER-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin). Single-file check
  stops at line 360, the `GosAesBlock { ... }` struct literal
  in `go_cipher_block_encrypt` — a sibling-defined type
  (crypto_aes.sla), the R1 struct-literal artefact class
  (same class as aes's single-file :407 GosFlateWriter stop);
  a single-file-only artefact, not a defect. The splice is
  the acceptance check and it passes.

## Public API (32)

`cipher.Block` / `BlockMode` / `Stream` / `AEAD` and
`StreamReader` / `StreamWriter` (Go `crypto/cipher`; the
interfaces are lowered to value types + named fns, since SLA
has no Interface type — the crypto.sla / crypto_aes.sla
discipline):

| fn | Go source |
|---|---|
| `go_cipher_block_from_aes(b: &GosAesBlock) -> GosCipherBlock` | `cipher.Block` (AES kind) |
| `go_cipher_block_size(b: &GosCipherBlock) -> i64` | `Block.BlockSize` |
| `go_cipher_block_encrypt(b, src: Vec<u8>) -> Vec<u8>` | `Block.Encrypt`, fresh-output form |
| `go_cipher_block_decrypt(b, src: Vec<u8>) -> Vec<u8>` | `Block.Decrypt`, fresh-output form |
| `go_cipher_new_cbc_encrypter(b, iv: Vec<u8>) -> GosCipherCBC` | `NewCBCEncrypter` |
| `go_cipher_new_cbc_decrypter(b, iv: Vec<u8>) -> GosCipherCBC` | `NewCBCDecrypter` |
| `go_cipher_cbc_block_size(x: &GosCipherCBC) -> i64` | `BlockMode.BlockSize` (CBC) |
| `go_cipher_cbc_encrypt_blocks(x, dst, src: Vec<u8>) -> Vec<u8>` | `cbcEncrypter.CryptBlocks` |
| `go_cipher_cbc_decrypt_blocks(x, dst, src: Vec<u8>) -> Vec<u8>` | `cbcDecrypter.CryptBlocks` |
| `go_cipher_cbc_set_iv(x: &GosCipherCBC, iv: Vec<u8>) -> void` | `BlockMode.SetIV` (CBC) |
| `go_cipher_new_cfb_encrypter(block, iv: Vec<u8>) -> GosCipherStream` | `NewCFBEncrypter` |
| `go_cipher_new_cfb_decrypter(block, iv: Vec<u8>) -> GosCipherStream` | `NewCFBDecrypter` |
| `go_cipher_new_ctr(block, iv: Vec<u8>) -> GosCipherStream` | `NewCTR` |
| `go_cipher_new_ofb(b, iv: Vec<u8>) -> GosCipherStream` | `NewOFB` |
| `go_cipher_stream_xor_key_stream(x, dst, src: Vec<u8>) -> Vec<u8>` | `Stream.XORKeyStream` |
| `go_cipher_new_stream_reader(s: GosCipherStream, src: Vec<u8>) -> GosCipherStreamReader` | `NewStreamReader` |
| `go_cipher_stream_reader_read(r: &GosCipherStreamReader) -> GoIoBytes` | `StreamReader.Read` |
| `go_cipher_new_stream_writer(s: GosCipherStream) -> GosCipherStreamWriter` | `NewStreamWriter` |
| `go_cipher_stream_writer_write(w: &GosCipherStreamWriter, p: Vec<u8>) -> GoIoResult` | `StreamWriter.Write` |
| `go_cipher_stream_writer_close(w: &GosCipherStreamWriter) -> GoIoResult` | `StreamWriter.Close` |
| `go_cipher_new_gcm(b: &GosCipherBlock) -> GosCipherGCMResult` | `NewGCM` |
| `go_cipher_new_gcm_with_nonce_size(b, size: i64) -> GosCipherGCMResult` | `NewGCMWithNonceSize` |
| `go_cipher_new_gcm_with_tag_size(b, tag_size: i64) -> GosCipherGCMResult` | `NewGCMWithTagSize` |
| `go_cipher_gcm_nonce_size(g: &GosCipherGCM) -> i64` | `AEAD.NonceSize` |
| `go_cipher_gcm_overhead(g: &GosCipherGCM) -> i64` | `AEAD.Overhead` |
| `go_cipher_gcm_seal(g, dst, nonce, plaintext, aad: Vec<u8>) -> Vec<u8>` | `AEAD.Seal` |
| `go_cipher_gcm_open(g, dst, nonce, ciphertext, aad: Vec<u8>) -> GosCipherGCMOpenResult` | `AEAD.Open` |
| `go_cipher_new_gcm_with_random_nonce(b: &GosCipherBlock) -> GosCipherGCMRandomNonceResult` | `NewGCMWithRandomNonce` |
| `go_cipher_gcm_random_nonce_nonce_size(g: &GosCipherGCMRandomNonce) -> i64` | `gcmWithRandomNonce.NonceSize` (= 0) |
| `go_cipher_gcm_random_nonce_overhead(g: &GosCipherGCMRandomNonce) -> i64` | `gcmWithRandomNonce.Overhead` (= 28) |
| `go_cipher_gcm_random_nonce_seal_with_nonce(g, dst, nonce, plaintext, aad: Vec<u8>) -> Vec<u8>` | `gcmWithRandomNonce.Seal` (nonce explicit, corpus contract) |
| `go_cipher_gcm_random_nonce_open(g, dst, nonce, ciphertext, aad: Vec<u8>) -> GosCipherGCMOpenResult` | `gcmWithRandomNonce.Open` |

## Helpers (46, all `__go_cipher_*`)

- `__go_cipher_zeros_u8` (n zero bytes), `__go_cipher_clone_u8`
  (element-wise copy of a borrowed Vec), `__go_cipher_slice_u8`
  (fresh Vec of b[lo:hi]), `__go_cipher_append_u8` (append src
  to dst, dst moved in), `__go_cipher_xor_into` (dst segment =
  src segment XOR key segment, dst moved in), `__go_cipher_xor_new`
  (fresh Vec = a segment XOR b segment), `__go_cipher_copy_into`
  (dst segment = src segment, dst moved in), `__go_cipher_v16`
  (16 i64 values as bytes, demo helper).
- Block carrier: `__go_cipher_empty_block` (kind -1 dummy for
  error results), `__go_cipher_clone_block` (clone a block value,
  rk copied element-wise).
- CBC: `__go_cipher_new_cbc` (shared state, IV cloned),
  `__go_cipher_new_cbc_generic_encrypter` /
  `__go_cipher_new_cbc_generic_decrypter` (the unexported
  fuzz-testing constructors, always the generic path).
- Stream: `__go_cipher_new_cfb` (shared CFB state),
  `__go_cipher_cfb_xor_key_stream`, `__go_cipher_ctr_refill` /
  `__go_cipher_ctr_inc` (big-endian counter increment),
  `__go_cipher_ctr_xor_key_stream`, `__go_cipher_ofb_refill`,
  `__go_cipher_ofb_xor_key_stream`.
- GCM: `__go_cipher_be64` / `__go_cipher_be32` /
  `__go_cipher_from_be32` (big-endian u64/u32),
  `__go_cipher_gf128_shift_right` (GF(2^128) shift-right with
  the 0xe1 reduction), `__go_cipher_gf128_mul`,
  `__go_cipher_ghash` (GHASH over the padded concatenation),
  `__go_cipher_derive_counter` (12-byte nonce -> nonce||1,
  else GHASH J0), `__go_cipher_gcm_inc32`,
  `__go_cipher_gcm_counter_crypt` (counter crypt, returns the
  advanced counter), `__go_cipher_gcm_auth` (16-byte tag =
  GHASH XOR tagMask), `__go_cipher_gcm_h` (H = E(zeros16)),
  `__go_cipher_const_time_equal` (constant-time tag compare),
  `__go_cipher_new_gcm_fallback` (shared GCM constructor).
- Error constructors: `__go_cipher_err_open` (900155),
  `__go_cipher_err_tag_size` (900156),
  `__go_cipher_err_nonce_zero` (900157),
  `__go_cipher_err_128bit` (900158),
  `__go_cipher_err_random_nonce_aes` (900159).
- Error message fns (generated, byte-exact): 5
  (`__go_cipher_msg_auth_failed`, `__go_cipher_msg_tag_size`,
  `__go_cipher_msg_nonce_zero`, `__go_cipher_msg_128bit`,
  `__go_cipher_msg_random_nonce_aes`).
- Demos: `__go_cipher_demo_eq` (byte equality),
  `__go_cipher_demo_modes`, `__go_cipher_demo_gcm`.

## Structs (11)

- `GosCipherBlock` (kind, rk, nr, block_size) — Go's
  `cipher.Block` lowered to a value; kind 0 = AES (rk/nr are
  the AES round keys, copied from `GosAesBlock`); kind -1 =
  the dummy block carried by error results.
- `GosCipherCBC` (block, iv, tmp) — Go's CBC state, shared by
  the encrypter and decrypter; tmp stages the last ciphertext
  block for the decrypter.
- `GosCipherStream` (kind, block, next, out, out_used,
  decrypt, ctr, cipher) — CFB (kind 0) / CTR (kind 1) / OFB
  (kind 2) unified; `next` is the CFB shift register, `out` /
  `out_used` the keystream buffer, `ctr` the CTR counter,
  `cipher` the OFB feedback register.
- `GosCipherGCM` (cipher, nonce_size, tag_size) — Go's
  `gcmFallback` AEAD state.
- `GosCipherGCMResult` (gcm, err) — Go's `(AEAD, error)`
  return of the `NewGCM*` constructors.
- `GosCipherGCMOpenResult` (text, err) — Go's
  `([]byte, error)` return of `Open`.
- `GosCipherGCMRandomNonce` (gcm) — Go's `gcmWithRandomNonce`.
- `GosCipherGCMRandomNonceResult` (gcm, err) — Go's
  `(AEAD, error)` return of `NewGCMWithRandomNonce`.
- `GosCipherGCMCryptResult` (out, counter) — the counter-crypt
  output plus the advanced counter (Go mutates the counter in
  place; the corpus returns it).
- `GosCipherStreamReader` (s, src, pos) — Go's `StreamReader`
  over an in-memory slice (the io.sla reader discipline).
- `GosCipherStreamWriter` (s, out) — Go's `StreamWriter`;
  the XORed bytes accumulate in `out`.

## Demos (2, check-verified only)

- `__go_cipher_demo_modes() -> bool` — CBC-ENC (NIST block 1,
  `7649abac…` / `4cfd88cd…`), CBC-DEC round-trip, CTR
  (`3b3fd92e…` / `010c0419…`), CFB-ENC (`3b3fd92e…` /
  `c8a64537…`), CFB-DEC round-trip, OFB (`3b3fd92e…` /
  `7789508d…`), and a StreamWriter (CTR) / StreamReader (CTR)
  round-trip with the EOF check (target id 900010). Key
  `2b7e151628aed2a6abf7158809cf4f3c`, IV
  `000102030405060708090a0b0c0d0e0f`, pt the two FIPS-197
  blocks — all Go-computed (`/tmp/govecs.go`, box Go 1.27.2).
- `__go_cipher_demo_gcm() -> bool` — GCM-EMPTY-TAG (NIST
  all-zero vector `58e2fccefa7e3061367f1d57a4e7455a`),
  GCM-SEAL (`581ccd0e…` / `19aa65ce…`, 32 bytes), GCM-OPEN
  round-trip, tampered-tag rejection (errOpen, 900155),
  GCM12-SEAL (tagSize 12, 28 bytes), GCM8-SEAL (nonceSize 8,
  zero 8-byte nonce, 32 bytes), GCMWithRandomNonce round-trip
  with an explicit 12-byte nonce (wire format nonce || ct ||
  tag, 44 bytes), and the four constructor error paths
  (900156/900157/900158/900159). All GCM vectors use the
  ALL-ZERO key — the original Go program builds the GCM block
  from the all-zero key (`/tmp/govecs.go` + `/tmp/govecs2.go`,
  re-verified 2026-11-29 ~04:0x CST).

## Constants (5)

- `GO_CIPHER_GCM_BLOCK_SIZE` = 16.
- `GO_CIPHER_GCM_STANDARD_NONCE_SIZE` = 12.
- `GO_CIPHER_GCM_TAG_SIZE` = 16.
- `GO_CIPHER_GCM_MINIMUM_TAG_SIZE` = 12.
- `GO_CIPHER_STREAM_BUFFER_SIZE` = 512.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **77516** (NewCBCEncrypter IV length),
  **77517** (NewCBCDecrypter IV length),
  **77518** (CBC CryptBlocks input not full blocks),
  **77519** (output smaller than input — CBC/CFB/CTR/OFB),
  **77520** (CBC SetIV incorrect length),
  **77521** (newCFB IV length),
  **77522** (NewCTR IV length),
  **77523** (NewOFB IV length),
  **77524** (GCM incorrect nonce length),
  **77525** (GCM incorrect nonce size — nonceSize == 0,
  unreachable via the constructors, kept as in Go),
  **77526** (GCM message too large),
  **77527** (GCM Open incorrect tag size),
  **77528** (GCMWithRandomNonce non-empty nonce on Open),
  **77529** (GCMWithRandomNonce Seal nonce must be 12 bytes —
  corpus-only contract, the nonce is an explicit
  caller-supplied crypto/rand parameter).
- Reserved, not attached: none (all fourteen claimed codes are live).

## Error target ids (verified free corpus-wide)

- Live: **900155** (errOpen, "cipher: message authentication
  failed"), **900156** (GCM incorrect tag size, constructor),
  **900157** (GCM nonce zero length, constructor),
  **900158** (GCM requires 128-bit block cipher, constructor),
  **900159** (NewGCMWithRandomNonce requires aes.Block).
- Reserved, not attached: 900160–900164.
