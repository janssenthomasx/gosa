# MANIFEST — crypto/ecdsa (task 170, wave 2, splice position 45)

- File: `crypto_ecdsa.sla` — **2,706 lines, 118,782 B**
- sha256: `456bee06229c4b62837dcf75034da91904fd08c460249a777ca39f86829302a2`
- Oracle: Go 1.27.2 `crypto/ecdsa` — `ecdsa.go` (649 lines,
  sha256 `8c75b5a8382beb6728e0862f4ca32f525cc1328962097c29263919b669012c68`),
  `ecdsa_legacy.go` (220 lines,
  sha256 `b35d1db7a48be3aa89d1823f0f4d87c938cd850bfef784ebb9c6c3bfe6604790`),
  `boring.go` (106 lines,
  sha256 `30b4e7f54b42cf2236c804c10c73369a3dd48561363a48fda1f46e0c605eb505`),
  `notboring.go` (16 lines,
  sha256 `a723fd5b176febb6a5435861b5273ed9cf173f4f18aedabc0f1937806e57efd7`),
  mirrored under `wave2-oracle/crypto_ecdsa/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/ecdsa/`,
  box 25027) on 2026-11-29 ~07:0x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (4 files, 991 lines; test files were not mirrored as
  oracle sources). `crypto/internal/fips140/ecdsa/ecdsa.go`
  and `hmacdrbg.go` were read on the box (not mirrored)
  for the exact FIPS sign/verify + HMAC_DRBG
  constructions and the exact error strings. This file
  ports the package in full: P-224 / P-256 / P-384 /
  P-521, `GenerateKey` / `ParseRawPrivateKey` /
  `PrivateKey.Bytes` / `ParseUncompressedPublicKey` /
  `PublicKey.Bytes` / `PublicKey.Equal` /
  `PrivateKey.Equal` / `PublicKey.ECDH` /
  `PrivateKey.ECDH` / `Sign` / `SignASN1` /
  `SignDeterministic` / `Verify` / `VerifyASN1` are all
  real implementations, no test doubles in the ECDSA
  path. The Go mimic program `goecdsa-mimic.go`
  (282 lines,
  sha256 `20fd36f8764f7a28c694d1f3a4cd5677c96f9ab4e8b12aebe2b7265f45e83e89`)
  implements the corpus's exact LCG + byte-consumption
  scheme and Go's real `crypto/ecdsa` key generation,
  signing (randomized B.5.2 k-draw and RFC 6979
  deterministic) and verification on all four curves;
  its output `goecdsa-mimic.out` (48 lines,
  sha256 `9bed61609c05d53ae2bce242e40a8ab66e237fb7c91f6c1ac2a8bb5de34a30a0`)
  is the oracle record (see WAVE2-CRYPTO-ECDSA-170.md).
  The DER-strictness probes `goder-edge.go` (63 lines,
  sha256 `865e17f3b646db54dcf2276eef3e1f166862e9b112df7cdc30d7e1e7da7f5826`)
  and `goder-edge2.go` (47 lines,
  sha256 `2552622ed88e74d0916fb630c23d81a2860a1eb7ce0e79c55251a9810bf384d3`)
  confirm Go's real `VerifyASN1` rejects non-minimal
  DER, a stripped pad, and trailing bytes.
- Splice: `splice45_ecdsa.sla` — **56,000 lines**,
  sha256 `0f33db3aa14f782672fcf6d36171ac02ab5c0291cb37a9c09ab64ab34a424bea`
  (base `splice44_ecdh.sla` 53,294 lines,
  sha256 `dabaa732c2505ec86ba7f5c32c154e689a0c40049da42063eb2f160221539415`;
  builder `build45_ecdsa.py`
  sha256 `7356fa7784a0f4a782739eb64c66a1d9f6e65caf2708356d1b90f89bce9d0377`;
  transforms: 0 `@import` dropped, 0 `@extern` dropped,
  27 word-boundary `ptr` rewritten (7 `err: ptr` fields
  + 20 `-> ptr` returns);
  manifest `splice45_ecdsa.json`
  sha256 `03561153414b50c355f1e43e19998c4b956dedc9413a4bc5047d5b9619da5894`).
