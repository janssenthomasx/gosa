# MANIFEST — crypto/ed25519 (task 170, wave 2, splice position 46)

- File: `crypto_ed25519.sla` — **2,080 lines, 84,830 B**
- sha256: `b4d2956c9114b896ea3d64ca17c12c69d3f0774debe2b83676d8be0002b2532a`
- Oracle: Go 1.27.2 `crypto/ed25519` — `ed25519.go` (270 lines,
  sha256 `2ed97627ca36ed84fd0f32ebde7d9b51bea44678b29d2674595a337195442690`),
  mirrored under `wave2-oracle/crypto_ed25519/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/ed25519/`,
  box 25027) on 2026-11-29 ~08:1x CST. Only the top-level
  non-test `.go` file was mirrored for THIS package
  (1 file, 270 lines; test files were not mirrored as
  oracle sources). `crypto/internal/fips140/ed25519/ed25519.go`
  (328 lines,
  sha256 `a9f71d91f3fc0228524b3ea58208e89937f34cd68eb7ae2e7933664104399550`)
  and `crypto/internal/fips140/edwards25519/edwards25519.go`
  (427 lines,
  sha256 `6bc3d5ea48276f302a7d55999f5c24986012f8d65ed1749b483f641bbef7bc18`),
  `scalar.go` (352 lines,
  sha256 `b9bc9ba5a2160dccee62ccbb4371c90c5d1c654d55b8ae08f33fa29c58876050`),
  `scalarmult.go` (215 lines,
  sha256 `62d0318723b4a0ab23d106135a1581c04b8e78e3cc2c5291f353701c81d7203f`)
  were read on the box (not mirrored) for the exact FIPS
  sign/verify constructions, domain separation, point
  arithmetic and error strings. This file ports the package
  in full: `GenerateKey` / `NewKeyFromSeed` / `NewPublicKey` /
  `PublicKey.Bytes` / `PrivateKey.Bytes` / `PrivateKey.Seed` /
  `PublicKey.Equal` / `PrivateKey.Equal` / `Sign` /
  `SignWithOptions` (Ed25519ctx + Ed25519ph) / `Verify` /
  `VerifyWithOptions` are all real implementations, no test
  doubles in the Ed25519 path. The Go mimic program
  `goed25519-mimic.go` (155 lines,
  sha256 `d48770b38c65d8a88598712b238cf127e5950623cdffce5d7e8cdf641933a070`)
  implements the corpus's exact LCG + byte-consumption
  scheme and Go's real `crypto/ed25519` key generation,
  signing (pure, Ed25519ctx, Ed25519ph) and verification;
  its output `goed25519-mimic.out` (40 lines,
  sha256 `2c3da8b78a13ac6e806dede139dd7380d353bdc1d19e63aaf4e93c7f1a443028`)
  is the oracle record (see WAVE2-CRYPTO-ED25519-170.md).
  The Python model `ed25519_model.py` (299 lines,
  sha256 `221612dede9320193c9d7f9b763d2e768167835f19e9ca7f25e49ba67540a29a`)
  mirrors this file fn-by-fn (same hi/lo SHA-512, same
  extended-coordinate formulas) and reproduces every Go
  vector: MODEL-ALL-OK.
- Splice: `splice46_ed25519.sla` — **58,080 lines**,
  sha256 `801ef53239331c66f44059046af85438974ec4531813463d99d440d5981d5d16`
  (base `splice45_ecdsa.sla` 56,000 lines,
  sha256 `0f33db3aa14f782672fcf6d36171ac02ab5c0291cb37a9c09ab64ab34a424bea`;
  builder `build46_ed25519.py` (69 lines)
  sha256 `fc029d341e0ba0c184cfd53198ca42bad465818d467e59f79de215911c398112`;
  transforms: 0 `@import` dropped, 0 `@extern` dropped,
  15 word-boundary `ptr` rewritten (4 `err: ptr` fields
  + 11 `-> ptr` returns);
  manifest `splice46_ed25519.json`
  sha256 `835e59cd8c005f8a29ad204233869c32992cecfedb0795e742b8b3e06b91d7f1`).
