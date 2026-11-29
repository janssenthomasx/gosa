# MANIFEST — crypto/sha3 (wave-2, splice 59)

Package: crypto/sha3 (CENSUS-170.md line 284, type 纯摘要， prefix go_crypto_sha3_*).
Base: splice58_sha256.sla (95,528 lines, sha256 a3b71a3ccbc12b44f097b7723fb1464fbcecdbdff5bc7c4e9b9d317c67dff992).
Splice: splice59_sha3.sla, 103,842 lines, sha256 a1e3fbaca94d9f397e6f3c56a123461c6aa40c9ed8f7e903052a00f5fd006b22.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice59_sha3.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call __go_dsa_clone_u8 (R1 seam — helper lives in landed crypto/dsa).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/crypto_sha3.sla | 8314 | 0200d9222fa7d6e3feaed788e20b694052547f8bbb4f18f6a06c295fbebbd247 |
| wave2/crypto_sha3_body.sla | 1637 | 8702d0c7f34db77d54dfec9ae60f66cc74494254bbf6aac30e9f64d5b15ac333 |
| wave2-oracle/crypto_sha3/sha3_errs.sla | 155 | 593e9b3ab5e64caa51b4bff37e3a20ed377952d6e0a068cb71dd8201fcdb9e29 |
| wave2-oracle/crypto_sha3/sha3_vecs.sla | 6522 | 102ca0742571a7d2fad3985e8ea0058d89c26c567a2ef41f71d1bb6eeff8085a |
| wave2/build59_sha3.py | 79 | ecdcaf14f25a625b0627a68042263ca2d7843b26539c97494b546d32f2852c24 |
| wave2/run59_sha3.sh | 32 | 5e32587c87fb0d6ae75efc049b89196028b88392b08fa055cbeb6dad5e933588 |
| wave2/splice59_sha3.json | 21 | 1b70619e8b741be3551085ab9b8819a61c62bb0d1b802f542576741f6d43a4ce |
| wave2/check59_fresh.log | 1 | db9ea436a4f3043be8201298c5292ce00a0190058060dc438ed0de440d492eb0 |
| wave2/check59_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check59_single.log | 1 | 562e481d54bc8aaaf2fe7f70d3bee3700b6a10d20c9e551b99dd4b57b80acaa4 |
| wave2/build59_sha3.log | 6 | 7d1e373b16eb9782317813edf2cb9a3d8ad04f9949e5e97d809056a6370151b5 |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove). The single-file log
562e481d… is byte-identical to sha1's single-file log (same one-line
"Undefined call: __go_dsa_clone_u8" R1 seam).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/crypto/sha3/ + crypto/internal/fips140/sha3/)

| file | bytes | sha256 |
|---|---|---|
| sha3.go | 6526 | 7721e5085455b040e2856a05e10d9612c4c6532888f27b7d5edd890ab94659ed |
| sha3_test.go | 14668 | b2a04ca5c04370ef55c080e808c99fd3947cfc6def9822ae6ff867bb024a8d3d |
| fips140/sha3/sha3.go | 6727 | a6b82ad004d074be55eb27dd37b76521f3c4dd1c7c7e8dc54de3047385c0889b |
| fips140/sha3/keccakf.go | 10850 | 4bb1be9fa0904272790ad452bafb18d4fb8adfb14075555692a3415ca7391c4e |
| fips140/sha3/shake.go | 5090 | ed11327ccbebefbcefd4edcd89e52554057d89d5f50f9cb142ff7daff78fd2fa |
| fips140/sha3/hashes.go | 1622 | ef12ea1350256c1e0201b4464eff57d949bc6b5daeb6113e48924877d1123a04 |
| fips140/sha3/cast.go | 805 | 4fd14d4f9c5265e93ca01389533ff21029a7fa9f6cd4d354db099afa1c591c48 |

sha3.go is a thin wrapper; the real implementation is fips140/sha3 (Digest
sponge: 200-byte state, n/rate/dsbyte/outputLen/direction; Keccak-f1600;
SHAKE/cSHAKE; marshal 207 bytes, magic "sha\x08"/"sha\x09"/"sha\x0a"/"sha\x0b").

## Model / mimic / generators

