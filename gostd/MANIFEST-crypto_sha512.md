# MANIFEST — crypto/sha512 (wave-2, splice 60)

Package: crypto/sha512 (CENSUS-170.md line 285, type 纯摘要， prefix go_crypto_sha512_*).
Base: splice59_sha3.sla (103,842 lines, sha256 a1e3fbaca94d9f397e6f3c56a123461c6aa40c9ed8f7e903052a00f5fd006b22).
Splice: splice60_sha512.sla, 110,634 lines, sha256 a792915ebf0ffbe67ac43c47920e5b0add007f6e5b24856e36694adc001f8375.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice60_sha512.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call go_errors_nil (R1 seam — helper lives in landed errors.sla).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/crypto_sha512.sla | 6792 | 75e4dc07ff4839e5001ccda6d008edbeee7acbb3c47002e5e11b4c7329202a2a |
| wave2/crypto_sha512_body.sla | 1269 | 446613aaa0f3dce22ccc2474a0ba468720316d8664cbf8affca53ab83abbcb56 |
| wave2-oracle/crypto_sha512/sha512_errs.sla | 104 | 574b93e5c802feb89e7fa2c36e1d67357cf0014a1cc0e561fea8992e5a97d32f |
| wave2-oracle/crypto_sha512/sha512_vecs.sla | 5419 | 968cfd961bdd2d6bc13377c4b2437dbfbd6bbe93aa113dda7ee04f26f1029a7f |
| wave2/build60_sha512.py | 80 | 5a290a2ea21288234fbc21c63e1f41b2da537cb8afe7d13e5c5d799a46f29932 |
| wave2/run60_sha512.sh | 32 | baecfd9aa6a1fac63d8ad41de08a5dd0159469b916b0d29542ddaae062eee29e |
| wave2/splice60_sha512.json | 21 | fd0ba7ea087134f39e7d18fadc8307518b9c6735efe0d7e6de56576bec141ea7 |
| wave2/check60_fresh.log | 1 | 296f35652f1d66f461a2a9ea56a43c48a8e5b6ba9414de6c4639a45f018b5bf4 |
| wave2/check60_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check60_single.log | 1 | e45e4c246273b5bf018dcb0a6f9e33b0117a62cf86533199b087e05ccdb0f203 |
| wave2/build60_sha512.log | 6 | 53ec6befdd31d8ec49d1adb65d4f4af15ce1637459df0f6eab2e963ddd29d43f |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove). The single-file log
e45e4c24… is byte-identical to sha256's and rc4's single-file logs (same
one-line "Undefined call: go_errors_nil" R1 seam).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/crypto/sha512/ + crypto/internal/fips140/sha512/)

| file | bytes | sha256 |
|---|---|---|
| sha512.go | 3389 | f2edc5fa3205fd4e2bc39d0b72a5dc368d8e5b7ab65816fe43e7db62ab495c50 |
| sha512_test.go | 110309 | a8e9bfb60efaf583654b267f21a5fe1fdf5cb0d0e7d9ffe0e2239bf0c9e5dcde |
| fips140/sha512/sha512.go | 7390 | 2d5b0c8c656c71c5a9eff37daf1919141e7742f519c7ad135336ee8805f76cdc |
| fips140/sha512/sha512block.go | 3309 | 4c5febb80a02435b3b9baa16b6009dbb7ed4dbc6027455bbe7eb609109803ffb |
| fips140/sha512/cast.go | 989 | 636a680a20fab95604ac603e337230c7f5ebc06563dda40aa2fdc13d8235c55f |
| fips140/sha512/sha512block_noasm.go | 333 | 868546eb72313abd97c42d04409e991966abc0f1de6b9812c24f75e0f1453a83 |

The staged sha512.go.txt from the previous (errored) coordinator was
polluted with a directory listing in its first 16 lines; it was repaired
by stripping those lines and re-verified byte-identical to the box file
(sha f2edc5fa…). All six oracle files above were sha-verified against
the box Go tree.

## Python model

sha512_model.py (295 lines, f46ee098c81c1c8aa566719d321cc59546fd85dbb325be57cb7351eb47dfeafc):
MODEL-ALL-OK, 299 checks, 0 failures — FIPS 180-4 one-shots for all four
variants vs hashlib (empty, abc, 56-byte, fox, million-a); padding
boundaries 111/112/127/128/129/239/240/255/256; streaming chunked /
sum-twice / reset / empty-write / 1/127/72 split; clone independence;
marshal/unmarshal round-trips fresh + after-abc for all four variants;
wrong-variant unmarshal errors; 40 random lengths vs hashlib.

## Go mimic

gosha512-mimic_test.go (126 lines, 0b8cb26f136da0453919a51518299b8b1a41584677a76ebecb2674db0a8987a9):
PASS (`--- PASS: TestSha512Mimic`, `ok crypto/sha512`, 72 SHA512-/SHA384-
lines; output gosha512-mimic.out 72 lines, 8e04645e085fa0355a9926d8909e3c7def5bad1bc192b557bb12a4fd7e48c9ca).
Mimic file removed from box Go tree; `go vet` rc=0, tree clean. First pull
filtered `^SHA512-` and dropped the 14 SHA384 lines; re-ran and re-pulled
all 72 lines. Key mimic facts: marshal len 204 (magic "sha\x07" for 512);
fresh 512 blob first state word 0x6a09e667f3bcc908; errors: bad magic →
"crypto/sha512: invalid hash state identifier", bad size →
"crypto/sha512: invalid hash state size", wrong-variant (384 blob into
a 512 digest) → bad magic. Model vs mimic cross-check: XCHECK-ALL-OK,
61 checks.
