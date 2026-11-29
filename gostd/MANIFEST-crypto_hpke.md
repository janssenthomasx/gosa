# MANIFEST — crypto/hpke (task 170, wave 2, splice position 50)

- File: `crypto_hpke.sla` — **5,990 lines, 385,088 B**
- sha256: `9db357a2ee46fdf88b341d44f6cd7d3547d8e137ce7426c2801985f98b70823c`
- Assembly: `crypto_hpke.sla` = `crypto_hpke_body.sla`
  (2,918 lines,
  sha256 `78425cdc7cb50651fa738137f2e2f4295bb55ef038edcc059e40b21a3f99d75b`)
  + `sha384_gen.sla` (246 lines,
  sha256 `44df4a13a728cdf249325542a19f34b8b38725ba4685c762f28c2beeec92050e`)
  + `hpke_vecs.sla` (2,826 lines,
  sha256 `ad705b06635146a040ffdba419d616bb918c6f6d1e444aed243a3a643f1f30c9`),
  concatenated in that order, no other transform.
  The body holds the API + Keccak/SHAKE + ChaCha20/Poly1305
  + KDF/KEM/context + 6 demos; `sha384_gen.sla` holds the
  in-file SHA-384; `hpke_vecs.sla` holds the demo vectors.
- Oracle: Go 1.27.2 `crypto/hpke` — `hpke.go` (262 lines,
  sha256 `48af513f…`), `kem.go` (383 lines,
  sha256 `1f1414cf…`), `kdf.go` (155 lines,
  sha256 `54c5659c…`), `aead.go` (121 lines,
  sha256 `c21e5faf…`), `pq.go` (540 lines,
  sha256 `e19b503a…`), `aead_fips140v1.0.go` (20 lines,
  sha256 `bbc80f70…`), `aead_fips140v1.26.go` (21 lines,
  sha256 `1a3ae9c2…`), `hpke_test.go` (687 lines,
  sha256 `be01a253…`), `testdata/rfc9180.json` (332 lines,
  sha256 `908a0888…`), `testdata/hpke-pq.json` (1,380 lines,
  sha256 `963d5c31…`), mirrored under
  `wave2-oracle/crypto_hpke/` and sha-verified identical
  to the box Go tree (`/usr/local/go/src/crypto/hpke/`,
  box 25027) on 2026-11-29 ~11:3x CST. Only the
  top-level non-test `.go` files were mirrored for
  THIS package (the two FIPS files are build-tag
  variants of the AEAD constructor, noted in the
  report, not separate oracle sources).
  The Go mimic `gohpke-mimic_test.go` (155 lines,
  sha256 `8da0dbe38a92bfaa1b34af77ebf01e02b6ba86125c6b3d696f9029e2c36e8539`)
  runs Go's real `NewSender` / `NewRecipient` /
  `Seal` / `Open` / `Export` / `DeriveKeyPair` /
  `Bytes` over all 24 RFC 9180 vectors (accumulated
  encryptions + exports, enc, derived keys, X25519
  clamped bytes, Export-Only errors) and the
  runnable hpke-pq vectors, plus the hybrid combiner
  oracle (3 labels) and the ChaCha20-Poly1305
  standalone vector (RFC 8439 A.5); its output
  `gohpke-mimic.out` (227 lines,
  sha256 `07e44e9f35e21fea5f5508d7243559b8bffd5aaac07ec218d092b4053eb06d6e`)
  is the oracle record (see WAVE2-CRYPTO-HPKE-170.md).
  The Python model `hpke_model.py` (428 lines,
  sha256 `97d3f2e8e5b443e03f1fd38704da6a6da2a1425f4837480e06a6225b89159e19`)
  re-implements Keccak-f1600 / SHAKE128 / SHAKE256 /
  SHA3-256 / SHA-384 (from first principles) /
  ChaCha20-Poly1305 in pure Python and reproduces
  every Go value: MODEL-ALL-OK (see the report); it
  also generates the demo vectors (`hpke_vecs.sla`,
  34 fns). Two small generators append to the vecs
  file: `gen_clamped_hpke.py` (39 lines,
  sha256 `bce4961310b15f02d102c396783d94a67f02a43ada2632f1486d3772d77ec87f`,
  the X25519 clamped-bytes leaf fn from the mimic
  output) and `gen_chacha_hpke.py` (52 lines,
  sha256 `f01c69fc3de6f6f51c27558f8c4b4456704a12f38341befd7a5ce8b3d7ade233`,
  the ChaCha standalone + combiner oracle leaf fns).
  `gen_sha384.py` (68 lines,
  sha256 `afa111f130d2d2070ae89e201aef21f95b455a9e4b60092081e88ebf21727ccd`)
  derives `__go_hpke_sha384` from the landed
  `__go_ed25519_sha512`. `verify_hpke_bytes.py`
  (83 lines,
  sha256 `0cd3d300b6b510f79db7460975597fa607d105ed018bf49f1ce1b994e45acf98`)
  decodes every pushed message/label byte in the
  body and checks it against the claimed string.
