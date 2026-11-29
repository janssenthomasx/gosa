# MANIFEST — debug/pe (wave-2, splice 66)

Package: debug/pe (CENSUS-170.md line 291, type PE/COFF 文件解析；中优先级， prefix go_debug_pe_*).
Base: splice65_macho.sla (164,784 lines, sha256 9d9f749bcfac586ead4abe8c4b9a376c14b12a300d38a6db875ec8d350eade1f).
Splice: splice66_pe.sla, 182,433 lines, sha256 e42521614b5e3a572072e38bb153c1bb9890ffb1fb1d640c973ca5efe4d665a6.
Fresh check (603232ac plugin): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice66_pe.sla." Log check66_fresh.log (1 line, eeae702da05e2a38be84582c626538e20817d27df3b23cd7d3543853aa979f4f).
Installed control (0.1.8): rc=1, EXPECTED — known 1009 raw ("UseAfterMove: identifier `raw` was already consumed"). Log check66_installed.log (1 line, 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2, byte-identical to every previous batch).
Single-file check: rc=1, EXPECTED R1 seam — "Undefined call: go_errors_new_with_id". Log check66_single.log (1 line, 01e9dcbc97439ea9fcc5ba8f046d8082f4eff48ed8d040c8af89c922a52c6a1f). Reconciliation: `go_errors_new_with_id` IS defined in the base splice65 (line 94, `fn go_errors_new_with_id(msg: Vec<u8>, target_id: i64) -> *GosError`); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/debug_pe.sla | 17649 | 73f3239f8af959956b7368a27fa31a8734ab17b15e12c8afc0195abbb8d900d7 |
| wave2/debug_pe_body.sla | 2741 | 58ade86f76b0e6b2fd9bbe0ac82fa315a1c03424cb967832e177a64379975d9a |
| wave2/debug_pe_demo.sla | 1055 | 857af62759e5e8ba7df90d6395a56674c9fc2c8500df1317666b243240e183d1 |
| wave2/pe_tables.sla | 13853 | 4ccc3a6db637d4de7bf9e622ab172015e0a205acf3361250d99544eaf43d7c08 |
| wave2/build66_pe.py | 81 | 8e50346c6173d870b7ca17e3ae2b994f3e8d3000d9ed9109b6bb1c4158e2aa52 |
| wave2/run66_pe.sh | 36 | c2bb474ee5f084e93aaef3b7910b686f4fece47233600db50c4cb9e3137ebf4c |
| wave2/assemble66.py | 29 | 4d6b86f49fe417dd70e0c0e65b3ebbd50a2e86482387c470b69b79a79b40bf28 |
| wave2/splice66_pe.json | 21 | 6f4db88ae9d2559bbf7853b3298fd022891ad22223aae437a145407562adbc0c |

Note: body 2741 lines includes 50 generated __go_pe_msg_* fns
(gen_pe_msgs.py); demo 1055 lines includes 13 generated
__go_pe_demo_exp_* fns (gen_pe_demo_msgs.py); tables 13853 lines is
14 fixture fns (13,643 fixture bytes) + 10 demo string fns
(gen_pe_tables.py).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/debug/pe/)

| file | bytes | sha256 |
|---|---|---|
| file.go | 18140 | 49dbd73d9e2bd92a3971c6f30c6e2cadc96d6f90e50ddde7e32c9fd82cbffb1c |
| pe.go | 6795 | cfe1a79d0d36c9620c5bb27a2d7479e7e81d159bd9603cb4715544b9a49857a4 |
| section.go | 3547 | 05e2729db4dbd315401cad4743bc84335d5b38f2705fd046b7bb13bc930b7f13 |
| string.go | 1833 | 5baa42f702af7fde06018a209d13f96db4aa222fd5c324b2f8b551d1e0e71113 |
| symbol.go | 6874 | d5c9bee67fe34addfeae0343ad7c66d3096239abf1b2856e3ac9b9240828802c |

