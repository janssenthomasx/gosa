# MANIFEST — crypto/sha1 (wave-2, splice 57)

Package: crypto/sha1 (CENSUS-170.md line 282, type 纯摘要， prefix go_crypto_sha1_*).
Base: splice56_rsa.sla (90,403 lines, sha256 3d7f2595c34afeacfaefd9a8a0e7e6727bb279eea31113dc8e5ccb87dc004ab0).
Splice: splice57_sha1.sla, 92,418 lines, sha256 d75a8b24e322bb8cc8a92eb1df9389d72f9837ac18b47c7359c639d2a20be672.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice57_sha1.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call __go_dsa_clone_u8 (R1 seam — helper lives in landed crypto/dsa, splice57:50140 region).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/crypto_sha1.sla | 2015 | 2130d6a893953f61814377f58fff0b68ec82c0032869f70e8b52237ba23352a9 |
| wave2/crypto_sha1_body.sla | 934 | b18af64c88029f83daa4c382df0f0422c5090580e5645df6e3503580b3ad59b3 |
| wave2-oracle/crypto_sha1/sha1_errs.sla | 100 | 01fe6de999fa00a2d6dbdd26f73424df79d0e2a2efc139293d6510040bbe4e81 |
| wave2-oracle/crypto_sha1/sha1_vecs.sla | 981 | c23afb747ca2b80e446490c6136a9e72d0dafa32002b6c4f79769f0399b4de12 |
| wave2/build57_sha1.py | 77 | 5f94470f4e8bbc5e470cac3ae96d80ddf58e4927dd76376e7f854fd982685b39 |
| wave2/run57_sha1.sh | 32 | c6f5ad53cee95559e0dff70cc0c00186ab5ae551fe5908d76863cbdc233dff97 |
| wave2/splice57_sha1.json | 21 | 87dfb767c36af4dd8dca24cded4c20fbba1789b7663949f156e41fc83a3def08 |
| wave2/check57_fresh.log | 1 | 214519499d1c48ff8211f740737fa3e3a8d7e6187da931b769f01e87b9d99253 |
| wave2/check57_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check57_single.log | 1 | 562e481d54bc8aaaf2fe7f70d3bee3700b6a10d20c9e551b99dd4b57b80acaa4 |
| wave2/build57_sha1.log | 6 | 4687bd427964a72bda548ef76b6ae63c20b3fa3f0bced8838df5fddbd3c8752b |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/crypto/sha1/)

| file | bytes | sha256 |
|---|---|---|
| sha1.go | 6523 | ee286c960d9f42c93e95c59838e74d4420641497fc3eb6e84ac2cc2d2e367ae7 |
| sha1block.go | 2332 | 64a5f9acf7a3dc268abbcd16e6727a8e105267393cd909c2736ec8d8f32a24f3 |
| sha1block_generic.go | 325 | a60e1750f81adb4592320655b7cc0e2e0aa8bf20f98123bf9c89530773d47332 |
| sha1block_decl.go | 280 | c49529cceac26a33b3e5cc465adbe947d6f90f8064fdc4bb2bec070df3d6b814 |
| sha1_test.go | 19568 | 62316b29280d5bab357f245ee1125477247bb90959e2c79f0434eb4a305409a6 |

No fips140/sha1 dir exists (sha1 is self-contained).

## Model / mimic / generators

| file | lines | sha256 |
|---|---|---|
| wave2-oracle/crypto_sha1/sha1_model.py | 278 | cfbfaa1de9efe2a9e2649aed4342f0f19bcf612210277e4e945437abf0e388b6 |
| wave2-oracle/crypto_sha1/gosha1-mimic_test.go | 120 | aa4f88f63b69cd1390e7153efa8826557c00e04a3b81ce1899a819cc09d25f8b |
| wave2-oracle/crypto_sha1/gosha1-mimic.out | 67 | 5c64b3f149e413ddcf3faa884bf06b2e1197eb14ddf5dbcd959edbb2b704b3bb |
| wave2-oracle/crypto_sha1/gen_sha1_errs.py | 52 | b7be6b3e7ac8cee1a8fe1adb4b49195db691699b8bcfe924be4d68e3c75262d8 |
| wave2-oracle/crypto_sha1/gen_sha1_vecs.py | 100 | b5e25e7f6394f412baa2e50e4e8deae60b971ea82474ee2d6ec645195c01eaa9 |
| wave2-oracle/crypto_sha1/assemble57.py | 21 | c44b3aad0815600f356c4095f8a2e2e7c0df14282f60782c488c958253bbd057 |

Python model: MODEL-ALL-OK, 260 checks, 0 failures.
Go mimic: `--- PASS: TestSha1Mimic`, `ok crypto/sha1`, 63 SHA1- lines.

## Counts

- Functions: 61 total = 17 go_crypto_sha1_* (11 public API + 6 demos) + 44 __go_sha1_* helpers.
- Public API (11): new, write, sum, constant_time_sum, reset, size, block_size, sum_data, marshal, unmarshal, clone.
- Demos (6): rfc3174, streaming, boundaries, marshal, errors, constsum.
- Structs (4): GosSha1State, GosSha1, GosSha1Result, GosSha1BytesResult.
- Consts (4): GO_SHA1_ERR_BAD_MAGIC 900343, GO_SHA1_ERR_BAD_SIZE 900344, GO_SHA1_SIZE 20, GO_SHA1_BLOCK_SIZE 64.

## Codes

- Panics: none live. Reserved 77596–77599.
- Target ids: 900343 (bad magic), 900344 (bad size) live; 900345–900346 reserved.
- Collision check done before writing: no 77596–77599 or 900343+ claims in wave2/staging except digit-run false positives.

## Reused landed helpers

- __go_dsa_clone_u8 (landed crypto/dsa) for Vec<u8> clones.
- go_bytes_equal (splice56:8008, landed crypto) for digest comparisons.
- go_errors_nil / go_errors_target_id (landed errors) for error identity.
- __go_sha1_block is self-contained (does NOT reuse landed __go_hkdf_sha1 — that stays hkdf's internal helper).

## Deviations (disclosed)

- Real incremental streaming SHA-1 (RFC 3174); ConstantTimeSum ports Go's constSum exactly (mask arithmetic, two-block port).
- Marshal is 96 bytes; FIPS-only gates not ported; New() returns GosSha1 directly; Clone is corpus-added.
- CROSS-BATCH FINDING (not fixed here): landed crypto_md5.sla go_crypto_md5_unmarshal reads state words one byte late (b[5..8] instead of b[4..7]); sha1's unmarshal uses the correct indices. Fix decision is Muse's.
