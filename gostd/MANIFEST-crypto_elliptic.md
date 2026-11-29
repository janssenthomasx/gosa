# MANIFEST — crypto/elliptic (task 170, wave 2, splice position 47)

- File: `crypto_elliptic.sla` — **2,340 lines, 113,263 B**
- sha256: `4e0039de2d56201f8872521346ddefa07f47685f732fa4be4ce1f6eab52db6ed`
- Oracle: Go 1.27.2 `crypto/elliptic` — `elliptic.go` (280 lines,
  sha256 `5c265d23fd60baa8ea851a9463e981f9e34978696af0d8c60578b1fecd6762de`),
  `nistec.go` (270 lines,
  sha256 `19452fe2c70d7b0136868829fc6466fe6ee8394c996d78bc1e7a4d27964a594b`),
  `params.go` (334 lines,
  sha256 `73064e7cf9ea3a268bc601f77f5bb8fb5550dfbe06eebf52f8ed8643c44d91e4`),
  mirrored under `wave2-oracle/crypto_elliptic/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/crypto/elliptic/`,
  box 25027) on 2026-11-29 ~09:3x CST. Only the top-level
  non-test `.go` files were mirrored for THIS package
  (3 files, 884 lines; test files were not mirrored as
  oracle sources). The Go mimic program
  `goelliptic-mimic.go` (187 lines,
  sha256 `90aad6e9759b6dbd6f264d5ddcd448d11f629c8afa05f7dbd042b88fb8f07615`)
  implements the corpus's exact LCG + byte-consumption
  scheme and Go's real `crypto/elliptic` params,
  marshal/unmarshal, add/double, scalar mult/base mult
  and key generation; its output `goelliptic-mimic.out`
  (157 lines,
  sha256 `d917541034fc7dc276ee9f57f1f56888c32b0a2c44eb5d5ae4028c7a78af6954`)
  is the oracle record (see WAVE2-CRYPTO-ELLIPTIC-170.md).
  The Python model `elliptic_model.py` (207 lines,
  sha256 `ebd23f817e214f0f8e2fdca7f0d17b351dfdf1919a746fbd366db337856e90f9`)
  mirrors this file's math fn-by-fn (same a = -3
  formulas, same Tonelli-Shanks, same GenerateKey
  masking) and reproduces every Go vector: MODEL-ALL-OK
  (88 checks, 0 failures).
- Splice: `splice47_elliptic.sla` — **60,420 lines**,
  sha256 `8af76ee0f6dfc520ae79831710b26579e3c45708bc0137ee71aea5ad75268379`
  (base `splice46_ed25519.sla` 58,080 lines,
  sha256 `801ef53239331c66f44059046af85438974ec4531813463d99d440d5981d5d16`;
  builder `build47_elliptic.py` (71 lines)
  sha256 `8aaaacd699ac73d57a52fccd83aca1c134996a3034436acde9a88830119c9ea2`;
  transforms: 0 `@import` dropped, 0 `@extern` dropped,
  10 word-boundary `ptr` rewritten (2 `err: ptr` fields
  + 6 `-> ptr` returns + 2 `err: ptr` params);
  manifest `splice47_elliptic.json`
  sha256 `6a524fd72d2c13e4ebe1cd9e05368333ad82c915336c1fed706cdbcf95a7aaee`).