- Status: 45-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), after 2 fix iterations
  (see WAVE2-CRYPTO-ECDSA-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin). Single-file check
  stops at `:548` with a parse error on the first struct literal
  of a sibling-defined type (`GosEcdhPublicKey`, defined in
  crypto_ecdh.sla, not in this file) — the same R1 seam class as
  ecdh's `:516` / dsa's / aes's / crypto's single-file stops;
  a single-file-only artefact, not a defect. The splice is the
  acceptance check and it passes.

## Public API (23)

`PrivateKey` / `PublicKey` (Go `crypto/ecdsa`;
the `*big.Int` scalars are lowered to the `GosDsaBig`
value type from crypto_dsa.sla, the `[]byte` keys to
`Vec<u8>`, and the `(value, error)` returns to result
structs with an `err: ptr` field, since SLA has no
multiple return values — the io.sla / aes.sla /
dsa.sla / ecdh.sla discipline; the curve is an `i64`
id, 4 P-224, 0 P-256, 1 P-384, 2 P-521):

| fn | Go source |
|---|---|
| `go_crypto_ecdsa_p224() -> i64` | `P224()` (id 4) |
| `go_crypto_ecdsa_p256() -> i64` | `P256()` (id 0) |
| `go_crypto_ecdsa_p384() -> i64` | `P384()` (id 1) |
| `go_crypto_ecdsa_p521() -> i64` | `P521()` (id 2) |
| `go_crypto_ecdsa_sha256_hash_id() -> i64` | hash id 0 = SHA-256 (the only hash `sign_deterministic` accepts) |
| `go_crypto_ecdsa_curve_name(curve: i64) -> Vec<u8>` | `Curve.Params().Name` ("P-224" / "P-256" / "P-384" / "P-521") |
| `go_crypto_ecdsa_generate_key(curve: i64, rand_bytes: &Vec<u8>) -> GosEcdsaKeyResult` | `GenerateKey` |
| `go_crypto_ecdsa_parse_raw_private_key(curve: i64, data: &Vec<u8>) -> GosEcdsaKeyResult` | `ParseRawPrivateKey` |
| `go_crypto_ecdsa_private_key_bytes(priv: &GosEcdsaPrivateKey) -> GosEcdsaBytesResult` | `PrivateKey.Bytes` |
| `go_crypto_ecdsa_parse_uncompressed_public_key(curve: i64, data: &Vec<u8>) -> GosEcdsaPubResult` | `ParseUncompressedPublicKey` |
| `go_crypto_ecdsa_public_key_bytes(pubkey: &GosEcdsaPublicKey) -> GosEcdsaBytesResult` | `PublicKey.Bytes` |
| `go_crypto_ecdsa_public_key_equal(a: &GosEcdsaPublicKey, b: &GosEcdsaPublicKey) -> bool` | `PublicKey.Equal` |
| `go_crypto_ecdsa_private_key_equal(a: &GosEcdsaPrivateKey, b: &GosEcdsaPrivateKey) -> bool` | `PrivateKey.Equal` |
| `go_crypto_ecdsa_public_key_ecdh(pubkey: &GosEcdsaPublicKey) -> GosEcdsaEcdhPubResult` | `PublicKey.ECDH` |
| `go_crypto_ecdsa_private_key_ecdh(priv: &GosEcdsaPrivateKey) -> GosEcdsaEcdhPrivResult` | `PrivateKey.ECDH` |
| `go_crypto_ecdsa_sign(rand_bytes: &Vec<u8>, priv: &GosEcdsaPrivateKey, hash: &Vec<u8>) -> GosEcdsaPairResult` | `Sign` (r, s) |
| `go_crypto_ecdsa_sign_asn1(rand_bytes: &Vec<u8>, priv: &GosEcdsaPrivateKey, hash: &Vec<u8>) -> GosEcdsaSignResult` | `SignASN1` |
| `go_crypto_ecdsa_sign_deterministic(priv: &GosEcdsaPrivateKey, hash: &Vec<u8>, hash_id: i64) -> GosEcdsaSignResult` | `SignDeterministic` (hash id 0 = SHA-256 only) |
| `go_crypto_ecdsa_verify(pubkey: &GosEcdsaPublicKey, hash: &Vec<u8>, r: &GosDsaBig, s: &GosDsaBig) -> bool` | `Verify` |
| `go_crypto_ecdsa_verify_asn1(pubkey: &GosEcdsaPublicKey, hash: &Vec<u8>, sig: &Vec<u8>) -> bool` | `VerifyASN1` |
| `go_crypto_ecdsa_demo_sign_verify() -> bool` | demo: P-256 sign/verify full flow, Go oracle values |
| `go_crypto_ecdsa_demo_keys() -> bool` | demo: key generation on all four curves, Go oracle values |
| `go_crypto_ecdsa_demo_errors() -> bool` | demo: every error path, target ids asserted |

