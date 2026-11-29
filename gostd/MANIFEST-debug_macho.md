# MANIFEST — debug/macho (wave-2, splice 65)

Package: debug/macho (CENSUS-170.md line 290, type Mach-O 文件解析；低优先级， prefix go_debug_macho_*).
Base: splice64_gosym.sla (158,239 lines, sha256 25c2b9104e513c4b645b25c937ed949165a723cd11dcd8d7710dcb7c62db6c68).
Splice: splice65_macho.sla, 164,784 lines, sha256 9d9f749bcfac586ead4abe8c4b9a376c14b12a300d38a6db875ec8d350eade1f.
Fresh check (603232ac plugin): rc=0 PASS — "Successfully parsed and verified syntax and types of splice65_macho.sla."
Installed control (0.1.8): rc=1, known `raw` UseAfterMove (log sha 46bfe001…, byte-identical to all previous batches).
Single-file check: rc=1, Undefined call __go_b_append (R1 seam — helper lives in landed bytes/bufio).

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/debug_macho.sla | 6545 | e1274c0f788f19f022bc317589e0d4555cf5926a226e648150f87c149122f4b2 |
| wave2/debug_macho_body.sla | 2776 | 3f8e1f6afdfa0a76f7f1fc68a25d247fbadbec7a941868ec7da8b061198570e1 |
| wave2/debug_macho_demo.sla | 807 | e454509c6cc658e8748e11ef03f7bdc246c8a38d0d18276bfc563e221d18d00c |
| wave2/macho_tables.sla | 2962 | 56c60517c1fc5a5e174f1fa3e5f25e22de2079fac4ade8e0979b3fc52c0b7513 |
| wave2/build65_macho.py | 74 | 64dab0ad709a79455807983ee45c0c71136d64ab6830be1ba7788b4a6e29527c |
| wave2/run65_macho.sh | 36 | efc9f833bec59ce1adbd1cf44ef64a9d176c85d100d33012172bf50d71d69f3e |
| wave2/assemble65.py | 29 | ae47241eb6ecb6faf7390a2b4bd95f783863061ded9626048846804ee70599cb |
| wave2/splice65_macho.json | 21 | 9d7f4636995d829af2ebee7c4481a220c083d4b00a56e3de99892a2465fc99d4 |
| wave2/check65_fresh.log | 1 | 1b92fe402e75d88db6bdb82d0bde061b8dadb7ccc0be5b528910b335f0aa3c9e |
| wave2/check65_installed.log | 1 | 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2 |
| wave2/check65_single.log | 1 | be06bdc109890ca6295241549c6557a64e829ed8490244d967a451ed35d96d5b |

Note: the installed log 46bfe001… is byte-identical to every previous batch's
installed log (the known `raw` UseAfterMove). The single-file log
be06bdc1… is byte-identical to dwarf's, elf's and gosym's (same one-line R1 seam:
"Undefined call: __go_b_append" — the helper lives in landed bytes/bufio,
not in the macho file alone).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/debug/macho/)

| file | bytes | sha256 |
|---|---|---|
| fat.go | 4213 | 82c3f7fb98c640d30eb486fe2a4fe873d21fe0d0532e8b39a6edd690476e8831 |
| file.go | 19075 | c732a31c803fb5cf99d11ca27addb7263059e3e33a3858d4ea303a8fc146b649 |
| macho.go | 7741 | 4a3e0f92444766c0a1269e9bd0e6fc5d7e483a686d28fe108c071dc02e841ac1 |
| reloctype.go | 2502 | fe0dc33fab11d6275fc07322566f37dda9b4ef4655cda57b8fcdd77705ae1948 |
| reloctype_string.go | 4417 | 98477c433c9f697de6b8d579deb167bdd1dfb93ea9d32a7736f2f0a05b7924f4 |

All five oracle files were sha-verified against the box Go tree (backup entry
31.59.138.83). Local copies in wave2-oracle/debug_macho/.

## Python model

macho_model.py (805 lines, 228240148efb541bc54dea82e1ff788ea3e3d8c5dda125f8b25ac83018bf3b17):
**MODEL-ALL-OK, 107 checks, 0 failures** — full reference implementation
(NewFile/NewFatFile incl. load-command loop, symtab/dysymtab parse, reloc
decode LE/BE/scattered, segment/section data, DWARF suffix + sectionData,
ImportedSymbols/Libraries, string fns) + fixture builders.
Output expectations.json (06944491d32f52437d8a7423bdd4a9a34adddac73f4cb4b1aab67b6f217902ed,
107 keys). Fixtures (wave2-oracle/debug_macho/fixture_*.bin):

| fixture | bytes | sha256 |
|---|---|---|
| fixture_thin64.bin | 4992 | 5bfb8d81c75e85fa6c32ebd4f1b6317e1a6e80ced120cc69e28cd14e3b916947 |
| fixture_thin32.bin | 4112 | a61a12c6835a0d5f271f9da089f3806486ef1222dbcc36b4480243e166fff078 |
| fixture_be32.bin | 4616 | fd1733fac3e4fce86eb989402e419f1c41ad94fa3a0d52e96003c8a5a8f5c9cc |
| fixture_fat.bin | 9152 | dfa02971b09dee741adb51bdd24c22be7512bb12d2fc517db9e8aa2978d450de |
| fixture_nodysym.bin | 4992 | e978658bbbd0b07507679597adeaab7d1e8e51f5d2e8d235c4e4255dab485abe |
| fixture_dysfirst.bin | 4992 | 8c37e28938eff6ce88254a082533d8a75c42814924abb8056459a136516172b0 |
| fixture_rpathbad.bin | 4992 | c7d813f1178b9911db35394adc66fd50cc4d9aac18216d7806230871372b134a |
| fixture_badmagic.bin | 32 | baf3244892dd2bde05e42420386d4bd261f2af5652ffda0a347b3eaa3f004e9c |
| fixture_trunc.bin | 3 | 97718180b0472af1614d68bc0b9ac9630fa4041aa42fea0a3279f0cae28702e2 |
| fixture_thread.bin | 60 | 34e2b30b67590953849991242646bf80629c07db3294a001aeca7776e968a40d |

