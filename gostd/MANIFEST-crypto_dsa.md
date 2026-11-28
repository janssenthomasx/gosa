# MANIFEST — crypto/dsa (task 170, wave 2, splice position 43)

- File: `crypto_dsa.sla` — **1,268 lines, 44,984 B**
- sha256: `cbb99acd734e723d58b75b1c9183c7418ef992560418f5a94c9298aae3a5d053`
- Oracle: Go 1.27.2 `crypto/dsa` — `dsa.go` (330 lines,
  sha256 `365b396f4541b239b03ddb8370eba2e8209c51ad4463530cecfbee5b30ea69bb`),
  mirrored under `wave2-oracle/crypto_dsa/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/dsa/`,
  box 25027) on 2026-11-29 ~05:3x CST. Only the top-level
  non-test `.go` file was mirrored for THIS package
  (1 file, 330 lines; test files were not mirrored as
  oracle sources). The whole package lives in this one
  file (`math/big` is the only dependency, and it is
  implemented in this file as `GosDsaBig` — see below);
  this file ports it in full, with no test doubles in the
  signature path. `GenerateParameters` / `GenerateKey` /
  `Sign` / `Verify` are all real implementations.
  The Go mimic program `godsa-mimic.go` (296 lines,
  sha256 `0c38ff1c963761c3974af6bc125b2b64ebd24d5a10cacb04eb0fd734d055220f`)
  implements the corpus's exact LCG + byte-consumption
  scheme and the real `crypto/dsa` Sign/Verify on toy
  params; its output `godsa-mimic.out`
  sha256 `80b1294eb3ce164fc16f81b6ebb062ddcf7112a89abcaa7de0cf751609d7b2f2`
  is the pass-2 oracle record (see WAVE2-CRYPTO-DSA-170.md).
- Splice: `splice43_dsa.sla` — **51,245 lines**,
  sha256 `7370c8890ff39bebd7f9192baa36d635084e3bdac2d949801dc68b11408f2d34`
  (base `splice42_des.sla` 49,978 lines,
  sha256 `546b2a72c299f3bcbf249c0fc2a213057d0eb8939facb462a8ffdd46e4e2a41c`;
  builder `build43_dsa.py`
  sha256 `e0783bd41900891c6fa270e89b9976a4d32c39a94467300af4557ec51dd3b925`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already
  present in the base), 0 `@extern` dropped, 7 word-boundary
  `ptr` rewritten (3 `err: ptr` fields + 1 `-> ptr` return;
  3 more `ptr` in comments were rewritten harmlessly);
  manifest `splice43_dsa.json`
  sha256 `f4f2665bb4363132e6e8787c448c948f72f21e03a0b8f7f67cad01e04ba4b13b`).
- Status: 43-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), after 5 fix iterations
  (see WAVE2-CRYPTO-DSA-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin). Single-file check
  stops at `Undefined call: go_errors_new_with_id` — a sibling-defined
  helper (errors.sla), the same seam class as aes's / crypto's
  single-file stops; a single-file-only artefact, not a defect.
  The splice is the acceptance check and it passes.

## Public API (8)

`Parameters` / `PublicKey` / `PrivateKey` and
`ErrInvalidPublicKey` (Go `crypto/dsa`; the `math/big`
`*big.Int` values are lowered to the `GosDsaBig` value
type, and the `(value, error)` returns to result structs
with an `err: ptr` field, since SLA has no multiple
return values — the io.sla / aes.sla discipline):

| fn | Go source |
|---|---|
| `go_dsa_err_invalid_public_key() -> ptr` | `ErrInvalidPublicKey` (target id 900170) |
| `go_dsa_generate_parameters(sizes: i64, rand_bytes: &Vec<u8>) -> GosDsaParamsResult` | `GenerateParameters` |
| `go_dsa_generate_key(params: &GosDsaParameters, rand_bytes: &Vec<u8>) -> GosDsaKeyResult` | `GenerateKey` |
| `go_dsa_sign(priv: &GosDsaPrivateKey, hashed: &Vec<u8>, rand_bytes: &Vec<u8>) -> GosDsaSignResult` | `Sign` |
| `go_dsa_verify(pubkey: &GosDsaPublicKey, hashed: &Vec<u8>, r: &GosDsaBig, s: &GosDsaBig) -> bool` | `Verify` |
| `go_dsa_demo_toy() -> bool` | demo: small valid params P=263/Q=131, k=5, r=104/s=41 |
| `go_dsa_demo_l1024() -> bool` | demo: L1024N160 end-to-end, structural + verify asserts |
| `go_dsa_demo_errors() -> bool` | demo: 900171 / 900172 / 900170 x2 / 900173 / Verify r=0 |

## Helpers (31, all `__go_dsa_*`)

- Error messages (byte-built, 8 pushes per line):
  `__go_dsa_err_invalid_public_key_msg` (30 bytes),
  `__go_dsa_err_invalid_sizes_msg` (34),
  `__go_dsa_err_no_params_msg` (55),
  `__go_dsa_err_short_rand_msg` (37).
- Small helpers: `__go_dsa_clone_u64` / `__go_dsa_clone_u8`
  (element-wise clones of borrowed Vecs, the des shape),
  `__go_dsa_take` (take n bytes at an offset; ok == false
  when the buffer runs out), `__go_dsa_demo_rand`
  (demo-only 32-bit LCG entropy, the exact generator the
  Go mimic implements).
