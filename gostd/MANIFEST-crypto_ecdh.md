# MANIFEST — crypto/ecdh (task 170, wave 2, splice position 44)

- File: `crypto_ecdh.sla` — **2,050 lines, 70,174 B**
- sha256: `af484cc9a4c2c78c6f76704cac043ac8538bef23ebeab8ddf28f77493e4f892a`
- Oracle: Go 1.27.2 `crypto/ecdh` — `ecdh.go` (174 lines,
  sha256 `63e3e45ac9791f633e28bebeed63cee570a1868f2aa1064741e8a302ffc79ec8`),
  `nist.go` (227 lines,
  sha256 `1c4f8e4e6d809ab78d22a2255b237cfddb2e957b57c07927ef7fb414ff622953`),
  `x25519.go` (150 lines,
  sha256 `6dff1337f8540910d0bed609b7acf338e365c26be56df9d6cd60fd6b49afa41e`),
  mirrored under `wave2-oracle/crypto_ecdh/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/ecdh/`,
  box 25027) on 2026-11-29 ~06:3x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (3 files, 551 lines; test files were not mirrored as
  oracle sources). This file ports the package in full:
  NIST P-256/P-384/P-521 and X25519; `GenerateKey` /
  `NewPrivateKey` / `NewPublicKey` / `ECDH` /
  `PrivateKey.Bytes` / `PublicKey.Bytes` /
  `PrivateKey.PublicKey` / `PublicKey.Equal` /
  `PrivateKey.Equal` are all real implementations, no test
  doubles in the ECDH path. The Go mimic program
  `goecdh-mimic.go` (105 lines,
  sha256 `630352823cac39d5f3e604e0fc3a4189c4d1f6be3c4e24f084493e5b1e39c567`)
  implements the corpus's exact LCG + byte-consumption
  scheme and the real `crypto/ecdh` key generation and
  ECDH on the scalar-1 and C0FFEE scalars; its output
  `goecdh-mimic.out` (22 lines,
  sha256 `bb69cbeced42262a440e38fcdd1939c51d149c6ba32d6c3d195a26330c9890fe`)
  is the oracle record (see WAVE2-CRYPTO-ECDH-170.md).
  The X25519 vectors in it were cross-checked against an
  independent pure-Python RFC 7748 ladder and are
  byte-identical.
- Splice: `splice44_ecdh.sla` — **53,294 lines**,
  sha256 `dabaa732c2505ec86ba7f5c32c154e689a0c40049da42063eb2f160221539415`
  (base `splice43_dsa.sla` 51,245 lines,
  sha256 `7370c8890ff39bebd7f9192baa36d635084e3bdac2d949801dc68b11408f2d34`;
  builder `build44_ecdh.py`
  sha256 `1ab5b8adedbe4baf016ab4f622a627f56b81b37c40ce19c3892eca18eb7a182e`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already
  present in the base), 0 `@extern` dropped, 10 word-boundary
  `ptr` rewritten (3 `err: ptr` fields + 6 `-> ptr` returns;
  1 more `ptr` in a comment was rewritten harmlessly);
  manifest `splice44_ecdh.json`
  sha256 `57b93a6da6e329b854f1ab3dc9cc7934a9db3b0b0375cae850e3460e686472c3`).
- Status: 44-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), first try, 0 fix iterations
  (see WAVE2-CRYPTO-ECDH-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin). Single-file check
  stops at `:516` with a parse error on the first struct literal
  of a sibling-defined type (`GosDsaBig`, defined in
  crypto_dsa.sla, not in this file) — the same R1 seam class as
  dsa's / aes's / crypto's single-file stops, one stage earlier
  (parse, not type-check); a single-file-only artefact, not a
  defect. The splice is the acceptance check and it passes.

## Public API (25)

`Curve` / `PublicKey` / `PrivateKey` (Go `crypto/ecdh`;
the `*big.Int` scalars are lowered to the `GosDsaBig`
value type from crypto_dsa.sla, the `[]byte` keys to
`Vec<u8>`, and the `(value, error)` returns to result
structs with an `err: ptr` field, since SLA has no
multiple return values — the io.sla / aes.sla /
dsa.sla discipline; the curve is an `i64` id, 0 P-256,
1 P-384, 2 P-521, 3 X25519):

