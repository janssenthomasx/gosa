# MANIFEST — debug/dwarf (wave-2, splice 62)

Package: debug/dwarf (CENSUS-170.md line 287, type 纯 DWARF 解析；低优先级， prefix go_debug_dwarf_*).
Base: splice61_subtle.sla (111,415 lines, sha256 a554c41c419e14cc01a7e36454dbd378b46189ea943fe358bf4117dd98aa55f3).
Splice: splice62_dwarf.sla, 121,570 lines, sha256 fe97ed67c15f8d00d398d032fbfbc31cba5b0b76512acedf62bd56664dca5f8c.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice62_dwarf.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call __go_b_append (R1 seam — helper lives in landed bytes/bufio).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/debug_dwarf.sla | 10155 | 8d851c9e1e5ac34d36da0ccb036907db8b3617e3c855a271ad80be2524e798d5 |
| wave2/debug_dwarf_body.sla | 5380 | ef55979b1fe320bc4f54872b29dafc0fc18ef10583111cd1b6647cfc225d99cb |
| wave2/debug_dwarf_demo.sla | 583 | 689c3313b37112770fa2519759e99cd6489866f73fd6c04ec0cc72e93d4c4569 |
| wave2/dwarf_tables.sla | 4192 | 022c5000e3a3bc9b30e9077c416f4cd640e652b7ca190b3f7dee102dab40bb24 |
| wave2/build62_dwarf.py | 81 | 0f06f3b8964a535bc8fcb41213d08cfa613e59e2450fab2f13c81f88d429adfd |
| wave2/run62_dwarf.sh | 36 | 1fe38b458549e7809a5f3fa6e9b22520dcd6647f1d780619722445d779f9b729 |
| wave2/assemble62.py | 29 | 22fe85d02ff19547fc836b0c1b63779fe9d1dfd7f67f08b2e07a61256a3d248f |
| wave2/splice62_dwarf.json | 21 | 5fabd48077c1be87c883d41e3f938aee98caca3e4bb09b05a16ffa6c0acec682 |
| wave2/check62_fresh.log | 1 | eb752cd1335eef0fa2269bd1e735334ec6e08821e2bf283383f11dc85541d528 |
| wave2/check62_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check62_single.log | 1 | be06bdc109890ca6295241549c6557a64e829ed8490244d967a451ed35d96d5b |
| wave2/build62_dwarf.log | 6 | a78e73b2a3f6d0158b53db790a37d7a60b64ded7f0c251fc1b43fcf83b9da120 |
| wave2/assemble62.log | 4 | 3881151fb730b129b045dbaf9d9a79c4477a327c9da51c4049852092f00b147c |
| wave2/run62_dwarf.out | 32 | bef08e9bc46e04035078ef8662793c06d4f0c2221f84ec70df6a3a391da64380 |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove). The single-file log
be06bdc1… is a new one-line R1 seam ("Undefined call: __go_b_append" —
the helper lives in landed bytes/bufio, not in the dwarf file alone).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/debug/dwarf/)

| file | bytes | sha256 |
|---|---|---|
| const.go | 14119 | 403dcf3af49a3b1e1b71892f626ad3cc2fe318a142dac6d98799bce16154aa06 |
| entry.go | 29848 | 73b11737a8193fbc034476c623b2ace98d176a00886e34899859403f1f8428ec |
| type.go | 22414 | d9f8a50bcd840ab8bb996a8a0f020f34ad56394ce698180094d268a6019b0ca2 |
| typeunit.go | 3692 | fd17a8eb01ca6f3ca9a3c33f2a2a43dbfaa0f9abae73dd9a505a2501e2e3dcd3 |
| unit.go | 4215 | f6a37be26bfa260910c31211fd4548a363373b6ca3559231e6ff62fa82b4e305 |
| open.go | 4225 | be1c3933750e41ebe71d83c7146d053ab3285845107155ae4b3ef2a47813b5e4 |
| buf.go | 3902 | ed83ab0ad6ec7cd6708704acc42cfe97109df30e23e03b35465a8259ce786d70 |
| line.go | 24074 | 38986412b6493c530c5da25cc648642bbef99c60a0966fe2f1be22f21a897697 |
| attr_string.go | 8097 | 096869810ede7bc173fe5edd48be5bf0f76c986d79f350bd99a0003e3f1aeb86 |
| tag_string.go | 4040 | f0463241c9058ddaff67de75a32957244393f5039851f3c88e79f0d3bdb43d6a |
| class_string.go | 1403 | bb27d3e0d2b4a00bbec5f5dd574ffbf247f3d6bb081d8a3d809cae59db3c8f39 |