- Status: 46-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), first try, **0 fix iterations**
  (see WAVE2-CRYPTO-ED25519-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin; log sha
  `46bfe001…` — byte-identical to the dsa/ecdh/ecdsa batches'
  installed controls). Single-file check stops at `:345`
  with a parse error on the first struct literal of a
  sibling-defined type (`GosDsaBig`, defined in
  crypto_dsa.sla, not in this file) — the same R1 seam class as
  ecdsa's `:548` / ecdh's `:516` / dsa's / aes's / crypto's
  single-file stops; a single-file-only artefact, not a
  defect. The splice is the acceptance check and it passes.

## Public API (17: 13 API + 4 demos)

`PrivateKey` / `PublicKey` (Go `crypto/ed25519`;
the 32/64-byte keys are `Vec<u8>`, the scalars are
lowered to the `GosDsaBig` value type from crypto_dsa.sla,
and the `(value, error)` returns are result structs with
an `err: ptr` field, since SLA has no multiple return
values — the io.sla / aes.sla / dsa.sla / ecdh.sla /
ecdsa.sla discipline):

| fn | Go source |
|---|---|
| `go_crypto_ed25519_generate_key(rand_bytes: &Vec<u8>) -> GosEd25519KeyResult` | `GenerateKey` |
| `go_crypto_ed25519_new_key_from_seed(seed: &Vec<u8>) -> GosEd25519KeyResult` | `NewKeyFromSeed` |
| `go_crypto_ed25519_new_public_key(data: &Vec<u8>) -> GosEd25519PubResult` | `NewPublicKey` |
| `go_crypto_ed25519_public_key_bytes(pubkey: &GosEd25519PublicKey) -> Vec<u8>` | `PublicKey.Bytes` |
| `go_crypto_ed25519_private_key_bytes(priv: &GosEd25519PrivateKey) -> Vec<u8>` | `PrivateKey.Bytes` |
| `go_crypto_ed25519_private_key_seed(priv: &GosEd25519PrivateKey) -> Vec<u8>` | `PrivateKey.Seed` |
| `go_crypto_ed25519_public_key_equal(a: &GosEd25519PublicKey, b: &GosEd25519PublicKey) -> bool` | `PublicKey.Equal` |
| `go_crypto_ed25519_private_key_equal(a: &GosEd25519PrivateKey, b: &GosEd25519PrivateKey) -> bool` | `PrivateKey.Equal` |
| `go_crypto_ed25519_sign(priv: &GosEd25519PrivateKey, msg: &Vec<u8>) -> GosEd25519SignResult` | `Sign` (pure Ed25519) |
| `go_crypto_ed25519_sign_ctx(priv: &GosEd25519PrivateKey, msg: &Vec<u8>, ctx: &Vec<u8>) -> GosEd25519SignResult` | `Sign` with `Options{Context}` (Ed25519ctx) |
| `go_crypto_ed25519_sign_ph(priv: &GosEd25519PrivateKey, digest: &Vec<u8>, ctx: &Vec<u8>, hash_id: i64) -> GosEd25519SignResult` | `Sign` with `Options{Hash: SHA-512}` (Ed25519ph; hash id 0 = SHA-512) |
| `go_crypto_ed25519_verify(pubkey: &GosEd25519PublicKey, msg: &Vec<u8>, sig: &Vec<u8>) -> bool` | `Verify` |
| `go_crypto_ed25519_verify_with_options(pub_bytes: &Vec<u8>, msg: &Vec<u8>, sig: &Vec<u8>, flag: i64, ctx: &Vec<u8>) -> GosEd25519VerifyResult` | `VerifyWithOptions` (flag 0 = Ed25519/Ed25519ctx, 1 = Ed25519ph) |
| `go_crypto_ed25519_demo_sign_verify() -> bool` | demo: LCG key, full flow + tamper cases, Go oracle values |
| `go_crypto_ed25519_demo_rfc8032() -> bool` | demo: RFC 8032 TEST 1/2/3, Go oracle values |
| `go_crypto_ed25519_demo_ph_ctx() -> bool` | demo: Ed25519ph + Ed25519ctx, Go oracle values |
| `go_crypto_ed25519_demo_errors() -> bool` | demo: every error path, target ids asserted |