- Splice: `splice50_hpke.sla` — **68,366 lines**,
  sha256 `601e63c2446818a44c38769ff03b035d9dd0e1b803822f4edb85171aed1a6ce3`
  (base `splice49_hmac.sla` 62,376 lines,
  sha256 `b63f3bb42e171a75f94f5848a8813794bd0bc0e39d845e1c5bfe5dfd57953fb1`;
  builder `build50_hpke.py` (73 lines)
  sha256 `1f2e52a41d1c5b47d13cd75b1218e71d8509766165e3fab2d8710d177465c09a`;
  transforms: 0 `@import` dropped, 0 `@extern` dropped,
  15 word-boundary `ptr` rewritten (8 `err: ptr` fields
  + 7 `-> ptr` returns); the `ptr` -> `*GosError`
  rewrite is the ①-fix aftermath (errors.sla now uses
  `*GosError` throughout; see WAVE2-CRYPTO-HPKE-170.md);
  manifest `splice50_hpke.json`
  sha256 `bef79a3f8eebd99eb3ee0778480f2a6adfdf9b57999c33e7f944453577074a29`).
- Status: 50-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), after **3 fix iterations**
  (see WAVE2-CRYPTO-HPKE-170.md).
  Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin; log sha
  `46bfe001…` — byte-identical to the dsa/ecdh/ecdsa/ed25519/
  elliptic/hkdf/hmac batches' installed controls). Single-file check stops at
  `crypto_hpke.sla:1650` — a `GosEcdhKeyResult` struct
  literal (sibling-defined type, R1 seam class; the
  type is defined in crypto_ecdh.sla at splice
  line 51383, not in this file; reconciled in three
  steps in the report) — a single-file-only artefact,
  not a defect. The splice is the acceptance check
  and it passes.

## Public API (35 API + 6 demos)

Ciphersuite ids are plain i64 (KEM 16/17/18/32, KDF
1/2/3/16/17, AEAD 1/2/3/65535). Returns are result
structs with an `err: ptr` field (local spelling;
the splice builder rewrites it to `*GosError`),
nil = `go_errors_nil()` — the io.sla / aes.sla /
dsa.sla / ecdh.sla / ecdsa.sla / ed25519.sla /
elliptic.sla / hkdf.sla / hmac.sla discipline:

| fn | Go source |
|---|---|
| `go_crypto_hpke_kem_p256() -> i64` | `DHKEM(P-256).ID()` = 0x0010 |
| `go_crypto_hpke_kem_p384() -> i64` | `DHKEM(P-384).ID()` = 0x0011 |
| `go_crypto_hpke_kem_p521() -> i64` | `DHKEM(P-521).ID()` = 0x0012 |
| `go_crypto_hpke_kem_x25519() -> i64` | `DHKEM(X25519).ID()` = 0x0020 |
| `go_crypto_hpke_kem_supported(kem_id: i64) -> bool` | `NewKEM` membership |
| `go_crypto_hpke_kem_enc_size(kem_id: i64) -> i64` | `KEM.encSize()` |
| `go_crypto_hpke_kem_generate_key(kem_id: i64, rand_bytes: &Vec<u8>) -> GosEcdhKeyResult` | `KEM.GenerateKey` (rand_bytes explicit) |
| `go_crypto_hpke_kem_new_public_key(kem_id: i64, data: &Vec<u8>) -> GosEcdhPubResult` | `KEM.NewPublicKey` |
| `go_crypto_hpke_kem_new_private_key(kem_id: i64, data: &Vec<u8>) -> GosEcdhKeyResult` | `KEM.NewPrivateKey` |
| `go_crypto_hpke_kem_derive_key_pair(kem_id: i64, ikm: &Vec<u8>) -> GosEcdhKeyResult` | `KEM.DeriveKeyPair` |
| `go_crypto_hpke_kem_private_key_bytes(kem_id: i64, priv: &GosEcdhPrivateKey) -> Vec<u8>` | `PrivateKey.Bytes` (X25519 clamped) |
| `go_crypto_hpke_kem_public_key_bytes(pubkey: &GosEcdhPublicKey) -> Vec<u8>` | `PublicKey.Bytes` |
| `go_crypto_hpke_kdf_hkdf_sha256() -> i64` | `HKDFSHA256().ID()` = 0x0001 |
| `go_crypto_hpke_kdf_hkdf_sha384() -> i64` | `HKDFSHA384().ID()` = 0x0002 |
| `go_crypto_hpke_kdf_hkdf_sha512() -> i64` | `HKDFSHA512().ID()` = 0x0003 |
| `go_crypto_hpke_kdf_shake128() -> i64` | `SHAKE128().ID()` = 0x0010 |
| `go_crypto_hpke_kdf_shake256() -> i64` | `SHAKE256().ID()` = 0x0011 |
| `go_crypto_hpke_kdf_supported(kdf_id: i64) -> bool` | `NewKDF` membership |
| `go_crypto_hpke_kdf_size(kdf_id: i64) -> i64` | `KDF.size()` (Nh) |
| `go_crypto_hpke_kdf_one_stage(kdf_id: i64) -> bool` | `KDF.oneStage()` |
| `go_crypto_hpke_aead_aes128gcm() -> i64` | `AES128GCM().ID()` = 0x0001 |
| `go_crypto_hpke_aead_aes256gcm() -> i64` | `AES256GCM().ID()` = 0x0002 |
| `go_crypto_hpke_aead_chacha20poly1305() -> i64` | `ChaCha20Poly1305().ID()` = 0x0003 |
| `go_crypto_hpke_aead_export_only() -> i64` | `ExportOnly().ID()` = 0xffff |
| `go_crypto_hpke_aead_supported(aead_id: i64) -> bool` | `NewAEAD` membership |
| `go_crypto_hpke_aead_key_size(aead_id: i64) -> i64` | `AEAD.keySize()` |
| `go_crypto_hpke_aead_nonce_size(aead_id: i64) -> i64` | `AEAD.nonceSize()` |
| `go_crypto_hpke_new_sender(kem_id: i64, kdf_id: i64, aead_id: i64, pub_bytes: &Vec<u8>, eph_priv_bytes: &Vec<u8>, info: &Vec<u8>) -> GosHpkeSenderResult` | `NewSender` (eph key explicit) |
| `go_crypto_hpke_new_recipient(kem_id: i64, kdf_id: i64, aead_id: i64, priv_bytes: &Vec<u8>, enc: &Vec<u8>, info: &Vec<u8>) -> GosHpkeRecipientResult` | `NewRecipient` |
| `go_crypto_hpke_sender_seal(sender: &GosHpkeSender, aad: &Vec<u8>, plaintext: &Vec<u8>) -> GosHpkeBytesResult` | `Sender.Seal` |
| `go_crypto_hpke_recipient_open(recipient: &GosHpkeRecipient, aad: &Vec<u8>, ciphertext: &Vec<u8>) -> GosHpkeBytesResult` | `Recipient.Open` |
| `go_crypto_hpke_sender_export(sender: &GosHpkeSender, exporter_context: &Vec<u8>, length: i64) -> GosHpkeBytesResult` | `Sender.Export` |
| `go_crypto_hpke_recipient_export(recipient: &GosHpkeRecipient, exporter_context: &Vec<u8>, length: i64) -> GosHpkeBytesResult` | `Recipient.Export` |
| `go_crypto_hpke_seal(kem_id: i64, kdf_id: i64, aead_id: i64, pub_bytes: &Vec<u8>, eph_priv_bytes: &Vec<u8>, info: &Vec<u8>, plaintext: &Vec<u8>) -> GosHpkeBytesResult` | one-shot `Seal` (enc \|\| ct) |
| `go_crypto_hpke_open(kem_id: i64, kdf_id: i64, aead_id: i64, priv_bytes: &Vec<u8>, info: &Vec<u8>, ciphertext: &Vec<u8>) -> GosHpkeBytesResult` | one-shot `Open` |
| `go_crypto_hpke_demo_registry() -> bool` | demo: registries + hybrid labels |
| `go_crypto_hpke_demo_rfc9180() -> bool` | demo: all 24 RFC 9180 vectors, accumulated loops |
| `go_crypto_hpke_demo_pq_shake() -> bool` | demo: hpke-pq vectors 6, 7 (per-item) |
| `go_crypto_hpke_demo_hybrid_combiner() -> bool` | demo: combiner (3 labels) + ChaCha standalone |
| `go_crypto_hpke_demo_errors() -> bool` | demo: error paths by target id |
| `go_crypto_hpke_demo_one_shot() -> bool` | demo: one-shot Seal/Open round-trip |