- Bignum core (`GosDsaBig`, little-endian 32-bit limbs in
  `Vec<u64>`, canonical, non-negative only):
  `__go_dsa_trim`, `__go_dsa_big_zero` / `__go_dsa_big_one` /
  `__go_dsa_big_from_u64` / `__go_dsa_big_pow2` (2^exp,
  needed because a u64 literal cannot hold 2^159),
  `__go_dsa_big_is_zero`, `__go_dsa_big_clone`,
  `__go_dsa_big_cmp`, `__go_dsa_big_bitlen`,
  `__go_dsa_big_bit_at`, `__go_dsa_big_from_bytes`
  (SetBytes), `__go_dsa_big_to_bytes` (Bytes),
  `__go_dsa_big_add`, `__go_dsa_big_sub` (panics 77538),
  `__go_dsa_big_shl1` / `__go_dsa_big_shr1`,
  `__go_dsa_big_mul` (schoolbook, u64 accumulator),
  `__go_dsa_big_divmod` (restoring binary division, no
  u64 `/` or `%` anywhere; panics 77539),
  `__go_dsa_big_mod`, `__go_dsa_big_exp`
  (square-and-multiply), `__go_dsa_fermat_inverse`
  (k^(p-2) mod p, Go's own fermatInverse),
  `__go_dsa_miller_rabin_round` (one base),
  `__go_dsa_probably_prime` (Miller-Rabin, bases from the
  random buffer).

## Structs (10)

- `GosDsaBig` (limbs) — Go's `*big.Int` lowered to a
  value type: little-endian 32-bit limbs in a `Vec<u64>`
  (u32 does not exist in SLA), canonical (no trailing
  zero limbs), non-negative only; empty limbs = 0.
- `GosDsaDivmod` (q, r) — Go's `QuoRem` two-value return.
- `GosDsaParameters` (p, q, g) — Go's `Parameters`.
- `GosDsaPublicKey` (params, y) — Go's `PublicKey`.
- `GosDsaPrivateKey` (public, x) — Go's `PrivateKey`
  (the field is named `public`, not `pub`: `pub` is a
  reserved keyword in SLA and cannot be a field name).
- `GosDsaParamsResult` (params, err) — Go's
  `(params, error)` return of `GenerateParameters`.
- `GosDsaKeyResult` (priv, err) — Go's `(error)` return
  of `GenerateKey` (the key is written into the priv).
- `GosDsaSignResult` (r, s, err) — Go's
  `(r, s *big.Int, err error)` return of `Sign`.
- `GosDsaTake` (bytes, next, ok) — Go's `io.ReadFull`
  shape over an explicit buffer.
- `GosDsaPrimeResult` (prime, next, ok) — Go's
  `probablyPrime` verdict plus the next buffer offset.

## Demos (3, check-verified only)

- `go_dsa_demo_toy() -> bool` — Small valid params
  P=263, Q=131, G=4, X=7, Y=78 (4^7 mod 263),
  hash=[0x01], one-byte buffer [5] draws k=5; asserts
  r=104, s=41 (hand-computed, confirmed by the Go mimic
  against Go's real `crypto/dsa`: formulas r=104 s=41,
  Verify true, tampered s=42 false). Q.BitLen() = 8, so
  Go's own Sign/Verify accept these params.
- `go_dsa_demo_l1024() -> bool` — L1024N160 end-to-end
  on the LCG buffer (seed 12345, 65,536 bytes): asserts
  P/Q bitlens 1024/160, (P-1)%Q == 0, G^Q mod P == 1,
  ProbablyPrime(Q) and ProbablyPrime(P) true (8 rounds,
  fresh buffers), GenerateKey + Sign (seeds 999 / 31337)
  then Verify true and tampered-hash false. Exact
  oracle values (mimic pass 2): P, Q, G as printed in
  `godsa-mimic.out`; X =
  759222392923869739242951555915784812895649779987;
  r = 627656885767333590310474543540058071495765166177;
  s = 286103213412158111886253085272978936137010281377
  (Y likewise in the mimic output).
- `go_dsa_demo_errors() -> bool` — Invalid sizes (99) ->
  900171; GenerateKey without params -> 900172; Sign
  with X = 0 -> 900170; Sign with valid X but
  Q.BitLen() = 5 (P=47, Q=23 — Go rejects these params
  itself) -> 900170, and Verify on them -> false;
  GenerateParameters on a 4-byte buffer -> 900173;
  Verify r = 0 -> false.

## Constants (5)

- `GO_DSA_L1024_N160` = 0, `GO_DSA_L2048_N224` = 1,
  `GO_DSA_L2048_N256` = 2, `GO_DSA_L3072_N256` = 3
  (Go `ParameterSizes`).
- `GO_DSA_NUM_MR_TESTS` = 64 (Go `numMRTests`, FIPS 186-3
  table C.1).

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **77538** (`__go_dsa_big_sub` underflow, a < b —
  corpus-internal precondition; Go's `big.Int` would go
  negative, which this non-negative-only bignum cannot
  express), **77539** (`__go_dsa_big_divmod` divisor zero —
  Go panics on a zero modulus too).
- Reserved, not attached: 77540–77543.

## Error target ids (verified free corpus-wide)

- Live: **900170** (`ErrInvalidPublicKey`, "crypto/dsa:
  invalid public key"), **900171** (invalid
  `ParameterSizes`), **900172** (parameters not set up
  before generating key), **900173** (insufficient random
  bytes — corpus-only contract).
- Reserved, not attached: 900174–900179.
