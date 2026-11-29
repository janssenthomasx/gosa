# MANIFEST — crypto/subtle (wave-2, splice 61)

Package: crypto/subtle (CENSUS-170.md line 286, type 常量时间比较，纯， prefix go_crypto_subtle_*).
Base: splice60_sha512.sla (110,634 lines, sha256 a792915ebf0ffbe67ac43c47920e5b0add007f6e5b24856e36694adc001f8375).
Splice: splice61_subtle.sla, 111,415 lines, sha256 a554c41c419e14cc01a7e36454dbd378b46189ea943fe358bf4117dd98aa55f3.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice61_subtle.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call __go_dsa_clone_u8 (R1 seam — helper lives in landed crypto/dsa).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/crypto_subtle.sla | 781 | 49dae5dad69efe379ae90466dffcd0dd0e0502942e331b8259651abccd0e6f0a |
| wave2/crypto_subtle_body.sla | 693 | 00eae1e719f3e645658c6c03ba7c1d0209d3e76ae751fbd219b773f5afd42520 |
| wave2-oracle/crypto_subtle/subtle_errs.sla | 88 | 04044758aac4e83dde70b65881c715dbab4821b11e757bef85aad045ef6e8e98 |
| wave2/build61_subtle.py | 80 | 440d11ab207e4cc5644c6b465f54aac97ec216b0d06453b57865851e5b13be2d |
| wave2/run61_subtle.sh | 32 | bc47e032006911a447a42e6b4c2626671c34ed06421d2b3ca21e18cc44bd929a |
| wave2/splice61_subtle.json | 21 | 52cf50aa907f4b29da9ca40ac783d42390ce4e53aceab66dddb0355295d464bb |
| wave2/check61_fresh.log | 1 | f274fe0cc33f1ff8da748e431f03bcdb15da3f0bf49bee69f0651e75dd73f9d1 |
| wave2/check61_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check61_single.log | 1 | 562e481d54bc8aaaf2fe7f70d3bee3700b6a10d20c9e551b99dd4b57b80acaa4 |
| wave2/build61_subtle.log | 6 | 0e688a46f8350e3eaaa664c6e6afa684183d4326e1c4f021acc7983819351199 |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove). The single-file log
562e481d… is byte-identical to sha1's and sha3's single-file logs (same
one-line "Undefined call: __go_dsa_clone_u8" R1 seam).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/crypto/subtle/ + crypto/internal/constanttime/ + crypto/internal/fips140/subtle/)

| file | bytes | sha256 |
|---|---|---|
| constant_time.go | 1836 | 34a907482c81c783f55fbbeddb8099859e9d6c304c623f58d1f285fce4476940 |
| constant_time_test.go | 3148 | 3e49aeb0f2d831a4ad1c1f9772aed785943eb2ccb082bee4df3f0e59271d4b96 |
| dit.go | 2026 | 6049fc374092a432b4af6693c898905723d035c691e6a9dbd752f91557ff5aa6 |
| dit_test.go | 1963 | eaaf9d1d7ca015e558720a3a009629b1843cff7dd778a59a682d29d169bc0f72 |
| xor.go | 606 | f438a661cf333ea488b3c4b227bdba8d2fd5914d916c7b327eb39e343db27296 |
| xor_test.go | 4944 | a36e420f50a16c01fc03e4670742efbe361d6dce2d5254ccd8c3f1bdf3ca2294 |
| internal/constanttime_constant_time.go | 1319 | ecc01311f2c0e9ffd370180a9d65fba21d043417e7408ed924327ebc46f8ef95 |
| internal/fips140_constant_time.go | 2031 | 00dedee2714c025f96c9ef89f94d9f6dfdfab2fc3ec757c62134bdaed177c5cc |
| internal/fips140_xor.go | 880 | 7ee3aa840d46884e788f1fa42fc9d276dd8272fc44f9df3f57bf6467291f13c0 |
| internal/fips140_xor_generic.go | 1730 | 40868932252ef5f17314bd10d83505208a86dd3db41e8a584f0b75b157f28698 |

All ten oracle files were sha-verified against the box Go tree (backup
entry 31.59.138.83). The previous coordinator (55b1de16, errored on a
truncated model response) left this staging plus the model, xcheck and
mimic; all were re-verified first-hand and reused, not redone.

## Python model

subtle_model.py (247 lines, a2f38bcb147fabac285dab9d00ec0f155b1072a733ac275cbfe77fede80cf031):
MODEL-ALL-OK, 317 checks, 0 failures — Go's TestConstantTimeCompare /
ByteEq / LessOrEq tables; compare 16/32-byte vectors; 60 random
compares; select incl. the intrinsic superset (v=2, v=-1) and i64 edges;
byteeq 40 random; eq int32 edges + 40 random; lessoreq table + edges +
40 random; copy v1/v0/empty/v2-mask/v-1-mask/len errors + 30 random;
xor basic/min/empty/dst-short/self/exact + 40 random; DIT runs f +
nested; Go-verbatim error strings.

## Go mimic

gosubtle-mimic_test.go (126 lines, 13b571b33378d19f0d8f1425466f65cc42a70c764695e71b91a65b2531d6c9c6):
PASS (`--- PASS: TestSubtleMimic`, `ok crypto/subtle`, 51 SUBTLE- lines;
output gosubtle-mimic.out 51 lines, ad72264713d1a418ffa31ccf4f95009949dbb08f3d06e8ff3365e31f03fc7d58).
Mimic file removed from box Go tree; `go vet` rc=0, tree clean. Key mimic
facts: copy panics "subtle: slices have different lengths"; xor panics
"subtle.XORBytes: dst too short" and "subtle.XORBytes: invalid overlap";
DIT runs f immediately, nested runs inner. Model vs mimic cross-check:
XCHECK-ALL-OK, 58 checks.
