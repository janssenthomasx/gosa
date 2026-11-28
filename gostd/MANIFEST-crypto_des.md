# MANIFEST — crypto/des (task 170, wave 2, splice position 42)

- File: `crypto_des.sla` — **942 lines, 37,694 B**
- sha256: `e303815053495b2a05c0b776de303f111013ed92087a4488fe96e321d216a785`
- Oracle: Go 1.27.2 `crypto/des` — `block.go` (249 lines,
  sha256 `b2db89bff122de6f8ad47510522c297c5e7adbbb8527543a9beb50c303985c92`),
  `cipher.go` (165 lines,
  sha256 `0dfa5c8ef6e6043f5031b412cb66f58b8ce197a7a3494c0effc475a7663a0335`),
  `const.go` (142 lines,
  sha256 `a50b92e34866f5b2af8a1ae5e743a9735b8900425b85d081c3563979ccd82d38`),
  mirrored under `wave2-oracle/crypto_des/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/des/`,
  box 25027) on 2026-11-29 ~05:0x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (3 files, 556 lines; test files were not mirrored as
  oracle sources). The DES algorithm itself lives entirely
  in these three files (no internal-package fast path);
  this file ports it in full, with no test doubles in the
  cipher path. `expansionFunction` (const.go) is defined
  but never used by block.go / cipher.go (the expansion is
  folded into the feistelBox) and is not ported.
  `initialPermutation` / `finalPermutation` are not ported
  as tables: the bit-exchange `permuteInitialBlock` /
  `permuteFinalBlock` implementations (block.go) compute
  the same functions.
- Splice: `splice42_des.sla` — **49,978 lines**,
  sha256 `546b2a72c299f3bcbf249c0fc2a213057d0eb8939facb462a8ffdd46e4e2a41c`
  (base `splice41_cipher.sla` 49,037 lines,
  sha256 `a41abeade87004a06266c805bee056d01689681daa18c8defc3b7d5f46b50c43`;
  builder `build42_des.py`
  sha256 `8e7a5abf2d16a6ab003b96586e5400e93e8dedf6e8bbf0995ce6b97f94dd664c`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already
  present in the base), 0 `@extern` dropped, 4 word-boundary
  `ptr` rewritten (2 `err: ptr` fields + 1 `-> ptr` return;
  1 more `ptr` in a comment was rewritten harmlessly);
  manifest `splice42_des.json`
  sha256 `580c56898368a4a858cb32828c0841d0302cda3dceefc1c3b2302ab4a01e2982`).
- Status: 42-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), first try, 0 fix iterations
  (see WAVE2-CRYPTO-DES-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin). Single-file check
  stops at `Undefined call: go_strconv_itoa` — a sibling-defined
  helper (strconv.sla), the same seam class as aes's / crypto's
  single-file stops; a single-file-only artefact, not a defect.
  The splice is the acceptance check and it passes.

## Public API (15)

`desCipher` / `tripleDESCipher` and `KeySizeError` (Go
`crypto/des`; the `cipher.Block` interface is lowered to
value types + named fns, since SLA has no Interface type —
the crypto.sla / crypto_aes.sla discipline):

| fn | Go source |
|---|---|
| `go_des_block_size() -> i64` | `BlockSize` (= 8) |
| `go_des_key_size_error_string(k: i64) -> Vec<u8>` | `KeySizeError.Error` |
| `go_des_new_key_size_error(k: i64) -> ptr` | `KeySizeError` constructor (target id 900165) |
| `go_des_new_cipher(key: Vec<u8>) -> GosDesCipherResult` | `NewCipher` |
| `go_des_block_encrypt(b, src: Vec<u8>) -> Vec<u8>` | `desCipher.Encrypt`, fresh-output form |
| `go_des_encrypt(dst, src: Vec<u8>, b: &GosDesBlock) -> Vec<u8>` | `desCipher.Encrypt`, Go dst form (dst returned) |
| `go_des_block_decrypt(b, src: Vec<u8>) -> Vec<u8>` | `desCipher.Decrypt`, fresh-output form |
| `go_des_decrypt(dst, src: Vec<u8>, b: &GosDesBlock) -> Vec<u8>` | `desCipher.Decrypt`, Go dst form (dst returned) |
| `go_des_new_triple_cipher(key: Vec<u8>) -> GosDesTripleCipherResult` | `NewTripleDESCipher` |
| `go_des_triple_block_encrypt(b, src: Vec<u8>) -> Vec<u8>` | `tripleDESCipher.Encrypt`, fresh-output form |
| `go_des_triple_encrypt(dst, src: Vec<u8>, b: &GosDesTripleBlock) -> Vec<u8>` | `tripleDESCipher.Encrypt`, Go dst form (dst returned) |
| `go_des_triple_block_decrypt(b, src: Vec<u8>) -> Vec<u8>` | `tripleDESCipher.Decrypt`, fresh-output form |
| `go_des_triple_decrypt(dst, src: Vec<u8>, b: &GosDesTripleBlock) -> Vec<u8>` | `tripleDESCipher.Decrypt`, Go dst form (dst returned) |
| `go_des_demo_des() -> bool` | demo: FIPS 46-3 vector, zero vector, dst form, KeySizeError |
| `go_des_demo_triple_des() -> bool` | demo: 3DES EDE vector, dst form, KeySizeError |