All five oracle files were sha-verified against the box Go tree (backup entry
31.59.138.83). Local copies in wave2-oracle/debug_pe/.

## Python model

pe_model.py (780 lines, 7f11cc58adffcdaf47b6c43e9e7736a2f38edd8981041d70f68ac7a939ff97aa):
**MODEL-ALL-OK, 180 checks, 0 failures** — full reference implementation
(NewFile in Go's order incl. DOS/sig/FileHeader/machine, string table,
COFF symbols + removeAuxSymbols, optional header PE32/PE32+ + data
directories, section headers + fullName, relocs, section data, string
table lookups, aux format 5, ImportedSymbols incl. the 32-bit 5-byte
thunk quirk and pe64 uint32(va) truncation, DWARF section inventory)
+ fixture builders.
Output expectations.json (01297bfe879ba1c014eb10bfd5996aed07e8b8b1f7d59eec853c25478dab5da4,
180 keys). Fixtures (wave2-oracle/debug_pe/fixture_*.bin):

| fixture | bytes | sha256 |
|---|---|---|
| fixture_pe64.bin | 2279 | 6badfa9fd6374a500ed00e4aa1826bdd5235da8410fd3ddd8439ec2d29fc2fd3 |
| fixture_pe32.bin | 1024 | ecf8b117884264c3320cdb45023fb7dc3359b7a5181c331ee22226c613536b40 |
| fixture_badsig.bin | 1024 | baf4f35d94b41393de74f85c74f3bb04dc9c916d91046f5ead5e6f4932f4a176 |
| fixture_badmachine.bin | 1024 | d703aaa45c861aef63de23d4c4c20c5ae08a396427e3c5b300c5a622f845d59a |
| fixture_trunc.bin | 100 | 8edb4934b998a8f4863b6e563b4e12c5350027b6b5d4cffaf09b9dab33596a70 |
| fixture_nomz.bin | 1024 | ac98b273c48db827dbd97de7691f12969c3046894fa11d7add6f0b3925807b6c |
| fixture_opt0.bin | 1024 | 4713f10681782ba9ac17dd6571839f89bc9aa0d37c3ec4ec87f1dbf8e0eeb6c0 |
| fixture_ddmis.bin | 1024 | ab0c3cdddc0b85a2a2c5257513966ad616495948185293867a09c44c4d5d5e6f |
| fixture_empty.bin | 0 | e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 |
| fixture_secover.bin | 1024 | dd426086a3465cf24de7edc2e7f3a8a299e9a2c000d154597ff382e70457a222 |
| fixture_nobits.bin | 1024 | b45189da6a78d5ce72c56ba72c873d2e97b30067ad09990a7378b0514274207c |
| fixture_badname.bin | 1024 | 012d2788f7204be2f1a2518e342a36a3cd7aaf28de781b34d9d090ffcb9a1539 |
| fixture_strtrunc.bin | 1024 | e27aef1134e43e32bbf5b5c6c6a52d3f86fbdde576bf13c7ff51296056e1c885 |
| fixture_symtrunc.bin | 1024 | 8d063f043526efd15361d2be37c289513f4d5fdbf7db4c829f9c9cf33b465e43 |

## Go mimic

gope-mimic_test.go (235 lines, d86d2fe96c27545c070c0fa419cd4f3c92b24490ad28c40b0c4973b5faa40bca):
**MIMIC-ALL-OK, go test PASS** on the box (output gope-mimic.json,
8dbf1e6760966aa5a8e9a895d22f2acf6b09ec3de24550571a2651dbb2ab5795).
Runs the real Go 1.27.2 debug/pe (stdlib, no vendored copy) over the
same fixtures + the box Go-tree testdata goldens (gcc-386-mingw-exec,
gcc-386-mingw-no-symbols-exec, gcc-386-mingw-obj, gcc-amd64-mingw-exec,
gcc-amd64-mingw-obj, llvm-mingw-20211002-msvcrt-x86_64-crt2,
vmlinuz-4.15.0-47-generic — all 7 parse, err nil). Model vs mimic
cross-check (xcheck.py, 40 lines, fabf108fa0a3af57ed87b754c21114903429d0ca615252d117241d506c748cbc):
**XCHECK-ALL-OK, 175 keys**. Mimic lives on the box:
 /media/vdb/xiaohuoche-work/task170/wave2-oracle/debug_pe/mimic/.