## Go mimic

gomacho-mimic_test.go (442 lines, 9f4d3850db79960f0f40e4bc9be66d7237cb32f28440dd13f5c165d5c81b248c):
**MIMIC-ALL-OK, go test PASS** on the box (output gomacho-mimic.json,
ea90da57beed35a623927ae60b9304766beff3e8662302790102d789c91b9cea).
Runs the real Go 1.27.2 debug/macho (stdlib, no vendored copy) over the
same fixtures + the box Go-tree testdata goldens
(gcc-amd64-darwin-exec, fat-gcc-386-amd64-darwin-exec,
gcc-amd64-darwin-exec-debug). Model vs mimic cross-check (xcheck.py,
70 lines, 843a67cafc2fb96e6146eb87d5fee6a3547d5cd4ce1ec0b60fc8b644bf4097f0):
**XCHECK-ALL-OK, 98 keys**. Mimic lives on the box:
 /media/vdb/xiaohuoche-work/task170/wave2-oracle/debug_macho/mimic/.

## Tables + demo generators

gen_macho_tables.py (162 lines, 8b5971c4882980a43aff6baac7254c9c1cfa65c3ef07e2745b605248493170fe)
→ macho_tables.sla (2,962 lines, 56c60517…): 4 fixture fns (byte-exact
fixture binaries) + 10 demo string fns + 14 public string fns (28 fns).
gen_macho_demo.py (559 lines, c97efc317e82f2b0c0e352132db882e48de552fafd606a932240cbe3b8e0c3e4)
→ debug_macho_demo.sla (807 lines, e454509c…): 6 demos (24/31/21/19/19/18
checks) + 3 helper fns (9 fns).

## Public API (38 go_debug_macho_* fns; 156 fns, 45 structs, 61 consts total)

Parse/open: new_file, open (admission), new_fat_file, open_fat (admission),
file_close, fat_file_close. Lookup: file_segment, file_section,
segment_data, segment_open, section_data, section_open, file_dwarf,
file_imported_symbols, file_imported_libraries, file_load, load_raw,
load_kind. Demos (6): demo_new_file, demo_lookup_data, demo_symtab,
demo_fat_be32, demo_strings, demo_errors. Strings (14): type_string,
type_go_string, cpu_string, cpu_go_string, load_cmd_string,
load_cmd_go_string, reloc_type_generic_string,
reloc_type_generic_go_string, reloc_type_x86_64_string,
reloc_type_x86_64_go_string, reloc_type_arm_string,
reloc_type_arm_go_string, reloc_type_arm64_string,
reloc_type_arm64_go_string.

## Codes claimed (corpus-wide free checks 2026-11-30 ~03:2x CST)

Panics LIVE: none. Reserved: 77628–77631. Target ids LIVE: 900383
(FormatError — all parse/format failures), 900384 (ErrNotFat — Go's
*FormatError sentinel, stamped a distinct id so errors.Is-style checks
can distinguish it), 900385 (Open/OpenFat no-file-IO admission error).
Reserved: 900386–900389.

## Disclosed deviations (model/corpus vs Go)

1. **No marshal/write surface.** debug/macho is read-only in Go (no
   Marshal methods). The Muse 23243 executed-round-trip rule has nothing
   to round-trip here; executed coverage is model + mimic. Stated
   explicitly, not omitted.
2. **read_at partial → UnexpectedEOF vs Go EOF.** Go's saferio.ReadDataAt
   returns EOF on short reads; the model/corpus read_at returns
   UnexpectedEOF when part was read (EOF only when off >= len). Applies
   to dat/symdat/strtab/indirect/relocs/segment-section data. No fixture
   distinguishes the two; the corpus matches Go on every fixture.
3. **Reloc.Extern spelled `external`.** Go names the field Extern; the
   corpus spells it `external` because `extern` is a reserved word in
   the dialect (like `pub` and `dyn`). New writer rule from this batch.
4. **ErrNotFat distinct id (900384).** Go's ErrNotFat is a *FormatError
   sentinel; the corpus stamps a distinct target id for it (see Codes).
5. **Thread commands stay LoadBytes (kind 0), NOT parsed (kind 6).**
   Go's NewFile has NO Thread case — thread commands fall to `default`
   → LoadBytes. The model initially invented kind 6 + a "threads" list;
   both were removed after reading Go file.go. GosMachoThread is kept as
   a public type only; GosMachoFile has NO threads field. Mimic confirms
   Go gives `macho.LoadBytes` (value, not pointer).
6. **Header-size edge (untested).** A 64-bit header needs 32 bytes;
   the model checks hdrsize = 32 if magic == MAGIC64 else 28. No
   fixture covers a 28–31 byte 64-bit file.
7. **"Too many load commands" / "too many images" guards omitted.**
   Go's SliceCap thresholds (576460752303423487) are unreachable for
   u32 Ncmd/Narch; the model omits them.