## Helpers (139, all `__go_hpke_*`)

- Error messages (byte-built, 10 message fns +
  10 err fns, inline in this file): see Codes
  below. Every message's bytes were verified by
  decoding the pushed bytes (`verify_hpke_bytes.py`,
  ALL OK) before the build.
- Small helpers: `__go_hpke_be16` / `__go_hpke_be64`
  / `__go_hpke_be64_le` / `__go_hpke_le32` /
  `__go_hpke_le64` (endian encoders),
  `__go_hpke_equal` (constant-time compare),
  `__go_hpke_clone_u64` / `__go_hpke_clone_u8`
  (via `__go_dsa_clone_u8`), `__go_hpke_hex_digit`
  / `__go_hpke_hex4` (Go `%04x`), the 15 label
  literals (`HPKE-v1`, `HPKE`, `KEM`, `secret`,
  `key`, `base_nonce`, `exp`, `sec`, `psk_id_hash`,
  `info_hash`, `eae_prk`, `shared_secret`, `dkp_prk`,
  `sk`, `candidate`).
- Hash / HMAC / HKDF wrappers: `__go_hpke_hash_size`
  / `__go_hpke_block_size` / `__go_hpke_hash`
  (SHA-1/SHA-256/SHA-384/SHA-512 dispatch),
  `__go_hpke_hmac`, `__go_hpke_hkdf_extract`,
  `__go_hpke_hkdf_expand` (over the landed hkdf
  raw fns; SHA-384 via the in-file `__go_hpke_sha384`).
- Keccak-f1600 + SHAKE: `__go_hpke_keccak_f1600`
  (Theta/Rho+Pi/Chi/Iota, 24 rounds, RC + rotation
  tables), `__go_hpke_shake_new` / `_write` / `_read`
  / `_finalize` (streaming `GosHpkeShake`),
  `__go_hpke_shake128` / `__go_hpke_shake256` /
  `__go_hpke_sha3_256` (one-shot).
- ChaCha20 / Poly1305: `__go_hpke_rotl32`,
  `__go_hpke_chacha_qr_table` / `_qr` / `_block` /
  `_xor`, `__go_hpke_big_to_le_bytes`,
  `__go_hpke_poly1305_mac` (over the landed
  GosDsaBig bignum), `__go_hpke_chacha20poly1305_seal`
  / `_open`.
- KDF / AEAD / KEM registries + labeled fns:
  `__go_hpke_kdf_hash`, `__go_hpke_kem_nsecret` /
  `_nsk` / `_curve` / `_kdf` / `_suite_id`,
  `__go_hpke_suite_id`, `__go_hpke_labeled_extract`
  / `_expand` / `_derive`.
- DHKEM: `__go_hpke_dhkem_extract_expand` /
  `_encap` / `_decap`.
- Hybrid combiner: `__go_hpke_hybrid_label_xwing` /
  `_mlkem768p256` / `_mlkem1024p384`,
  `__go_hpke_hybrid_shared_secret` (SHA3-256).
- Context: `__go_hpke_empty_context`,
  `__go_hpke_new_context` (the key schedule),
  `__go_hpke_next_nonce`, `__go_hpke_aead_seal` /
  `_open` (AEAD dispatch), `__go_hpke_export`.
- Demo helper: `__go_hpke_demo_draw` (the
  drawRandomInput shape over a SHAKE128 source).
