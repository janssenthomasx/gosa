# MANIFEST — crypto/sha256 (wave-2, splice 58)

Package: crypto/sha256 (CENSUS-170.md line 283, type 纯摘要， prefix go_crypto_sha256_*).
Base: splice57_sha1.sla (92,418 lines, sha256 d75a8b24e322bb8cc8a92eb1df9389d72f9837ac18b47c7359c639d2a20be672).
Splice: splice58_sha256.sla, 95,528 lines, sha256 a3b71a3ccbc12b44f097b7723fb1464fbcecdbdff5bc7c4e9b9d317c67dff992.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice58_sha256.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call go_errors_nil (R1 seam — helper lives in landed errors.sla).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/crypto_sha256.sla | 3110 | fafc57d37bed777241b0f9c2c5295ed89ea9a16eabf459700da7347a48104166 |
| wave2/crypto_sha256_body.sla | 982 | 53e76cc1fd4025733a86c819cf9d73421fcbd270e02607f1018fbb2df9b913be |
| wave2-oracle/crypto_sha256/sha256_errs.sla | 104 | c6179c5884bba84ff7cac313d7a98fa33e1699f9d53cb6b51f1b28cecdf25fc4 |
| wave2-oracle/crypto_sha256/sha256_vecs.sla | 2024 | 4b6c60844a1a2fc27eaf22f289ba2e936d11235b3fdb20d88cb322f4544ea3d5 |
| wave2/build58_sha256.py | 77 | 9844e0560a11bc03cbf398e1bbdceae5fd940aee9924f5d626c324c842ce3b8e |
| wave2/run58_sha256.sh | 32 | 5bed03c981d065b76c2c19a171374ffc389b52eb1392e15567f781d9b7d539bf |
| wave2/splice58_sha256.json | 21 | 976c67320ac983026269f7c515bf05ad0719a1505f06aa6c2d3a06b5cd9c2851 |
| wave2/check58_fresh.log | 1 | 19bfce7bf3072aeda2829b257a3074296e52028c0ed60b10592daecb180c0376 |
| wave2/check58_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check58_single.log | 1 | e45e4c246273b5bf018dcb0a6f9e33b0117a62cf86533199b087e05ccdb0f203 |
| wave2/build58_sha256.log | 6 | 2c811addc7e28af8cb6813895cefef5a6629e9c395a1e7ef22594ea6e3660e2c |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/crypto/sha256/ + crypto/internal/fips140/sha256/)

| file | bytes | sha256 |
|---|---|---|
| sha256.go | 1796 | 34c5c7e8408022e7b8fd570453aebe6a95607761c14fbae61f465f9ba6328da9 |
| sha256_test.go | 38721 | 49b6a699ef48f46b3dcf620fd2f621d90931e401c6e80b58e066bee3288905bc |
| example_test.go | 817 | df5a8c748779f4974e0b52eed4144b9d8ab308161c4d5a46fcf1033bc1a67735 |
| fips140/sha256/sha256.go | 5520 | 94f8a5508cda46bc036b891d32eae19eb31253946d3442e44d4bb3e0341643b8 |
| fips140/sha256/sha256block.go | 2391 | eb49287421c308743473db444fff531f65231f1c5d8ecbc48b6b4ca1441975ec |
| fips140/sha256/cast.go | 785 | 69d07cca38c33f57bd7f6baa36a4d0c69b21aa4d6a1c1ed9d32dedd196b97b2f |
| fips140/sha256/sha256block_noasm.go | 341 | b481697aa528de27d61b405f4cdc5f5ab262c0a64d291a6d8e17ecf2e6f0793d |

sha256.go is a thin wrapper; the real implementation is fips140/sha256 (blockGeneric, 64 K constants, Digest h[8]u32/x[64]/nx/len/is224, marshal 108 bytes, magic "sha\x03"/"sha\x02").

## Model / mimic / generators

| file | lines | sha256 |
|---|---|---|
| wave2-oracle/crypto_sha256/sha256_model.py | 281 | a4fcf944c96ba3adc18f4777993e11c1c32a87cf4eff66a4ff6656380e8106d8 |
| wave2-oracle/crypto_sha256/gosha256-mimic_test.go | 151 | 78b90c81fdceb18b8beb12c97492f583403af48145ffe1920411959840caead4 |
| wave2-oracle/crypto_sha256/gosha256-mimic.out | 60 | 1902dab89fc2f76dbc85589d0d57f71b49c5f391678733a4df54fc16c5ec207c |
| wave2-oracle/crypto_sha256/gen_sha256_errs.py | 51 | 2a8748160420fdc3c10f245db7d2128f664405a487167d21f364b299a8d85907 |
| wave2-oracle/crypto_sha256/gen_sha256_vecs.py | 133 | 3ece5532f362d6a84bea9c2835adb2b4e139a570476ba369ddbd8de8ccde8318 |
| wave2-oracle/crypto_sha256/assemble58.py | 21 | 9555d2699068721c0464cd5c9c6f0cef07f52cf54f36c63a995d16b428791f9a |

Python model: MODEL-ALL-OK, 486 checks, 0 failures.
Go mimic: `--- PASS: TestSha256Mimic`, `ok crypto/sha256`, 60 SHA256-/SHA224- lines.

## Counts

- Functions: 82 total = 21 go_crypto_sha256_* (15 public API + 6 demos) + 61 __go_sha256_* helpers.
- Public API (15): new, new224, write, sum, reset, size, size224, block_size, sum256, sum224, sum_data, sum224_data, marshal, unmarshal, clone.
- Demos (6): rfc256, streaming, boundaries, marshal, errors, sha224.
- Structs (4): GosSha256State, GosSha256, GosSha256Result, GosSha256BytesResult.
- Consts (5): GO_SHA256_ERR_BAD_MAGIC 900347, GO_SHA256_ERR_BAD_SIZE 900348, GO_SHA256_SIZE 32, GO_SHA256_SIZE224 28, GO_SHA256_BLOCK_SIZE 64.

## Codes

- Panics: none live. Reserved 77600–77603.
- Target ids: 900347 (bad magic), 900348 (bad size) live; 900349–900350 reserved.
- Collision check done before writing: no 77600–77603 or 900347+ claims in wave2/staging except digit-run false positives in rsa keygen files.

## Reused landed helpers

- __go_dsa_clone_u8 (landed crypto/dsa) for Vec<u8> clones.
- go_bytes_equal (landed crypto) for digest comparisons.
- go_errors_nil / go_errors_target_id (landed errors) for error identity.
- __go_sha256_block is self-contained (does NOT reuse landed __go_hkdf_sha1 — that stays hkdf's internal helper).

## Deviations (disclosed)

- Real incremental streaming SHA-256 + SHA-224 (FIPS 180-4, real blockGeneric port); marshal is 108 bytes ("sha\x03"/"sha\x02"); FIPS-only gates not ported; New()/New224() return GosSha256 directly; Clone is corpus-added; Go's 64 KiB Write chunking not ported (plain 64-byte block loop, same observable behaviour); Go's crypto/sha256 has no ConstantTimeSum — none ported.