## Helpers (118, all `__go_ecdsa_*`)

- Error messages (byte-built, `ecdsa_msg.sla`, 312 lines,
  20 messages + 20 err fns, generated by
  `gen_msg_ecdsa.py`): `__go_ecdsa_msg_unsupported_ecdh`
  ("ecdsa: unsupported curve by crypto/ecdh"),
  `__go_ecdsa_msg_invalid_uncompressed` ("ecdsa: invalid
  uncompressed public key"),
  `__go_ecdsa_msg_unsupported_parse_pub` ("ecdsa: curve
  not supported by ParseUncompressedPublicKey"),
  `__go_ecdsa_msg_unsupported_pub_bytes` ("ecdsa: curve
  not supported by PublicKey.Bytes"),
  `__go_ecdsa_msg_unsupported_parse_raw` ("ecdsa: curve
  not supported by ParseRawPrivateKey"),
  `__go_ecdsa_msg_unsupported_priv_bytes` ("ecdsa: curve
  not supported by PrivateKey.Bytes"),
  `__go_ecdsa_msg_empty_hash` ("ecdsa: hash cannot be
  empty"), `__go_ecdsa_msg_scalar_too_large` ("ecdsa:
  private key scalar too large"),
  `__go_ecdsa_msg_scalar_zero_or_negative` ("ecdsa:
  private key scalar is zero or negative"),
  `__go_ecdsa_msg_unsupported_deterministic` ("ecdsa:
  curve not supported by deterministic signatures"),
  `__go_ecdsa_msg_hash_unavailable` ("ecdsa: requested
  hash function unavailable" — the corpus form of Go's
  message, which appends ": <hash name>"),
  `__go_ecdsa_msg_r_is_zero` ("ecdsa: internal error:
  r is zero"), `__go_ecdsa_msg_s_is_zero` ("ecdsa:
  internal error: s is zero"),
  `__go_ecdsa_msg_invalid_scalar_length` ("invalid
  scalar length"), `__go_ecdsa_msg_invalid_pub_encoding`
  ("ecdsa: invalid public key encoding"),
  `__go_ecdsa_msg_input_overflows` ("input overflows
  the modulus"), `__go_ecdsa_msg_priv_key_mismatch`
  ("ecdsa: private key does not match curve"),
  `__go_ecdsa_msg_pub_key_mismatch` ("ecdsa: public key
  does not match curve"),
  `__go_ecdsa_msg_unsupported_generate_key` ("ecdsa:
  curve not supported by GenerateKey" — corpus-only),
  `__go_ecdsa_msg_short_rand` ("ecdsa: insufficient
  random bytes" — corpus-only); curve names
  `__go_ecdsa_msg_p224_name` / `__go_ecdsa_msg_p256_name` /
  `__go_ecdsa_msg_p384_name` / `__go_ecdsa_msg_p521_name`.
  The 20 `__go_ecdsa_err_*` builders return
  `go_errors_new_with_id(msg, id)` (target ids
  900190–900209).
- Key construction: `__go_ecdsa_empty_public_key` /
  `__go_ecdsa_empty_private_key` /
  `__go_ecdsa_empty_ecdh_public_key` /
  `__go_ecdsa_empty_ecdh_private_key` (zero-valued
  placeholders; the ECDH ones carry the ecdh curve id
  0–3 and an empty byte buffer).
- Curve accessors (dispatch on the i64 curve id; curve
  4 = P-224 is handled by the generated P-224 builders
  — the ecdh accessors fall back to P-256 for curve 4
  and must NOT be called with 4):
  `__go_ecdsa_curve_supported`,
  `__go_ecdsa_curve_size` (28 / 32 / 48 / 66),
  `__go_ecdsa_curve_p` / `__go_ecdsa_curve_a` /
  `__go_ecdsa_curve_b` / `__go_ecdsa_curve_gx` /
  `__go_ecdsa_curve_gy` / `__go_ecdsa_curve_n`
  (each delegates to a generated `__go_ecdsa_p224_*`
  builder or to the ecdh `__go_ecdh_p256_*` /
  `__go_ecdh_p384_*` / `__go_ecdh_p521_*` builders),
  `__go_ecdsa_curve_generator` (the `GosEcdhPoint` G).
- Core arithmetic (all through the dsa bignum
  `GosDsaBig` and the ecdh point layer `GosEcdhPoint` /
  `__go_ecdh_point_mul` / `__go_ecdh_point_add` /
  `__go_ecdh_fe_*`): `__go_ecdsa_shift_bytes_right`
  (right-shift a big-endian byte buffer by excess bits —
  the hashToInt truncation), `__go_ecdsa_hash_to_int`
  (digest -> int mod n, Go's `hashToInt` exactly),
  `__go_ecdsa_bits2octets` (RFC 6979 §2.3.2, returns
  the fixed-length octet string), `__go_ecdsa_point_valid`
  (x < p, y < p, on the curve — Go's
  `isPointOnCurve` / `isPointInRange` shape).
- SHA-256 + HMAC + DRBG (in-file, u64, masked —
  verified line-for-line against hashlib in Python
  before writing): `__go_ecdsa_sha_rotr`,
  `__go_ecdsa_sha256` (the full FIPS 180-4
  compression; K/H0 constants verified from first
  principles — cube roots of the first 64 primes /
  square roots of the first 8 primes via Decimal),
  `__go_ecdsa_hmac_sha256` (RFC 2104, incl. the
  >64-byte-key path), `__go_ecdsa_drbg_update_input`
  (HMAC_DRBG_Update with the optional separator and
  the optional entropy/nonce inputs — the fips140
  `hmacdrbg.go` shape), `__go_ecdsa_drbg_new`
  (instantiate: K = 0x00*32, V = 0x01*32, update
  with entropy || nonce || pers),
  `__go_ecdsa_drbg_generate` (generate: update with
  no additional input, then V = HMAC(K, V) per block),
  `__go_ecdsa_sha256_k` (the 64 K constants).
- DER (strict, per the goder-edge probes):
  `__go_ecdsa_der_int_bytes` (minimal two's-complement
  encoding of a non-negative integer — the 0x00 pad
  only when the top bit is set),
  `__go_ecdsa_der_encode` (SEQUENCE { INTEGER r,
  INTEGER s }), `__go_ecdsa_der_int_value` (decode one
  INTEGER with the strict rules: short form only,
  length must fit, minimal encoding, non-negative),
  `__go_ecdsa_der_decode` (decode the SEQUENCE, reject
  trailing bytes).
- Signing core: `__go_ecdsa_rand_field_element`
  (FIPS 186-4 B.5.2: draw ceil((N+64)/8) bytes from the
  caller-supplied buffer, shift right by the excess,
  redraw while the candidate is 0 or >= n — the dsa
  `GenerateKey` redraw shape), `__go_ecdsa_rand_field_element_drbg`
  (the same draw from the HMAC_DRBG),
  `__go_ecdsa_sign_with_k` (FIPS 186-5 §6.4.1
  `signGeneric`: r = (kG).x mod n, s = k^-1 (e + d*r)
  mod n; r == 0 / s == 0 are ERRORS 900201/900202,
  no retry — per Go's `signGeneric`, unlike dsa's
  10-attempt loop), `__go_ecdsa_verify_core` (FIPS
  186-5 §6.4.2: range-check r/s, w = s^-1 mod n,
  u1 = e*w, u2 = r*w, (x, y) = u1*G + u2*Q, accept
  iff x mod n == r), `__go_ecdsa_sign_rand` (randomized
  sign via the caller buffer + B.5.2 draw).
- Demo helpers: `__go_ecdsa_demo_zero_bytes`,
  `__go_ecdsa_demo_one_curve` (keygen + B.5.2 sign +
  RFC 6979 det-sign + verify + tampered-verify per
  curve against the generated expected values),
  `__go_ecdsa_demo_digest64` (the 64-byte demo digest
  0x00..0x3f).
- Generated block (38 fns, `ecdsa_gen.sla`, 482 lines,
  inserted at the `// __GEN_BLOCK__` marker by
  `gen_params_ecdsa.py`; P-224 params verbatim from
  `nist.go`, verified in Python before generating: G
  on curve + n*G == infinity for ALL FOUR curves):
  `__go_ecdsa_p224_p` / `__go_ecdsa_p224_a` /
  `__go_ecdsa_p224_b` / `__go_ecdsa_p224_gx` /
  `__go_ecdsa_p224_gy` / `__go_ecdsa_p224_n`; demo
  expected values `__go_ecdsa_expect_keygen_p224_d` /
  `__go_ecdsa_expect_keygen_p224_qx` /
  `__go_ecdsa_expect_keygen_p224_qy` /
  `__go_ecdsa_expect_sign_p224_k` /
  `__go_ecdsa_expect_sign_p224_r` /
  `__go_ecdsa_expect_sign_p224_s` /
  `__go_ecdsa_expect_det_sign_p224_r` /
  `__go_ecdsa_expect_det_sign_p224_s` (and the same
  eight for p256, p384, p521 — 32 expected-value fns
  total, all from `goecdsa-mimic.out`).

## Structs (15)

- `GosEcdsaPublicKey` (curve, x, y) — Go's `PublicKey`
  (the curve is an i64 id; x/y are `GosDsaBig`).
- `GosEcdsaPrivateKey` (public_key, d) — Go's
  `PrivateKey` (the field is named `public_key`, not
  `pub`: `pub` is a reserved keyword in SLA and cannot
  be a field name; the scalar is kept as `GosDsaBig`).
- `GosEcdsaKeyResult` (key, err) — Go's
  `(PrivateKey, error)` return of `GenerateKey` /
  `ParseRawPrivateKey`.
- `GosEcdsaPubResult` (key, err) — Go's
  `(PublicKey, error)` return of
  `ParseUncompressedPublicKey`.
- `GosEcdsaBytesResult` (bytes, err) — Go's
  `([]byte, error)` return of `PrivateKey.Bytes` /
  `PublicKey.Bytes`.
- `GosEcdsaSignResult` (sig, err) — Go's
  `([]byte, error)` return of `SignASN1` /
  `SignDeterministic`.
- `GosEcdsaPairResult` (r, s, err) — Go's
  `(r, s, error)` return of `Sign`.
- `GosEcdsaEcdhPubResult` (key, err) — Go's
  `(crypto/ecdh.PublicKey, error)` return of
  `PublicKey.ECDH` (the key is the ecdh type
  `GosEcdhPublicKey`).
- `GosEcdsaEcdhPrivResult` (key, err) — Go's
  `(crypto/ecdh.PrivateKey, error)` return of
  `PrivateKey.ECDH` (the key is the ecdh type
  `GosEcdhPrivateKey`).
- `GosEcdsaRandDraw` (k, next, ok) — a B.5.2 draw:
  the drawn scalar, the next buffer offset, ok.
- `GosEcdsaDerResult` (r, s, ok) — a decoded DER
  signature (ok == false on any strictness failure).
- `GosEcdsaBytesOk` (bytes, ok) — a byte slice with an
  ok flag (the dsa `GosDsaTake` shape, without the
  offset).
- `GosEcdsaDrbg` (k, v) — the HMAC_DRBG state
  (K and V, both 32 bytes).
- `GosEcdsaDrbgGen` (bytes, drbg) — a DRBG generate:
  the output bytes plus the updated DRBG state.
- `GosEcdsaDrbgDraw` (k, drbg) — a DRBG k draw: the
  drawn scalar plus the updated DRBG state. (Added
  in fix iteration 1: the return type of
  `__go_ecdsa_rand_field_element_drbg` was declared
  but the struct was missing — see the report.)

## Demos (3, check-verified only)

- `go_crypto_ecdsa_demo_sign_verify() -> bool` — P-256
  full flow against the Go oracle values in
  `goecdsa-mimic.out`: keygen (LCG seed 0x12345678)
  -> the Go-computed d and public point; B.5.2 sign
  (LCG seed 0x87654321, digest 0x00..0x3f) -> the
  Go-computed k, r, s; verify ok; tampered-verify
  (r + 1) fails, raw and ASN.1 both; DER round-trip
  (SignASN1 -> decode -> the same r/s -> VerifyASN1
  ok); deterministic sign -> the Go-computed r/s.
  No error-id assertion in this demo (900196, the
  empty-hash error, is asserted in demo_errors).
- `go_crypto_ecdsa_demo_keys() -> bool` — key
  generation on all four curves
  (`__go_ecdsa_demo_one_curve` per curve): keygen d
  and public point, B.5.2 sign k/r/s, RFC 6979
  deterministic sign r/s, verify ok,
  tampered-verify fails — all asserted against
  `goecdsa-mimic.out`; plus the three error checks
  inside `__go_ecdsa_demo_one_curve`: short raw key
  -> 900203, bad 0x03 prefix -> 900191, ECDH
  conversion on P-224 rejected -> 900190 (public
  and private both).
- `go_crypto_ecdsa_demo_errors() -> bool` — the error
  paths, target ids asserted: 900191 (short public
  key), 900192 (unsupported curve id in
  ParseUncompressedPublicKey), 900194 (unsupported
  curve id in ParseRawPrivateKey), 900196 (empty
  hash), 900199 (deterministic sign on an
  unsupported curve id), 900200 (sign_deterministic
  with hash id != 0), 900203 (scalar length 31),
  900204 (zero scalar, scalar == n, (1, 1) not on
  curve, x == p — four sites), 900205 (scalar ==
  n+1), 900208 (GenerateKey on an unsupported curve
  id — corpus-only), 900209 (sign with a short random
  buffer — corpus-only). NOT asserted by any demo:
  900193 / 900195 (unsupported-curve Bytes calls),
  900197 / 900198 (oversized / zero scalar in
  PrivateKey.Bytes / PrivateKey.ECDH),
  900201 / 900202 (r == 0 / s == 0 in the sign path —
  not reachable through the public API with the
  demo buffers), 900206 (private key does not match
  curve in the sign path), 900207 (defined but with
  no call site in this file — see below). The ids are
  all attached in the implementation; the demos cover
  11 of the 20.

## Constants (0 `const` items)

- No `const` declarations in this file. The four curve
  ids (4 P-224, 0 P-256, 1 P-384, 2 P-521) are returned
  by the `go_crypto_ecdsa_p224/p256/p384/p521()` fns,
  not `const` items — Go has no such constants either
  (its curves are `elliptic.Curve` values). The hash id
  0 = SHA-256 is returned by
  `go_crypto_ecdsa_sha256_hash_id()`.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: none. This package attaches no new panic codes
  (0 `panic(` calls in the file).
- Reserved, not attached: 77548–77551.

## Error target ids (verified free corpus-wide)

- Live: **900190** ("ecdsa: unsupported curve by
  crypto/ecdh"), **900191** ("ecdsa: invalid
  uncompressed public key"), **900192** ("ecdsa: curve
  not supported by ParseUncompressedPublicKey"),
  **900193** ("ecdsa: curve not supported by
  PublicKey.Bytes"), **900194** ("ecdsa: curve not
  supported by ParseRawPrivateKey"), **900195**
  ("ecdsa: curve not supported by PrivateKey.Bytes"),
  **900196** ("ecdsa: hash cannot be empty"),
  **900197** ("ecdsa: private key scalar too large"),
  **900198** ("ecdsa: private key scalar is zero or
  negative"), **900199** ("ecdsa: curve not supported
  by deterministic signatures"), **900200** ("ecdsa:
  requested hash function unavailable" — corpus form;
  Go appends ": <hash name>"), **900201** ("ecdsa:
  internal error: r is zero"), **900202** ("ecdsa:
  internal error: s is zero"), **900203** ("invalid
  scalar length"), **900204** ("ecdsa: invalid public
  key encoding"), **900205** ("input overflows the
  modulus"), **900206** ("ecdsa: private key does not
  match curve"), **900207** ("ecdsa: public key does
  not match curve"), **900208** ("ecdsa: curve not
  supported by GenerateKey" — corpus-only: Go's
  `GenerateKey` takes a curve object and never fails
  this way), **900209** ("ecdsa: insufficient random
  bytes" — corpus-only, same contract as ecdh 900185).
  Disclosure: 900207's message and builder exist
  (`__go_ecdsa_msg_pub_key_mismatch` /
  `__go_ecdsa_err_pub_key_mismatch`) but the builder
  has NO call site in this file — no code path produces
  900207 (the public-key curve check it would guard
  has no second curve to mismatch against in `Verify` /
  `PublicKey.ECDH`, unlike the private-key check in
  the sign path, 900206). The id stays claimed for that
  message; it is simply unproduced. The demos assert
  11 of the 20 live ids (see Demos above).
- Reserved, not attached: 900210–900213.