| fn | Go source |
|---|---|
| `go_crypto_ecdh_err_invalid_private_key() -> ptr` | `ErrInvalidPrivateKey`, target id 900180 (NIST) |
| `go_crypto_ecdh_err_invalid_private_key_size() -> ptr` | `ErrInvalidPrivateKey`, target id 900181 (X25519) |
| `go_crypto_ecdh_err_invalid_public_key() -> ptr` | `ErrInvalidPublicKey`, target id 900182 |
| `go_crypto_ecdh_err_curve_mismatch() -> ptr` | curve mismatch in `ECDH`, target id 900183 |
| `go_crypto_ecdh_err_bad_x25519_remote() -> ptr` | `ECDH` all-zero X25519 result, target id 900184 |
| `go_crypto_ecdh_err_short_rand() -> ptr` | insufficient random bytes, target id 900185 (corpus-only contract) |
| `go_crypto_ecdh_p256() -> i64` | `P256()` (id 0) |
| `go_crypto_ecdh_p384() -> i64` | `P384()` (id 1) |
| `go_crypto_ecdh_p521() -> i64` | `P521()` (id 2) |
| `go_crypto_ecdh_x25519() -> i64` | `X25519()` (id 3) |
| `go_crypto_ecdh_curve_name(curve: i64) -> Vec<u8>` | `Curve.String()` ("P-256" / "P-384" / "P-521" / "X25519") |
| `go_crypto_ecdh_generate_key(curve: i64, rand_bytes: &Vec<u8>) -> GosEcdhKeyResult` | `GenerateKey` |
| `go_crypto_ecdh_new_private_key(curve: i64, key: &Vec<u8>) -> GosEcdhKeyResult` | `NewPrivateKey` |
| `go_crypto_ecdh_new_public_key(curve: i64, key: &Vec<u8>) -> GosEcdhPubResult` | `NewPublicKey` |
| `go_crypto_ecdh_ecdh(priv: &GosEcdhPrivateKey, pubkey: &GosEcdhPublicKey) -> GosEcdhSecretResult` | `PrivateKey.ECDH` |
| `go_crypto_ecdh_private_key_bytes(priv: &GosEcdhPrivateKey) -> Vec<u8>` | `PrivateKey.Bytes` |
| `go_crypto_ecdh_public_key_bytes(pubkey: &GosEcdhPublicKey) -> Vec<u8>` | `PublicKey.Bytes` |
| `go_crypto_ecdh_private_key_public(priv: &GosEcdhPrivateKey) -> GosEcdhPublicKey` | `PrivateKey.PublicKey` |
| `go_crypto_ecdh_private_key_curve(priv: &GosEcdhPrivateKey) -> i64` | `PrivateKey.Curve` |
| `go_crypto_ecdh_public_key_curve(pubkey: &GosEcdhPublicKey) -> i64` | `PublicKey.Curve` |
| `go_crypto_ecdh_public_key_equal(a: &GosEcdhPublicKey, b: &GosEcdhPublicKey) -> bool` | `PublicKey.Equal` |
| `go_crypto_ecdh_private_key_equal(a: &GosEcdhPrivateKey, b: &GosEcdhPrivateKey) -> bool` | `PrivateKey.Equal` |
| `go_crypto_ecdh_demo_nist() -> bool` | demo: NIST end-to-end, Go oracle values |
| `go_crypto_ecdh_demo_x25519() -> bool` | demo: X25519 end-to-end, Go oracle values |
| `go_crypto_ecdh_demo_errors() -> bool` | demo: 900180 x2 / 900181 / 900182 x2 / 900183 / 900184 / 900185 / Equal |

## Helpers (89, all `__go_ecdh_*`)

- Error messages (byte-built): `__go_ecdh_msg_invalid_private_key`
  ("crypto/ecdh: invalid private key"), `__go_ecdh_msg_invalid_private_key_size`
  ("crypto/ecdh: invalid private key size"),
  `__go_ecdh_msg_invalid_public_key` ("crypto/ecdh: invalid public key"),
  `__go_ecdh_msg_curve_mismatch` ("crypto/ecdh: private and public key are on different curves"),
  `__go_ecdh_msg_bad_x25519_remote` ("crypto/ecdh: bad X25519 remote public key"),
  `__go_ecdh_msg_short_rand` ("crypto/ecdh: insufficient random bytes");
  curve names `__go_ecdh_msg_p256_name` / `__go_ecdh_msg_p384_name` /
  `__go_ecdh_msg_p521_name` / `__go_ecdh_msg_x25519_name`.
