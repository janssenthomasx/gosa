# MANIFEST — debug/elf (wave-2, splice 63)

Package: debug/elf (CENSUS-170.md line 288, type 纯 ELF 解析；低优先级， prefix go_debug_elf_*).
Base: splice62_dwarf.sla (121,570 lines, sha256 fe97ed67c15f8d00d398d032fbfbc31cba5b0b76512acedf62bd56664dca5f8c).
Splice: splice63_elf.sla, 154,803 lines, sha256 3721d46a55fdef9f0adccb3f427ab98aa66eb2d53de0b631ea4ef354339275d8.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice63_elf.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call __go_b_append (R1 seam — helper lives in landed bytes/bufio).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/debug_elf.sla | 33233 | 95b2afdf2761769673ba5422c576c05b656c68a5ae052579f0a4938d0160c525 |
| wave2/debug_elf_body.sla | 2463 | e17dde8a1a865562f3d855a48f3c7e92958736abe9f170f71ebc145152c8bb8f |
| wave2/debug_elf_msgs.sla | 2017 | 0bf5759d36964d578e856292425e8fa25af20b371be49179051520c07e9713a3 |
| wave2/debug_elf_demo.sla | 2789 | a154c563d737d570aa4513c35181d44a9b5a06d1802a9900251efff1c0aa8041 |
| wave2/elf_tables.sla | 25964 | af4ef1c23abb5a375b871f52966f7ceb41b5f1710e027ad45104dab2aa45d16f |
| wave2/build63_elf.py | 74 | 61d77a83ac3a393ae6eac500dbef4368883f0995eb5de48b19f4a9b665874535 |
| wave2/run63_elf.sh | 36 | 639e86bbb358621cfac4cbca50a4a0585dea6b4a8c31f72d16d2241935a7baa6 |
| wave2/assemble63.py | 28 | e87ad524e91272c2ae6d5d7bbef3125775ea546588cf30fb47c6c894aac633a1 |
| wave2/splice63_elf.json | 21 | 71517095ce721a882751558e5fe71a806f946f8baa6ac45ec85f4c5c49210f3c |
| wave2/check63_fresh.log | 1 | 3cea3b1b5c857c947e802fbdbebd4cd86253de1003cb5ffbe0daa58d6326b600 |
| wave2/check63_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check63_single.log | 1 | be06bdc109890ca6295241549c6557a64e829ed8490244d967a451ed35d96d5b |
| wave2/build63_elf.log | 6 | bb6977db11a4ba723a40eb9bfb43b9d48cee11a5f93486f2d103f2e3cbfd3c98 |
| wave2/assemble63.log | 5 | bc771c924786908e4ee02853c7a019fca950cd3894dbb62f91b15517f447375a |
| wave2/run63_elf.out | 32 | 9a5dbebf09ec544f07c42b80666cd536ff68b938b6d3f8d68e472fca0d13a6b3 |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove). The single-file log
be06bdc1… is byte-identical to dwarf's (same one-line R1 seam: "Undefined
call: __go_b_append" — the helper lives in landed bytes/bufio, not in the
elf file alone).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/debug/elf/)

| file | bytes | sha256 |
|---|---|---|
| elf.go | 140026 | ff2f811d29a56303bad96c3c7cff1a83814a974503a51cee918a314a96eb476e |
| file.go | 49880 | 75172f0bc6d0ebbf063ee5f726a0a4238bb5562bffe1761cfe5d55083161668f |
| reader.go | 2148 | 64b2b9c0a58485efa1711ba08707293466f7a4a2dcee88d1a1b63b6b4d3d5727 |

All three oracle files were sha-verified against the box Go tree (backup
entry 31.59.138.83). Box /usr/local/go/src/debug/elf/testdata/ (gcc-386-
freebsd-exec, gcc-amd64-linux-exec, go-relocation-test-*.obj, compressed-
*.obj, zdebug-test-gcc484-x86-64.obj, libtiffxx.so_, hello-world-core.gz)
was used box-side for the mimic goldens only, not mirrored locally.

## Python model

elf_model.py (476 lines, 1b6c748923c2c75a70e2add64e86ac02759ec45dc7b8ca5c64d4246c3a9f1835):
**MODEL-ALL-OK, 32 checks, 0 failures** — fixture build + NewFile, section
data (text/zlib/.zdebug/NOBITS), symbols, dynsym, versym, dynamic tags,
DWARF relocation (R_X86_64_64 → 0x2100), R_SYM/ST_* round trips, version
index, error cases (bad magic, unknown class, truncated, no symtab).
Output expectations.json (a62d086065e2bd21f0ffa88d077009ae1e2d480efeed2ce303d175ee06cf6399,
17 keys). Fixture fixture.bin (2,152 bytes,
6f8422467eb673eed56f269b7fb79f3ce8976d1f46995468c4e5041f14bcc23e).

## Go mimic

goelf-mimic_test.go (274 lines, ea45de531f6db74dc4a9f82ea71d292411b3ed2de15b33a887fa37504a809763):
**MIMIC-ALL-OK, PASS** (output goelf-mimic.json, 83 lines,
4899dc558a24e03d4447d27857bea2dcc962ff5842becd836a646a5979a9c327;
goelf-mimic.out, 8 lines, 15b6352222240d9e64a6a4e7e03dce77f2b1dbe6ea0742481e660268c175544b).
Runs the real Go 1.27.2 debug/elf (stdlib, no vendored copy) over the same
fixture. Model vs mimic cross-check (xcheck.py, 34 lines, a9ad3219f0d39627606213d0e861fd9b4deb5498b797c9a97b165b68025a66d9):
**XCHECK-ALL-OK, 17 keys** (Go []byte JSON is base64; xcheck decodes it
before comparing). Mimic goldens (7 lines): gcc-386-freebsd-exec
sections=30 syms=74 dynsyms=16 libs=1 dwarf=ok; gcc-amd64-linux-exec
sections=37 syms=73 dynsyms=3 libs=1 dwarf=ok;
go-relocation-test-gcc424-x86-64.obj sections=23 syms=15 dynsyms=0 libs=0
dwarf=ok; go-relocation-test-gcc482-aarch64.obj sections=20 syms=17
dynsyms=0 libs=0 dwarf=ok; zdebug-test-gcc484-x86-64.obj sections=21
syms=15 dynsyms=0 libs=0 dwarf=ok; compressed-32.obj sections=21 syms=15
dynsyms=0 libs=0 dwarf=ok; compressed-64.obj sections=21 syms=15 dynsyms=0
libs=0 dwarf=ok.

## Tables generator

gen_elf_tables.py (185 lines, 7115f7a39fc71026dafc8303221893d34696330db7c944e08a20841da6a7fa43)
→ elf_tables.sla (25,964 lines, af4ef1c2…): 1,492 consts (GO_ELF_<GONAME>)
+ 1,400 string-table entries; 31 enum types with String/GoString fns
(62 fns) + generic __go_elf_string_name / __go_elf_flag_name, mirroring
Go's stringName/flagName exactly. parse_elf.py (71 lines, 57301642…)
→ elf_parsed.json. Demo generator gen_elf_demo.py (390 lines, f749d313…)
→ debug_elf_demo.sla (29 fns: 1 fixture + 21 string helpers + 1 eq wrapper
+ 6 demos). Msgs generator gen_elf_msgs.py (72 lines, 63ec4b05…)
→ debug_elf_msgs.sla (66 fns, 2,017 lines).