## Helpers (21, all `__go_des_*`)

- `__go_des_zeros_u8` (n zero bytes), `__go_des_clone_u64` /
  `__go_des_clone_i64` (element-wise clones of borrowed Vecs).
- Big-endian u64: `__go_des_be64` (BEUint64),
  `__go_des_put_be64` (BEPutUint64, index stores through a
  `&` borrow).
- Permutations: `__go_des_permute_block` (generic bit
  permutation), `__go_des_permute_initial_block` /
  `__go_des_permute_final_block` (the bit-exchange forms of
  initialPermutation / finalPermutation).
- Key schedule: `__go_des_init_feistel_box` (512-entry
  feistelBox, computed at runtime from the S-boxes),
  `__go_des_ks_rotate` (16 28-bit circular left shifts),
  `__go_des_unpack` (48-bit to 64-bit expansion),
  `__go_des_generate_subkeys` (PC-1, rotations, PC-2,
  unpack — the 16 subkeys).
- Cipher core: `__go_des_feistel` (two DES rounds under
  k0/k1), `__go_des_crypt_block` (one DES block, either
  direction), `__go_des_triple_stage` (one 8-round
  TripleDES stage, forward or backward),
  `__go_des_triple_crypt` (the EDE block, either direction).
- Tables (generated verbatim from const.go, 8 pushes per
  line): `__go_des_permutation_function` (32),
  `__go_des_permuted_choice1` (56),
  `__go_des_permuted_choice2` (48),
  `__go_des_ks_rotations` (16), `__go_des_s_boxes` (512,
  flat order s\*64 + i\*16 + j).

## Structs (5)

- `GosDesBlock` (subkeys, feistel_box) — Go's `desCipher`
  lowered to a value; subkeys is the 16 unpacked u64
  subkeys, feistel_box the 512-entry initFeistelBox table
  (Vec<i64>, u32 values), built once per NewCipher call and
  carried by the block (Go keeps it behind a sync.Once
  global; the corpus has no globals).
- `GosDesCipherResult` (block, err) — Go's
  `(cipher.Block, error)` return of `NewCipher`.
- `GosDesTripleBlock` (cipher1, cipher2, cipher3) — Go's
  `tripleDESCipher` (three desCipher values, EDE).
- `GosDesTripleCipherResult` (block, err) — Go's
  `(cipher.Block, error)` return of `NewTripleDESCipher`.
- `GosDesFeistelOut` (l, r) — Go's `feistel` two-value
  return (lout, rout), u32 halves as i64.

## Demos (2, check-verified only)

- `go_des_demo_des() -> bool` — BlockSize = 8; the FIPS 46-3
  example vector (key `133457799BBCDFF1`, pt
  `0123456789ABCDEF`, ct `85E813540F0AB405`); decrypt
  round-trip; the Go dst form (`Encrypt(dst, src)` returns
  dst); the all-zero vector (key/pt zero, ct
  `8CA64DE9C1B123A7`); the KeySizeError path (7-byte key,
  target id 900165, message length 30). All vectors
  Go-computed (`/tmp/godes.go`, box Go 1.27.2).
- `go_des_demo_triple_des() -> bool` — the TripleDES EDE
  vector (key `0123456789ABCDEF23456789ABCDEF01` +
  `456789ABCDEF0123`, pt `0123456789ABCDEF`, ct
  `F2AFD84EE809E2B5`); decrypt round-trip; the Go dst form;
  the KeySizeError path (23-byte key, target id 900165,
  message length 31). All vectors Go-computed (`/tmp/godes.go`,
  box Go 1.27.2).

## Constants (1)

- `GO_DES_BLOCK_SIZE` = 8.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **77530** (DES Encrypt input not full block),
  **77531** (DES Encrypt output not full block),
  **77532** (DES Decrypt input not full block),
  **77533** (DES Decrypt output not full block),
  **77534** (TripleDES Encrypt input not full block),
  **77535** (TripleDES Encrypt output not full block),
  **77536** (TripleDES Decrypt input not full block),
  **77537** (TripleDES Decrypt output not full block).
- Reserved, not attached: none (all eight claimed codes are live).

## Error target ids (verified free corpus-wide)

- Live: **900165** (`KeySizeError`, "crypto/des: invalid
  key size N").
- Reserved, not attached: 900166–900169.