- Small helpers: `__go_ecdh_clone_u8` (element-wise clone of a
  borrowed `Vec<u8>`, the des shape), `__go_ecdh_take` (take n
  bytes at an offset; ok == false when the buffer runs out),
  `__go_ecdh_slice_u8` (take n bytes, no ok — caller
  guarantees the range), `__go_ecdh_is_zero_bytes`,
  `__go_ecdh_demo_rand` (demo-only 32-bit LCG entropy, the
  exact generator the Go mimic implements).
- Curve accessors (dispatch on the i64 curve id):
  `__go_ecdh_curve_size` (32 / 48 / 66 / 32),
  `__go_ecdh_curve_is_x25519`, `__go_ecdh_curve_p` /
  `__go_ecdh_curve_a` / `__go_ecdh_curve_b` /
  `__go_ecdh_curve_gx` / `__go_ecdh_curve_gy` /
  `__go_ecdh_curve_n` (each delegates to a generated
  `__go_ecdh_p256_*` / `__go_ecdh_p384_*` /
  `__go_ecdh_p521_*` builder), `__go_ecdh_curve_generator`
  (the `GosEcdhPoint` G), `__go_ecdh_p25519` (2^255-19,
  built from u64 limbs — a literal cannot hold it).
- Field arithmetic over Fp (all through the dsa bignum
  `GosDsaBig`, `__go_dsa_big_*`): `__go_ecdh_fe_add` /
  `__go_ecdh_fe_sub` (never negative — adds p first) /
  `__go_ecdh_fe_mul` / `__go_ecdh_fe_mul_small` /
  `__go_ecdh_fe_sqr` (clones one side first — the dsa
  fix-3 shape, two borrows of the same place is a
  BorrowConflict) / `__go_ecdh_fe_inv` (Fermat, via
  `__go_dsa_fermat_inverse`) / `__go_ecdh_fe_neg` /
  `__go_ecdh_fe_from_bytes` / `__go_ecdh_fe_to_be_fixed`;
  little-endian bignum I/O `__go_ecdh_big_from_le_bytes` /
  `__go_ecdh_big_to_le_fixed` (X25519 encodings).
- Point arithmetic (short Weierstrass, affine):
  `__go_ecdh_point_inf` / `__go_ecdh_point_clone` /
  `__go_ecdh_point_double` / `__go_ecdh_point_add` /
  `__go_ecdh_point_mul` (double-and-add from the most
  significant bit) / `__go_ecdh_point_on_curve` /
  `__go_ecdh_point_encode` (SEC 1 uncompressed 0x04 ||
  X || Y) / `__go_ecdh_decode_point`.
- X25519 (RFC 7748, `x25519.go` line-for-line):
  `__go_ecdh_x25519_basepoint` ([9, 0, ...]),
  `__go_ecdh_u8_bit`, `__go_ecdh_x25519_scalarmult`
  (the Montgomery ladder; `swap ^= b` is written as
  `(swap != b)` — `^` is not used; the conditional
  swaps are if-blocks, the probe shape).
- Key construction: `__go_ecdh_empty_public_key` /
  `__go_ecdh_empty_private_key`,
  `__go_ecdh_nist_private_key` (scalar * G, uncompressed
  public key).
- Demo scalar builders: `__go_ecdh_demo_zeros` /
  `__go_ecdh_demo_one32` / `__go_ecdh_demo_one48` /
  `__go_ecdh_demo_one66` / `__go_ecdh_demo_c0ffee32` /
  `__go_ecdh_demo_c0ffee48` / `__go_ecdh_demo_c0ffee66`.