- Status: 47-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), after **2 fix iterations**
  (see WAVE2-CRYPTO-ELLIPTIC-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin; log sha
  `46bfe001…` — byte-identical to the dsa/ecdh/ecdsa/ed25519
  batches' installed controls). Single-file check stops at `:372`
  with a parse error on the first struct literal of a
  sibling-defined type (`GosEcdhPoint`, defined in
  crypto_ecdh.sla, not in this file) — the same R1 seam class as
  ed25519's `:345` / ecdsa's `:548` / ecdh's `:516` /
  dsa's / aes's / crypto's single-file stops; a
  single-file-only artefact, not a defect. The splice is
  the acceptance check and it passes.

## Public API (23: 18 API + 5 demos)

Curve ids follow the corpus convention already used by
crypto/ecdh.sla and crypto/ecdsa.sla: 0 = P-256,
1 = P-384, 2 = P-521, 4 = P-224 (3 is X25519, which is
not an elliptic-curve id and is rejected here). Points
are `GosEcdhPoint` (from crypto_ecdh.sla); the
`(value, error)` returns are result structs with an
`err: ptr` field, since SLA has no multiple return
values — the io.sla / aes.sla / dsa.sla / ecdh.sla /
ecdsa.sla / ed25519.sla discipline:

| fn | Go source |
|---|---|
| `go_crypto_elliptic_p224() -> i64` | `P224` (curve id 4) |
| `go_crypto_elliptic_p256() -> i64` | `P256` (curve id 0) |
| `go_crypto_elliptic_p384() -> i64` | `P384` (curve id 1) |
| `go_crypto_elliptic_p521() -> i64` | `P521` (curve id 2) |
| `go_crypto_elliptic_params(curve: i64) -> GosEllipticParams` | `Curve.Params` |
| `go_crypto_elliptic_curve_name(curve: i64) -> Vec<u8>` | `CurveParams.Name` |
| `go_crypto_elliptic_curve_bitsize(curve: i64) -> i64` | `CurveParams.BitSize` |
| `go_crypto_elliptic_curve_byte_len(curve: i64) -> i64` | `(BitSize + 7) / 8` |
| `go_crypto_elliptic_is_on_curve(curve: i64, x: &GosDsaBig, y: &GosDsaBig) -> bool` | `Curve.IsOnCurve` |
| `go_crypto_elliptic_add(curve: i64, x1: &GosDsaBig, y1: &GosDsaBig, x2: &GosDsaBig, y2: &GosDsaBig) -> GosEcdhPoint` | `Curve.Add` |
| `go_crypto_elliptic_double(curve: i64, x: &GosDsaBig, y: &GosDsaBig) -> GosEcdhPoint` | `Curve.Double` |
| `go_crypto_elliptic_scalar_mult(curve: i64, x: &GosDsaBig, y: &GosDsaBig, scalar: &Vec<u8>) -> GosEcdhPoint` | `Curve.ScalarMult` |
| `go_crypto_elliptic_scalar_base_mult(curve: i64, scalar: &Vec<u8>) -> GosEcdhPoint` | `Curve.ScalarBaseMult` |
| `go_crypto_elliptic_generate_key(curve: i64, rand_bytes: &Vec<u8>) -> GosEllipticKeyResult` | `GenerateKey` |
| `go_crypto_elliptic_marshal(curve: i64, x: &GosDsaBig, y: &GosDsaBig) -> Vec<u8>` | `Marshal` |
| `go_crypto_elliptic_marshal_compressed(curve: i64, x: &GosDsaBig, y: &GosDsaBig) -> Vec<u8>` | `MarshalCompressed` |
| `go_crypto_elliptic_unmarshal(curve: i64, data: &Vec<u8>) -> GosEllipticPointResult` | `Unmarshal` |
| `go_crypto_elliptic_unmarshal_compressed(curve: i64, data: &Vec<u8>) -> GosEllipticPointResult` | `UnmarshalCompressed` |
| `go_crypto_elliptic_demo_params() -> bool` | demo: params vs Go vectors, all 4 curves |
| `go_crypto_elliptic_demo_arithmetic() -> bool` | demo: Add/Double/ScalarMult identities, Go vectors |
| `go_crypto_elliptic_demo_keys() -> bool` | demo: GenerateKey vs Go, short/zero rand errors |
| `go_crypto_elliptic_demo_marshal() -> bool` | demo: Marshal round trips + every rejection |
| `go_crypto_elliptic_demo_errors() -> bool` | demo: IsOnCurve probes + unsupported-curve errors |

## Helpers (122, all `__go_elliptic_*` except the reused splice helpers)

- Error messages (byte-built, 6 messages + 6 err fns,
  inline in this file): `__go_elliptic_msg_invalid_point`
  ("invalid point"), `__go_elliptic_msg_invalid_length`
  ("invalid length"), `__go_elliptic_msg_invalid_prefix`
  ("invalid prefix"), `__go_elliptic_msg_no_sqrt`
  ("no square root"), `__go_elliptic_msg_short_rand`
  ("short random"), `__go_elliptic_msg_invalid_curve`
  ("invalid curve"). The 6 `go_crypto_elliptic_err_*`
  builders return `go_errors_new_with_id(msg, id)`
  (target ids 900234–900239). Go's Unmarshal returns
  (nil, nil) with no message, so these texts are
  corpus-chosen, short and exact; their byte counts
  were verified by decoding the pushed bytes.
- Curve table: `__go_elliptic_curve_supported`
  (0/1/2/4), `__go_elliptic_bitsize` (224/256/384/521),
  `__go_elliptic_byte_len` (28/32/48/66). The
  fallbacks are unreachable (public fns validate the
  curve first) and return the P-256 values, as the
  ecdsa/ecdh accessors do.
- Small helpers: `__go_elliptic_take` (byte-vector
  slice copy), `__go_elliptic_top_mask` (GenerateKey
  top-byte mask from the bit excess), `__go_elliptic_point_from_xy`
  (clones coordinates into a `GosEcdhPoint`; (0, 0)
  builds inf: true, matching Go's pointFromAffine),
  `__go_elliptic_empty_key_result` /
  `__go_elliptic_zero_point_result` (error-carrying
  empty results), `__go_elliptic_normalize_scalar`
  (Go's normalizeScalar: len > byteLen reduces mod n).
- Square root: `__go_elliptic_sqrt_mod`
  (Tonelli-Shanks: Legendre check, the p % 4 == 3
  fast path for P-224/P-384/P-521, the general loop
  for P-256; the q * 2^s factorisation, the
  non-residue search, and the inner
  least-i-with-t^(2^i) == 1 search all use flag
  variables, no `break`).
- Demo helpers: `__go_elliptic_expect_bytes` /
  `__go_elliptic_expect_big` / `__go_elliptic_expect_point`
  / `__go_elliptic_is_inf` (assertions),
  `__go_elliptic_concat` / `__go_elliptic_one_byte` /
  `__go_elliptic_fixed_u64` (encoding builders for the
  error probes), the five `__go_elliptic_demo_*_curve`
  per-curve demos, and the 18 `__go_elliptic_vec_*`
  dispatch fns (one per vector family, selecting the
  per-curve leaf by curve id).
- Demo vectors (72 leaf fns, `elliptic_vecs.sla`,
  832 lines, sha256 `a34d09de…`, generated by
  `gen_elliptic.py` from `goelliptic-mimic.out`):
  per curve, `p` / `n` / `b` / `gx` / `gy`
  (fixed byteLen big-endian), `k` (the LCG scalar
  bytes), `kz` (0x00 || k), `scalar_x` /
  `scalar_y` (k*G), `add_x` / `add_y` (2G),
  `genkey_priv` / `genkey_x` / `genkey_y`,
  `marshal_g`, `marshal_compressed_g`,
  `marshal_00` (0x04 || zeros), `nonresidue_x`
  (first x in [0, 1000) whose y^2 is a non-residue:
  0 for P-224, 1 for P-256/P-384, 3 for P-521,
  fixed byteLen encoding).
- Reused from the splice (not re-implemented):
  `__go_ecdsa_curve_p/a/b/gx/gy/n` and
  `__go_ecdsa_curve_generator` (curve parameters),
  `__go_ecdh_point_add/double/mul/on_curve/encode`
  and `__go_ecdh_fe_*` (point and field arithmetic),
  `__go_dsa_big_*` (bignum), `__go_dsa_clone_u8`,
  `go_bytes_equal`, `go_errors_nil` /
  `go_errors_new_with_id` / `go_errors_target_id`.

## Codes claimed

- Panics LIVE: 77556 (Marshal/MarshalCompressed on a
  point that is not on the curve — Go's
  panicIfNotOnCurve), 77557 (operation called with an
  unsupported curve id). Reserved: 77558–77559.
- Error target ids LIVE: 900234 invalid point,
  900235 invalid length, 900236 invalid prefix,
  900237 no square root, 900238 short random / no
  usable key material, 900239 invalid curve id.
  Reserved: 900240–900243.
- Collision check: grepped the staging dir + wave2
  for 77556–77559 and 900234–900243 — no other package
  claims them (the only hits are this file, its
  manifest, and splice47, which contains this file).

## Counts

- 151 fns total: 29 `go_crypto_elliptic_*` (23 public
  API + demos, 6 error constructors), 122 `__go_elliptic_*`
  (including the 72 generated vector leaf fns and the
  18 dispatch fns).
- 4 structs: `GosEllipticParams`, `GosEllipticKeyResult`,
  `GosEllipticPointResult`, `GosEllipticSqrtResult`.
- 12 consts: 4 curve ids, 2 panic codes, 6 error
  target ids.
- 0 panics live beyond the two claimed; 0 test doubles
  in the elliptic path.

## Design points

- No new point type: the public API returns
  `GosEcdhPoint` from crypto_ecdh.sla, and all point
  arithmetic is the already-landed ecdh layer. The
  only new math in this file is the Tonelli-Shanks
  square root and the Go-faithful wrappers
  (normalizeScalar, IsOnCurve's BitLen gate,
  GenerateKey's mask + xor redraw, Marshal's panic
  rule, the compressed-parity rule).
- (0, 0) is the point at infinity everywhere: the
  point builder maps it to inf: true, so Add(G, inf)
  == G and Double(inf) == inf fall out of the ecdh
  layer, exactly as Go's pointFromAffine does.
- Marshal panics (Go panics); Unmarshal returns a
  result struct with ok = false + a target-id error
  (Go returns nil, nil). The panic is NOT demoed —
  a demo cannot trigger it without failing the check;
  the report states this plainly.
- GenerateKey redraws over byteLen-sized candidates
  from the front of rand_bytes, as Go redraws on an
  invalid scalar; it fails with 900238 only when the
  material runs out.
- Unsupported curve ids: the result-returning fns
  (GenerateKey, Unmarshal, UnmarshalCompressed)
  return 900239; the direct-return fns panic 77557.
  `curve_name` returns the empty vector for unknown
  ids, as ecdsa's curve_name does.