| file | lines | sha256 |
|---|---|---|
| wave2-oracle/crypto_sha3/sha3_model.py | 541 | 11d817f7eb1ef5a34d922f987ce4637693683ae0eda9e53e926ca04b205aa7d5 |
| wave2-oracle/crypto_sha3/gosha3-mimic_test.go | 219 | aa69fee661fc8845f5b167d067c3cd38e51c300f1d5d07447a47796c6d58e925 |
| wave2-oracle/crypto_sha3/gosha3-mimic.out | 99 | cd36e7cb6e93aad914b0396f4f86e3ce2f8e80abc2011d112a2200857bb4bd2e |
| wave2-oracle/crypto_sha3/xcheck.py | 76 | (generated during verification; model-vs-mimic cross-check) |
| wave2-oracle/crypto_sha3/gen_sha3_errs.py | 68 | 1dedd1e17d3ba9eb7c36061d915c0c4c28c2d12c827ad5e76f19fe3c49dfe24e |
| wave2-oracle/crypto_sha3/gen_sha3_vecs.py | 200 | 78a18c840b74bda8c441967b0faf8c6f27e88a494298d644b8efb24e93afd5d4 |
| wave2-oracle/crypto_sha3/assemble59.py | 21 | e809ad48a992f55e145a16d5b4d0993e2c1dcab71d82d86fc4781db5f6720317 |
| wave2-oracle/crypto_sha3/audit_redecl.py | 58 | (copied from crypto_sha256 oracle dir) |

Python model: MODEL-ALL-OK, 450 checks, 0 failures.
Go mimic: `--- PASS: TestSha3Mimic`, `ok crypto/sha3`, 95 SHA3-/SHAKE-/KECCAK-/CSHAKE- lines.
Model vs mimic cross-check: XCHECK-ALL-OK, 81 checks.

## Counts

- Functions: 177 total = 38 go_crypto_sha3_* (32 public API + 6 demos) + 139 __go_sha3_* helpers (106 vec leaves + 8 errs + 25 body helpers).
- Public API (32): new224, new256, new384, new512, new_legacy_keccak256, new_legacy_keccak512, new_shake128, new_shake256, new_cshake128, new_cshake256, write, sum, shake_read, shake_sum, reset, size, block_size, sum224, sum256, sum384, sum512, sum_legacy_keccak256, sum_legacy_keccak512, sum_shake128, sum_shake256, sum_data, sum224_data, sum384_data, sum512_data, marshal, unmarshal, clone.
- Demos (6): rfc3, streaming, boundaries, marshal, errors, shake.
- Structs (3): GosSha3, GosSha3Result, GosSha3BytesResult.
- Consts (8): GO_SHA3_ERR_BAD_MAGIC 900351, GO_SHA3_ERR_BAD_SIZE 900352, GO_SHA3_ERR_BAD_FUNC 900353, GO_SHA3_ERR_WRITE_AFTER_READ 900354, GO_SHA3_SIZE224 28, GO_SHA3_SIZE256 32, GO_SHA3_SIZE384 48, GO_SHA3_SIZE512 64.

## Codes

- Panics: none live. Reserved 77604–77607.
- Target ids: 900351 (bad magic), 900352 (bad size), 900353 (bad function), 900354 (write after read) live; 900355 reserved.
- Collision check done before writing: no 77604+ or 900351+ claims in wave2/staging except digit-run false positives in rsa keygen files and old splice files.

## Reused landed helpers

- __go_dsa_clone_u8 (landed crypto/dsa) for Vec<u8> clones.
- go_bytes_equal (landed crypto) for digest comparisons.
- go_errors_nil / go_errors_target_id (landed errors) for error identity.
- __go_sha3_keccak is self-contained (textbook 24-round theta/rho/pi/chi/iota, NOT Go's unrolled keccakF1600Generic — same permutation, verified byte-equal against Go on every vector).

## Deviations (disclosed)

- Real incremental streaming SHA-3-224/256/384/512 + legacy Keccak-256/512 + SHAKE128/256 + cSHAKE128/256 (FIPS 202, SP 800-185, real Keccak-f1600); marshal is 207 bytes (+ initBlock for SHAKE); FIPS-only gates not ported; New() constructors return GosSha3 directly; Clone is corpus-added; Go's 64 KiB Write chunking not ported (plain rate-sized block loop, same observable behaviour); Go's SHAKE has no Size() — corpus size() returns output_len (32/64), the default output length of Go's SHAKE.Sum.
- Go panics on Write after Read and Sum after Read; the corpus returns error 900354 ("sha3: Write after Read") instead — SLA has no panic primitive on this path. Demos assert the error id.
- Go's Digest.UnmarshalBinary says "sha3: invalid hash state" for size errors (not "invalid hash state size" as in sha1/sha256) — the corpus uses Go's exact sha3 string.
- sha3's unmarshal indices are correct (s0 from b[4]) — the landed md5 off-by-one finding does NOT apply here. The md5 fix decision is Muse's, not this batch's.