## Helpers (83, all `__go_ed25519_*`)

- Error messages (byte-built, `ed25519_msgs.sla`, 162 lines,
  11 messages + 11 err fns, generated by
  `gen_msgs.py`): `__go_ed25519_msg_bad_pubkey_length`
  ("ed25519: bad public key length"),
  `__go_ed25519_msg_bad_pubkey` ("ed25519: bad public
  key"), `__go_ed25519_msg_bad_seed_length` ("ed25519:
  bad seed length"), `__go_ed25519_msg_short_rand`
  ("ed25519: insufficient random bytes" — corpus-only),
  `__go_ed25519_msg_bad_sig_length` ("ed25519: bad
  signature length"), `__go_ed25519_msg_s_out_of_range`
  ("ed25519: invalid signature"),
  `__go_ed25519_msg_r_not_on_curve` ("ed25519: invalid
  signature"), `__go_ed25519_msg_ctx_too_long`
  ("ed25519: bad Ed25519ctx context length"),
  `__go_ed25519_msg_bad_ph_hash_length` ("ed25519: bad
  Ed25519ph message hash length"),
  `__go_ed25519_msg_unsupported_hash` ("ed25519:
  expected opts.HashFunc() zero (unhashed message, for
  standard Ed25519) or SHA-512 (for Ed25519ph)"),
  `__go_ed25519_msg_invalid_options_flag` ("ed25519:
  invalid options flag" — corpus-only). The 11
  `__go_ed25519_err_*` builders return
  `go_errors_new_with_id(msg, id)` (target ids
  900214–900224). Go interpolates a length into
  900214/900218/900221/900222 (": 31", ": 63", ": 256",
  ": 3" in the mimic); the corpus messages carry the
  base text without the suffix.
- Generated constants (5 fns, `ed25519_gen.sla`, 226 lines,
  inserted at the `// __GEN_CONSTS__` marker by
  `gen_ed25519.py`, sha256 `d1a788f5…`): `__go_ed25519_d`
  (d = -121665/121666 mod p, 8 limbs),
  `__go_ed25519_l` (group order L, 8 limbs),
  `__go_ed25519_base_x` / `__go_ed25519_base_y`
  (base point, 8 limbs each — verified by decompressing
  the canonical compressed base point 5866...66),
  `__go_ed25519_sha512_k` (the 80 SHA-512 round
  constants as 160 hi/lo pushes).
- Demo vectors (21 fns, `ed25519_vecs.sla`, 212 lines,
  inserted at the `// __GEN_VECS__` marker by
  `gen_vecs.py`): `__go_ed25519_vec_rfc1_seed` /
  `__go_ed25519_vec_rfc1_pub` /
  `__go_ed25519_vec_rfc1_sig` (and the same three for
  rfc2, rfc3), `__go_ed25519_vec_lcg_seed` /
  `__go_ed25519_vec_lcg_pub` /
  `__go_ed25519_vec_lcg_sig`, `__go_ed25519_vec_ph_sig` /
  `__go_ed25519_vec_ctx_sig`, `__go_ed25519_vec_msg_hello` /
  `__go_ed25519_vec_ctx_test` / `__go_ed25519_vec_ctx1` /
  `__go_ed25519_vec_sha512_hello`,
  `__go_ed25519_vec_s_eq_l` (S = L, little-endian),
  `__go_ed25519_vec_y_eq_p` (y = p),
  `__go_ed25519_vec_y2` (y = 2, no square root) — all
  from `goed25519-mimic.out` except the three computed
  values (S = L, y = p, y = 2) and the SHA-512 digest
  (hashlib).
- SHA-512 (in-file, hi/lo limbs — verified line-for-line
  against hashlib in Python before writing, 11 vectors):
  `__go_ed25519_w64` (pair constructor, masks inputs),
  `__go_ed25519_w64_add` (64-bit add with explicit
  carry, no u64-wrap reliance),
  `__go_ed25519_w64_rotr` (rotate right 1..63, with the
  n >= 32 half-swap and the m == 0 plain swap),
  `__go_ed25519_w64_shr` (logical shift 1..31),
  `__go_ed25519_w64_xor`, `__go_ed25519_w64_ch`,
  `__go_ed25519_w64_maj`, `__go_ed25519_sha512` (the
  full FIPS 180-4 compression; K/H0 constants verified
  from first principles — cube roots of the first 80
  primes / square roots of the first 8 primes via
  Decimal), `__go_ed25519_concat` (byte-vector
  concatenation, borrows in, fresh Vec out).
- Point arithmetic (extended coordinates, Hisil
  add-2008-hwcd / dbl-2008-hwcd, all through the dsa
  bignum `GosDsaBig` and the ecdh F(2^255-19) fe layer):
  `__go_ed25519_point_identity`,
  `__go_ed25519_point_from_affine`,
  `__go_ed25519_point_clone`, `__go_ed25519_point_neg`,
  `__go_ed25519_point_is_identity`,
  `__go_ed25519_point_add`, `__go_ed25519_point_double`,
  `__go_ed25519_point_scalarmult` (double-and-add from
  the MSB — the ecdh point_mul shape),
  `__go_ed25519_point_equal` (projective cross-product
  comparison), `__go_ed25519_exp_p_plus_3_over_8`
  (2^252 - 2), `__go_ed25519_exp_p_minus_1_over_4`
  (2^253 - 5), `__go_ed25519_sqrt_minus_one`
  (2^((p-1)/4) mod p), `__go_ed25519_sqrt_ratio`
  (x = (u/v)^((p+3)/8) with the sqrt(-1) retry),
  `__go_ed25519_base_point`,
  `__go_ed25519_point_compress`,
  `__go_ed25519_point_decompress` (y reduced mod p —
  Go does NOT reject y >= p; ok is false only when x
  has no square root).
- Seed / domain separation / reduction:
  `__go_ed25519_expand_seed` (SHA-512(seed) -> the
  clamped scalar a + the 32-byte prefix),
  `__go_ed25519_clamp_bytes` (RFC 8032 5.1.5 clamp,
  byte ops through u64 — no u8 bitwise ops exist in
  the corpus), `__go_ed25519_dom2` (Go's domain
  separation: empty for pure, prefix + flag + length
  + context otherwise), `__go_ed25519_dom_prefix`
  ("SigEd25519 no Ed25519 collisions", byte-built),
  `__go_ed25519_reduce_mod_l` (64-byte LE digest mod L
  via divmod).
- Empty sentinels: `__go_ed25519_empty_private_key` /
  `__go_ed25519_empty_public_key`.
- Signing / verification cores:
  `__go_ed25519_sign_core` (r = H(dom2 || prefix ||
  msg) mod L, R = r*B, k = H(dom2 || R || A || msg)
  mod L, S = (r + k*a) mod L, sig = R || S),
  `__go_ed25519_verify_core` ([S]B == R + [k]A with
  projective equality; malformed inputs return an
  error id, a well-formed mismatch returns ok=false
  with a nil error — Go's VerifyWithOptions shape).
- Demo helper: `__go_ed25519_zero_bytes`.

## Structs (11)

- `GosEd25519PublicKey` (bytes) — Go's `PublicKey`
  (the 32-byte compressed encoding; the point is
  decoded on demand, never stored decoded).
- `GosEd25519PrivateKey` (seed, public) — Go's
  `PrivateKey` (the 32-byte seed plus the 32-byte
  public key — Go's 64-byte private key layout; the
  field is named `public`, not `pub`: `pub` is a
  reserved keyword in SLA).
- `GosEd25519Point` (x, y, t, z) — an extended-
  coordinate Edwards point (T = X*Y/Z; identity
  (0, 1, 0, 1)).
- `GosEd25519W64` (hi, lo) — a 64-bit SHA-512 word
  as two 32-bit limbs (each kept below 2^32).
- `GosEd25519KeyResult` (key, err) — Go's
  `(PrivateKey, error)` return of `GenerateKey` /
  `NewKeyFromSeed`.
- `GosEd25519PubResult` (key, err) — Go's
  `(PublicKey, error)` return of `NewPublicKey`.
- `GosEd25519SignResult` (sig, err) — Go's
  `([]byte, error)` return of `Sign` /
  `SignWithOptions`.
- `GosEd25519VerifyResult` (ok, err) — Go's
  `(bool, error)` return of `VerifyWithOptions`.
- `GosEd25519SqrtResult` (x, ok) — a square-root
  result (ok == false when no root exists).
- `GosEd25519DecompressResult` (point, ok) — a
  decompressed point (ok == false when x has no
  square root).
- `GosEd25519Expanded` (a, prefix) — SHA-512(seed):
  the clamped scalar a plus the 32-byte prefix.

## Demos (4, check-verified only)

- `go_crypto_ed25519_demo_sign_verify() -> bool` — LCG
  key (seed 0xC0FFEE) full flow against the Go oracle
  values in `goed25519-mimic.out`: generate -> the
  Go-computed public key; sign "hello ed25519" -> the
  Go-computed signature; verify ok; empty-message sign
  + verify ok; tampered message fails; tampered
  signature fails; non-canonical S (top bits set)
  fails; PrivateKey.Bytes == seed || public;
  Seed round-trip; key equality (same seed equal,
  public-key equality).
- `go_crypto_ed25519_demo_rfc8032() -> bool` — RFC 8032
  section 7.1 TEST 1 (empty message), TEST 2 (0x72),
  TEST 3 (0xaf82): seed -> public key, sign -> the RFC
  signature, verify ok — all asserted against the
  mimic's RFC vectors.
- `go_crypto_ed25519_demo_ph_ctx() -> bool` — Ed25519ph
  (digest = SHA-512("hello ed25519"), context
  "test-ctx") -> the Go-computed ph signature, verify
  ok, wrong context fails; Ed25519ctx ("hello
  ed25519", context "ctx1") -> the Go-computed ctx
  signature, verify ok, wrong context ("ctx2") fails.
- `go_crypto_ed25519_demo_errors() -> bool` — the error
  paths, target ids asserted: 900214 (public key 31
  bytes), 900215 (public key y=2, no square root),
  900216 (seed 31 bytes), 900217 (generate_key with 16
  random bytes), 900218 (signature 63 bytes), 900219
  (S == L), 900220 (R with y=2), 900221 (context 256
  bytes), 900222 (Ed25519ph digest 3 bytes), 900223
  (Ed25519ph hash id 1), 900224 (verify flag 2). Plus
  the two Go-verified non-errors: y == p decodes
  (new_public_key succeeds) and verifies false, and
  the all-zero public key decodes (y=0 is a point)
  and verifies false. All 11 live ids are asserted
  by this demo.

## Constants (4 `const` items)

- `GO_ED25519_PUBLIC_KEY_SIZE: i64 = 32`
- `GO_ED25519_PRIVATE_KEY_SIZE: i64 = 64`
- `GO_ED25519_SEED_SIZE: i64 = 32`
- `GO_ED25519_SIGNATURE_SIZE: i64 = 64`

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: none. This package attaches no new panic codes
  (0 `panic(` calls in the file).
- Reserved, not attached: 77552–77555.

## Error target ids (verified free corpus-wide)

- Live: **900214** ("ed25519: bad public key length"),
  **900215** ("ed25519: bad public key"),
  **900216** ("ed25519: bad seed length"),
  **900217** ("ed25519: insufficient random bytes" —
  corpus-only, same contract as ecdsa 900209),
  **900218** ("ed25519: bad signature length"),
  **900219** ("ed25519: invalid signature" — S >= L),
  **900220** ("ed25519: invalid signature" — R not on
  the curve), **900221** ("ed25519: bad Ed25519ctx
  context length"), **900222** ("ed25519: bad
  Ed25519ph message hash length"), **900223**
  ("ed25519: expected opts.HashFunc() zero (unhashed
  message, for standard Ed25519) or SHA-512 (for
  Ed25519ph)"), **900224** ("ed25519: invalid options
  flag" — corpus-only: Go has no flag parameter; the
  corpus verify_with_options flag must be 0 or 1).
  All 11 live ids are asserted by demo_errors (see
  Demos above). No id in this batch has a missing call
  site.
- Reserved, not attached: 900225–900233.