All eleven oracle files were sha-verified against the box Go tree (backup
entry 31.59.138.83). Box /usr/local/go/src/debug/dwarf/ totals 5,843 lines
(non-test). Testdata (cycle.elf, typedef.elf, ranges.elf, line-gcc.elf,
etc.) was copied box-side for the mimic goldens only, not mirrored locally.

## Python model

dwarf_model.py (1835 lines, 1d78ca6b72fa26ad0a83c8233659ed8c7a2b5050c54369de335075181ba502f7):
**MODEL-ALL-OK, 35 checks, 0 failures** — buf/entry/unit/open/type/line
plus fixtures A (v4) and B (v5). Output dwarf_model.out (86 lines,
c0eba98641853ecd9194a9cfbcb27c6863c2b2eadc5aa1e12f124ee2ebb170c4).
Fixtures in wave2-oracle/debug_dwarf/fixtures/ (12 files): A_abbrev
(109 B, 50262051…), A_info (145 B, 6d9ac863…), A_line (67 B, 6d0ce8ee…),
A_ranges (64 B, 66ac4828…), A_str (0 B, e3b0c442…), B_abbrev (20 B,
2784253f…), B_info (46 B, a94215b7…), B_line (79 B, 12c7a2e0…), B_str
(7 B, 2be321e6…), B_str_offsets (4 B, df3f6198…), C_line (80 B,
8b79bff2…), C_line2 (78 B, 598f6ed4…).

## Go mimic

godwarf-mimic_test.go (348 lines, 1523c3bbee17c011d829af83b3bc94bd547cdb6c4456f7b1af5cfb1495d196bc):
**MIMIC-ALL-OK, 98 lines, PASS** (output godwarf-mimic.out 99 lines,
2693501a21f6cad4b2e47b014f006798392421c2477f9b9831310c4a08e02234).
Mimic tree on the box (/media/vdb/xiaohuoche-work/task170/wave2-oracle/debug_dwarf/mimic/):
oracle.go files + testdata cycle.elf/typedef.elf/ranges.elf/line-gcc.elf.
Model vs mimic cross-check (xcheck.py, 28 lines, 805bc558…):
**XCHECK-ALL-OK, 74 checks**. ELF goldens (24 lines): cycle.elf
entries=9 firstStruct=struct aaa, cuRanges=1, line rows 4; typedef.elf
entries=157 firstStruct=struct my_struct, cuRanges=1, lineRows=4;
ranges.elf entries=26 cuRanges=2 lineRows=11; line-gcc.elf entries=26
cuRanges=1 lineRows=12.

## v5 file-index probe (box, mimic2/)

Go's resetState sets fileIndex=1 even for DWARF 5 (0-based files), and v5
readHeader inserts NO dummy file entry — verified first-hand on the box
(fixtures/C_line + C_line2 + /tmp/v5probe*_test.go; box dir
/media/vdb/xiaohuoche-work/task170/wave2-oracle/debug_dwarf/mimic2/):
v5 table [main.c (idx 0), other.c (idx 1)], first row with no set_file
reports fileEntries[1] = "src/other.c"; set_file(0) → main.c,
set_file(1) → other.c, both immediate. The .sla mirrors Go exactly: no
v5 dummy, initial fileIndex 1.

## Tables generator

gen_dwarf_tables.py (255 lines, 7c2ee158f5cbe2c4092284bc14d9fe52585d5b3fb90f5eb03560b7ce4af15674)
→ dwarf_tables.sla (4,192 lines, 022c5000…): Attr 121, Tag 69, Class 20,
forms 45, ops 71, enc 18, lns 12, lne 4, lnct 5, lle 9, ut 6, rle 8; 388
consts total. Demo-blob generator gen_dwarf_demo.py (429dbe02…)
→ debug_dwarf_demo.sla blob part (412 lines, byte-identical to the live
file's first 412 lines); the 6 demo fns are hand-written after it.