- Generated block (32 fns, `ecdh_gen.sla`, inserted at the
  `// __GEN_BLOCK__` marker by `gen_params_ecdh.py`;
  tables verbatim from `nist.go`): `__go_ecdh_p256_p` /
  `__go_ecdh_p256_a` / `__go_ecdh_p256_b` /
  `__go_ecdh_p256_gx` / `__go_ecdh_p256_gy` /
  `__go_ecdh_p256_n` (and the same six for p384, p521);
  demo expected values `__go_ecdh_expect_p256_c0ffee_pub_x` /
  `__go_ecdh_expect_p256_c0ffee_pub_y` /
  `__go_ecdh_expect_p256_shared` (and the same three for
  p384, p521) and `__go_ecdh_expect_x25519_alice_pub` /
  `__go_ecdh_expect_x25519_bob_pub` /
  `__go_ecdh_expect_x25519_shared`; X25519 demo private
  keys `__go_ecdh_demo_x25519_alice_priv` /
  `__go_ecdh_demo_x25519_bob_priv` (32 little-endian bytes
  each, Go's test vectors).

## Structs (7)

- `GosEcdhPublicKey` (curve, bytes) — Go's `PublicKey`
  (the field is named `curve`, an i64 id; Go's `Curve`
  interface is lowered to the id).
- `GosEcdhPrivateKey` (curve, bytes, scalar, public_key) —
  Go's `PrivateKey` (the field is named `public_key`, not
  `pub`: `pub` is a reserved keyword in SLA and cannot be
  a field name; the scalar is kept as `GosDsaBig` so ECDH
  needs no re-parse).
- `GosEcdhPoint` (x, y, inf) — an affine short-Weierstrass
  point; `inf` is the point at infinity (no coordinates).
- `GosEcdhKeyResult` (key, err) — Go's
  `(PrivateKey, error)` return of `GenerateKey` /
  `NewPrivateKey`.
- `GosEcdhPubResult` (key, err) — Go's
  `(PublicKey, error)` return of `NewPublicKey`.
- `GosEcdhSecretResult` (secret, err) — Go's
  `([]byte, error)` return of `ECDH`.
- `GosEcdhTake` (bytes, next, ok) — Go's `io.ReadFull`
  shape over an explicit buffer (the dsa shape).

## Demos (3, check-verified only)

- `go_crypto_ecdh_demo_nist() -> bool` — NIST end-to-end
  against the Go oracle values in `goecdh-mimic.out`:
  P-256 / P-384 / P-521 each with scalar 1 -> the
  generator, and the C0FFEE scalar -> the Go-computed
  public key (x and y both asserted), then ECDH both
  ways -> the Go-computed shared secret; plus a
  `GenerateKey` round-trip on P-256 (self-consistency
  only: the drawn scalar is LCG-determined, not a Go
  vector — asserts the public point is on the curve and
  a self-ECDH yields a 32-byte secret).
- `go_crypto_ecdh_demo_x25519() -> bool` — X25519
  end-to-end against the Go oracle values: Alice's and
  Bob's public keys (Go's test vectors, also
  cross-checked against an independent pure-Python
  RFC 7748 ladder) and the shared secret, both
  directions; plus a `GenerateKey` round-trip
  (self-consistency only).
- `go_crypto_ecdh_demo_errors() -> bool` — Zero scalar ->
  900180; short scalar (31 bytes) -> 900180; X25519 short
  scalar -> 900181; bad-prefix public key -> 900182;
  point not on the curve (1, 1) -> 900182; curve mismatch
  in ECDH -> 900183; X25519 zero remote public key ->
  900184; `GenerateKey` with an empty buffer -> 900185;
  `Equal`: same key true (public and private), different
  curve false.

## Constants (4)

- `GO_CRYPTO_ECDH_P256` = 0, `GO_CRYPTO_ECDH_P384` = 1,
  `GO_CRYPTO_ECDH_P521` = 2, `GO_CRYPTO_ECDH_X25519` = 3
  (the curve ids; Go has no such constants — these are
  the corpus's lowering of Go's `Curve` interface).

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: none. This package attaches no new panic codes.
- Reserved, not attached: 77544–77547.

## Error target ids (verified free corpus-wide)

- Live: **900180** (invalid private key, NIST,
  "crypto/ecdh: invalid private key"), **900181**
  (invalid private key size, X25519, "crypto/ecdh:
  invalid private key size"), **900182** (invalid public
  key, "crypto/ecdh: invalid public key"), **900183**
  (curve mismatch, "crypto/ecdh: private and public key
  are on different curves"), **900184** (bad X25519
  remote input, "crypto/ecdh: bad X25519 remote public
  key"), **900185** (insufficient random bytes,
  "crypto/ecdh: insufficient random bytes" — corpus-only
  contract).
- Reserved, not attached: 900186–900189.
