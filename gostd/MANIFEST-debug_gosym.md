# MANIFEST — debug/gosym (wave-2, splice 64)

Package: debug/gosym (CENSUS-170.md line 289, type Go pclntab/symtab 解析；低优先级， prefix go_debug_gosym_*).
Base: splice63_elf.sla (154,803 lines, sha256 3721d46a55fdef9f0adccb3f427ab98aa66eb2d53de0b631ea4ef354339275d8).
Splice: splice64_gosym.sla, 158,239 lines, sha256 25c2b9104e513c4b645b25c937ed949165a723cd11dcd8d7710dcb7c62db6c68.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice64_gosym.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call __go_b_append (R1 seam — helper lives in landed bytes/bufio).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/debug_gosym.sla | 3436 | ca557756d14c3cdc0b8e36b79e98dc14984eefa38aeff4eee7be9462c8b46424 |
| wave2/debug_gosym_body.sla | 2036 | 0febb33a25e886247c3bcc90e831a885f707525795d0d25230e5dd1375492888 |
| wave2/debug_gosym_demo.sla | 356 | cd8589677e0e90ee04d412b8213a67f7ff32819c7f3e54c2025a014e4d0c8416 |
| wave2/gosym_tables.sla | 1044 | 45e6cabc378e9241aa5d00f35c81758eae94e84910a0af089f57b0eebef7e1b4 |
| wave2/build64_gosym.py | 74 | 0db134f3e15f78db20d344c15fc2ad3c8a95141adcda0729b2dead39af11ad15 |
| wave2/run64_gosym.sh | 36 | 1cad38cbe80be4dfe98ba80fd2942510209abf2b8800dfb7f011459c3d2b0140 |
| wave2/assemble64.py | 29 | 9a8a876cdf00e6723d1b472ebb2f4214fcf5c3c82f8f2f3dc22777e03b934e45 |
| wave2/splice64_gosym.json | 21 | f5f730d97b1f8372661e5f7bc5fa54bf41c0f56728de76af4d859be3e07b54d4 |
| wave2/check64_fresh.log | 1 | f4bf37ca5012a1271cc6e821de2b4ed88452b19e8bebfcfa350a060720e1cdb4 |
| wave2/check64_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check64_single.log | 1 | be06bdc109890ca6295241549c6557a64e829ed8490244d967a451ed35d96d5b |
| wave2/build64_gosym.log | 6 | 25a796d99d713677377aa2bcec3cc68bb6c2df77cdca02c02042c8dbd13b7731 |
| wave2/assemble64.log | 4 | 116ce2d90208a83301859e7fe0a3e59da846518c1961ce1abd819a39ed752f1d |
| wave2/run64_gosym.log | 32 | c04172910ecc945ff046a6b1c17cce479345b2314c8e3b06c79e17d11bec8e88 |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove). The single-file log
be06bdc1… is byte-identical to dwarf's and elf's (same one-line R1 seam:
"Undefined call: __go_b_append" — the helper lives in landed bytes/bufio,
not in the gosym file alone).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/debug/gosym/)

| file | bytes | sha256 |
|---|---|---|
| pclntab.go | 19446 | 8ce99c39406486fd5d380eb99fe28e53375457ee45c87a7b27d505527232ba67 |
| symtab.go | 17666 | e8d281a163801cd9c8309c5b8092f6dffee6261779f0df02c9492594ce3cf3e1 |

Both oracle files were sha-verified against the box Go tree (backup entry
31.59.138.83). Abi magics verified from box
/usr/local/go/src/internal/abi/symtab.go: Go12=0xfffffffb,
Go116=0xfffffffa, Go118=0xfffffff0, Go120=0xfffffff1. Version iota:
verUnknown=0, ver11=1, ver12=2, ver116=3, ver118=4, ver120=5.

## Python model

gosym_model.py (998 lines, 27e31e558a6d18a6ac8698e8b199c3c81799fa6bba218ef9b44f8f7d9225a8f2):
**MODEL-ALL-OK, 43 checks, 0 failures** — full reference implementation
(LT pcvalue/step/findFileLine/go12*, walksymtab, Table, name methods) +
fixture builder (Go 1.20 LE pclntab, 2 funcs: main.main 0x1000–0x1020 lines
10–12 files main.go/lib.go, main.helper 0x1020–0x1040 lines 30–31; symtab
with 10 syms incl. 'f'/'z'/'Z'/etext/D/B; old-format line table).
Output expectations.json (95667a504e1c331b76756e8614ba9e03b98862bd0bcfc7bb18e39ed3bc5f185e,
43 keys). Fixtures: fixture_pcln.bin (251 B, 41a866d6…),
fixture_symtab.bin (136 B, e5032aba…), fixture_symtab_notext.bin (58 B,
d32f50c9…), fixture_old.bin (3 B, d87c9ff0…).

## Go mimic

gosym-mimic_test.go (228 lines, dca5b48d4116610e7cc39c3a78f1f70e40825b0053c05f657cc62a9edaa856c8):
**MIMIC-ALL-OK, PASS** (output gosym-mimic.json, 45b2d531a69321d39a09cba874cd19bc0d5cabd07910becb742151be32383c1e).
Runs the real Go 1.27.2 debug/gosym (stdlib, no vendored copy) over the
same fixtures. Model vs mimic cross-check (xcheck.py, 55 lines,
253076200392e1a2ba0e38a2326072fa918b3340fe3a77d701febf34aa316d23):
**XCHECK-ALL-OK, 28 keys**. Mimic lives on the box:
 /media/vdb/xiaohuoche-work/task170/wave2-oracle/debug_gosym/mimic/.

## Tables generator

gen_gosym_tables.py (76 lines, 99969affeea63c11593bc8e4f42ede8aa82038980fdf4d613f5240aefda2feb1)
→ gosym_tables.sla (1,044 lines, 45e6cabc…): 8 fixture fns + 31 string
builders (39 fns), generated from the fixture bins.

## Codes claimed (corpus-wide free checks 2026-11-29 ~23:4x CST)

Panics LIVE: none. Reserved: 77624–77627. Target ids LIVE: 900380
(DecodingError), 900381 (UnknownFileError), 900382 (UnknownLineError).
Reserved: 900383–900389. (The 7763e373 hits in landed files are hex
constants inside SHA-512/ed25519 K constants, not panic codes.)