- Demo vectors (42 leaf fns, `hpke_vecs.sla`,
  2,826 lines, sha256 `ad705b06…`): 24 RFC 9180
  leaf fns + dispatcher `__go_hpke_vec_rfc9180(i)`,
  2 PQ leaf fns (`__go_hpke_vec_pq_shake_6/7`),
  6 parameterized per-item fns
  (`__go_hpke_pq_enc_aad/ct/nonce/pt`,
  `__go_hpke_pq_exp_ctx/value`, plus
  `__go_hpke_pq_exp_len`), 1 X25519 clamped-bytes
  fn (`__go_hpke_vec_x25519_clamped(i)`), 7
  ChaCha/combiner oracle leaf fns
  (`__go_hpke_vec_chacha_pt/seal/aad/nonce`,
  `__go_hpke_vec_combiner_xwing/mlkem768p256/
  mlkem1024p384`).
- Reused from the splice (not re-implemented):
  `go_errors_nil` / `go_errors_new_with_id` /
  `go_errors_target_id` (errors.sla);
  `__go_dsa_clone_u8` / `__go_dsa_big_zero/clone/
  cmp/from_bytes/to_bytes/add/sub/mul/divmod/mod/
  exp/pow2/from_u64` (crypto_dsa.sla);
  `__go_ecdh_big_from_le_bytes` /
  `__go_ecdh_slice_u8` /
  `__go_ecdh_empty_private_key` /
  `__go_ecdh_empty_public_key` /
  `go_crypto_ecdh_generate_key/new_private_key/
  new_public_key/ecdh/private_key_bytes/
  public_key_bytes/private_key_public` /
  `go_crypto_ecdh_p256/p384/p521/x25519`
  (crypto_ecdh.sla); `__go_hkdf_sha1` /
  `__go_hkdf_hash_size` / `__go_hkdf_block_size` /
  `__go_hkdf_hmac` / `__go_hkdf_extract_raw` /
  `__go_hkdf_expand_raw` (crypto_hkdf.sla);
  `__go_ecdsa_sha256` (crypto_ecdsa.sla);
  `__go_ed25519_sha512` /
  `__go_ed25519_sha512_k` /
  `__go_ed25519_w64_rotr/shr/xor/add/ch/maj`
  (crypto_ed25519.sla); `go_aes_new_cipher` /
  `go_cipher_block_from_aes` /
  `go_cipher_new_gcm` / `go_cipher_gcm_seal` /
  `go_cipher_gcm_open` (crypto_cipher.sla +
  crypto_aes.sla); `GO_CRYPTO_SHA1` = 3,
  `GO_CRYPTO_SHA256` = 5, `GO_CRYPTO_SHA384` = 6,
  `GO_CRYPTO_SHA512` = 7 (crypto.sla).

## Codes claimed

- Panics LIVE: 77568 (DeriveKeyPair 4-rejection,
  Go panics at the same site). Reserved: 77569–77571.
- Error target ids LIVE: 900256 unsupported KEM,
  900257 unsupported KDF, 900258 unsupported AEAD,
  900259 export-only, 900260 invalid length,
  900261 ciphertext too short, 900262 decryption
  failed, 900263 internal KDF misuse (3 messages,
  1 id). Reserved: 900264–900267.
- KEM key errors propagate from ecdh (900180–900185);
  the GCM open error 900155 is mapped to 900262
  inside `__go_hpke_aead_open`.
- Collision check: grepped the staging dir + wave2
  for 77568–77571 and 900256–900267 — no other
  package claims them (the only hits are this file,
  its manifest, and splice50, which contains this
  file). (Beware the false positive in the i64-max
  literal 9223372036854775807, whose digit runs
  include 77580/77572 — neither is a claimed code.)

## Counts

- 180 fns total: 41 `go_crypto_hpke_*` (35 public API +
  6 demos), 139 `__go_hpke_*` (96 in the body + 1
  SHA-384 + 42 generated vector leaf fns).
- 11 structs: `GosHpkeContext`,
  `GosHpkeContextResult`, `GosHpkeSender`,
  `GosHpkeRecipient`, `GosHpkeSenderResult`,
  `GosHpkeRecipientResult`, `GosHpkeBytesResult`,
  `GosHpkeEncapResult`, `GosHpkeShake`,
  `GosHpkeRfcVector`, `GosHpkePqVector`.