## Tables + demo generators

gen_pe_tables.py (75 lines) → pe_tables.sla (13,853 lines, 4ccc3a6d…):
14 fixture fns (byte-exact fixture binaries) + 10 demo string fns (24 fns).
gen_pe_msgs.py (88 lines) → 50 __go_pe_msg_* fns in debug_pe_body.sla.
gen_pe_demo_msgs.py (50 lines) → 13 __go_pe_demo_exp_* fns in
debug_pe_demo.sla.

## Public API (18 go_debug_pe_* fns; 151 fns, 26 structs, 41 consts total)

Parse/open: new_file, open (admission), file_close. Lookup: file_section,
section_data, section_open. Symbols: string_table_string,
coff_symbol_full_name, coff_symbol_read_section_def_aux. Imports:
file_imported_symbols, file_imported_libraries. DWARF: file_dwarf.
Demos (6): demo_new_file (33 checks), demo_errors (20), demo_lookup_data
(16), demo_symbols (25), demo_imports (12), demo_dwarf (6).

## Codes claimed (corpus-wide free checks 2026-11-30 ~04:2x CST)

Panics LIVE: none. Reserved: 77632–77635. Target ids LIVE: 900390
(all PE parse/format failures; the message carries Go's exact text),
900001 (strconv.Atoi, via the landed go_strconv_atoi — section fullName),
900391 (Open/OpenFat no-file-IO admission error). Reserved: 900392–900395.

## Disclosed deviations (model/corpus vs Go)

1. **No marshal/write surface.** debug/pe is read-only in Go (no
   Marshal methods). The Muse 23243 executed-round-trip rule has nothing
   to round-trip here; executed coverage is model + mimic. Stated
   explicitly, not omitted.
2. **OptionalHeader is one unified struct.** Go has two types
   (OptionalHeader32/64); the corpus uses one GosPeOptionalHeader with
   is64 + a dirs vec (Go keeps a fixed [16]DataDirectory array; the
   corpus keeps exactly nrva entries — same observable content).
3. **Section embeds no seekable reader.** Go's Section embeds
   io.ReaderAt; the corpus returns the same bytes from Data/Open
   without a seek position.
4. **COFFSymbol.Name is a Vec<u8>.** Go's is [8]uint8; the corpus
   stores the raw 8 name bytes (same content, same FullName rules).
5. **SliceCap "too many symbols" check omitted.** Go's bound
   (2^63-1)/18 can never fire for u32 NumberOfSymbols; the check is
   unobservable and is omitted (documented in the body).
6. **DWARF section-data error guard.** Go's sectionData swallows a
   Data() error when the section is empty (len(b) < Size is false for
   Size 0); the corpus mirrors the guard exactly.
7. **ImportedSymbols u64 wrap vs Go uint32 wrap.** The pe64 name
   lookup truncates va to uint32 in Go; the corpus masks to 32 bits
   then subtracts in u64 (wraps mod 2^64 instead of 2^32). Both land
   out of range (empty name) whenever they differ; identical on every
   fixture and golden. Same for the 32-bit path.
8. **Fixture DWARF is a minimal valid unit.** The pe64 fixture's
   .debug_info/.debug_abbrev hold one DWARF4 unit (abbrev code 1,
   DW_TAG_compile_unit, producer "pe") sized exactly — trailing zero
   padding would be parsed by Go's dwarf.New as further bogus units
   ("underflow"), so the section sizes are exact (15 / 8 bytes).