- 8 consts: the error target ids 900256–900263.
- 1 panic live (77568); 0 test doubles in the
  HPKE/DHKEM/AEAD path (the ML-KEM/hybrid KEMs are
  recognized-but-unsupported, error 900256, not
  stubbed).

## Design points

- Base mode (mode 0) only, per the Go API: there is
  no PSK mode in Go's `crypto/hpke` (NewSender /
  NewRecipient take no psk), so the key schedule
  always runs with an empty psk.
- No crypto/rand: randomness is an explicit
  parameter (the ecdh convention). GenerateKey takes
  `rand_bytes`; NewSender takes the ephemeral
  private-key bytes explicitly (derive it with
  DeriveKeyPair, as Go's test does with ikmE).
- One-stage (SHAKE) newContext does ONE labeledDerive
  of keySize+nonceSize+Nh bytes and splits it into
  key || baseNonce || expSecret (hpke.go newContext,
  verified first-hand against the oracle — the
  three-separate-derives shape would be wrong).
  Two-stage (HKDF) runs pskIDHash / infoHash /
  secret via labeledExtract (the secret's SALT is
  the shared secret, inputKey nil) and key /
  baseNonce / expSecret via labeledExpand over the
  ksContext [0] || pskIDHash || infoHash.
- Export is a named fn on the context struct, not
  a closure (closures cannot be passed as fn
  arguments in SLA); the two-stage path is
  labeledExpand(expSecret, "sec", context, length),
  the one-stage path labeledDerive(expSecret, "sec",
  context, length).
- The AEAD object is not stored in the context:
  Seal/Open build it from (aead_id, key) on each
  call. GCM goes to the landed cipher (via the
  landed aes block); ChaCha20-Poly1305 is in-file.
- Poly1305 runs over the landed GosDsaBig bignum
  (no new limb code): r is the clamped LE key[0:16],
  s is LE key[16:32]; acc = (acc + n) * r mod
  (2^130 - 5) per 16-byte block with the 0x01 byte
  appended; the tag is (acc + s) mod 2^128, LE.
  The ChaCha20 quarter-rounds are table-driven
  (8 qr tuples x 10 rounds).
- SHAKE is a streaming struct (needed for the demo
  DRBG: a fresh empty-input SHAKE128 source plus an
  absorbing sink, mirroring Go's test). SHA-384 is
  the landed SHA-512 compression with the SHA-384
  IVs (derived from first principles) and a 48-byte
  output truncation.
- X25519 private-key Bytes() clamps per RFC 9180
  section 7.1.2 (b[0] &= 248, b[31] &= 127,
  b[31] |= 64); the landed ecdh Bytes() returns the
  unclamped input, so the clamp lives here.
- DeriveKeyPair's 4-rejection path is a live panic
  77568 (Go panics at the same site); the NIST
  candidate path masks P-521 s[0] &= 0x01 and tries
  up to 4 candidates.
- ML-KEM / hybrid KEMs (0x0040/0x0041/0x0042/0x647a/
  0x0050/0x0051) and DHKEM(X448) 0x0021 return error
  900256 (recognized but unsupported until
  crypto/mlkem lands); the hybrid combiner itself
  (SHA3-256 over ssPQ || ssT || ctT || ekT ||
  label) is implemented and asserted for all three
  labels. TurboSHAKE 0x0012/0x0013 return error
  900257. FIPS-only-mode gates are not ported.
- AEAD open failures are normalized to hpke error
  900262 for both GCM and ChaCha20-Poly1305 (Go
  returns the AEAD's own error; the corpus returns
  one hpke error id). The GCM open error 900155 is
  mapped inside `__go_hpke_aead_open`.
- Demos assert all 8 live error ids (registry
  errors via NewSender/DeriveKeyPair, export-only
  via Seal/Open, invalid length via Export,
  ciphertext-too-short via one-shot Open, decryption
  failure via tampered GCM + tampered ChaCha) and
  all 24 RFC 9180 vectors end to end (enc, derived
  keys incl. X25519 clamped bytes, 1000-round
  accumulated encryptions + exports) plus the 2
  SHAKE-KDF hpke-pq vectors per-item.
