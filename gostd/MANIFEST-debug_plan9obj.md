# MANIFEST — debug/plan9obj (wave-2, splice 67)

Package: debug/plan9obj (CENSUS-170.md line 292, type 纯 Plan 9 目标解析；低优先级， prefix go_debug_plan9obj_*).
Base: splice66_pe.sla (182,433 lines, sha256 e42521614b5e3a572072e38bb153c1bb9890ffb1fb1d640c973ca5efe4d665a6).
Splice: splice67_plan9obj.sla, 184,108 lines, sha256 3eb48edda58f019d2606b80e2d891b7220bf0c711b65f7437a426b74860ce87d.
Fresh check (603232ac plugin): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice67_plan9obj.sla." Log check67_fresh.log (1 line, afe407215bff8ef49cb3735d0d77ede16c754a9e0577f7726444198ecbe600a2).
Installed control (0.1.8): rc=1, EXPECTED — known 1009 raw ("UseAfterMove: identifier `raw` was already consumed"). Log check67_installed.log (1 line, 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2, byte-identical to every previous batch).
Single-file check: rc=1, EXPECTED R1 seam — "Undefined call: go_errors_new_with_id". Log check67_single.log (1 line, 01e9dcbc97439ea9fcc5ba8f046d8082f4eff48ed8d040c8af89c922a52c6a1f, same sha as pe's single log). Reconciliation: `go_errors_new_with_id` IS defined in the base splice66 (line 94, `fn go_errors_new_with_id(msg: Vec<u8>, target_id: i64) -> *GosError`, verified by grep on the box 2026-11-30 ~06:0x); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/debug_plan9obj.sla | 1675 | d970241db3c9d9248e7aaba6d2aa98a486f83fa0da20ceb3d8472b233312a26b |
| wave2/debug_plan9obj_body.sla | 723 | a3a6b00124b1b3a5a2a4bccf9765cd435b941e924a85311c5c3e969be56042d6 |
| wave2/debug_plan9obj_demo.sla | 491 | 1f74a6e6470b302502188eb3b7f78ee5c7fd26f65923949dcbc2b1c743b65b89 |
| wave2/plan9obj_tables.sla | 461 | 07f3bbd222cfab67c87b13bf4c8eaaf178ceb7cdbc04ca52ad53bdf2017f9fb5 |
| wave2/build67_plan9obj.py | 74 | 663b699e7ded695c5c849572bb0ae75086234feb66ed733cfd637dcfe7314ad0 |
| wave2/run67_plan9obj.sh | 36 | ade3b1b3b96dafc4adf5ce0782631a68490eebb927dab4859007d50863b0722c |
| wave2/assemble67.py | 30 | 70a10374147837caf7ebe225c8a164812bc6f0880320bf22be35c4e68f2f352c |
| wave2/splice67_plan9obj.json | 21 | 358df672db7498e831f71c410fe118e8c812c0fe04c6d0aef95ebe7c40eccb88 |

Note: body 723 lines includes 11 generated __go_plan9obj_msg_*/__go_plan9obj_name_* fns
(inline Python generation); tables 461 lines is 25 builder fns + 21 generated
string/code fns; demo 491 lines includes 6 demos (109 checks total).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/debug/plan9obj/)

| file | bytes | sha256 |
|---|---|---|
| file.go | 7362 | 8812fee9b8334a09eba38098de1d89e674b77691d8c05c24886bea54bd9cebee |
| plan9obj.go | 863 | 25ea7130ee5f415504ddcc7c30285b0e5f9adcc673c91f6415a2b6acc520f107 |
| file_test.go | 1767 | 46a9817943ed5131070970ea4513808bf94712f014f3b149db4dd4d34bf43471 |

All three oracle files were sha-verified against the box Go tree (backup entry
31.59.138.83). Local copies in wave2-oracle/debug_plan9obj/.

## Python model

plan9obj_model.py (450 lines, cc6637b9d0c8672a44e187dbebb52c7d132a4284b3a294d9e7cad38dbb2fb17e):
**MODEL-ALL-OK, 223 keys, 0 failures** — full reference implementation
(NewFile in Go's order incl. magic whitelist, BE prog, 64-bit extended
entry, section table; Section.Data saferio shape; walksymtab line-for-line
incl. nnul carry and trailing <4 dropped; newTable incl. the swallowed
"bad filename code" error; Symbols/Section/Open admission) + fixture
builders + the two Go-tree goldens (386-plan9-exec 1063 syms,
amd64-plan9-exec 751 syms, matching file_test.go wants exactly).
Output expectations.json (04bf05e4fb6ecc3c91be2cc7565040d51c19e1dabc709a7b845626a9cd0a9832,
223 keys). Fixtures (wave2-oracle/debug_plan9obj/fixture_*.bin):

| fixture | bytes | sha256 |
|---|---|---|
| fixture_386exec.bin | 37232 | 358edbb144dbc9db767d1cfc08c27f38169d1ac2e34c7c0f1f49578bedfc28d8 |
| fixture_amd64exec.bin | 34279 | 1d4edda4d6c73a8600178bf52b3b16c0e7d3655b10aaa64fde4ba9f1ae949008 |
| fixture_arm.bin | 52 | 500fa75dc9e54892f021c9c2534c81eaf153b21cea9770c6818d043016bafb5e |
| fixture_badmagic.bin | 32 | 561c9f2cc0e720388ff4e57611e7bce3d0b3d5b44563b15486646372b0f4ffc9 |
| fixture_empty.bin | 0 | e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 |
| fixture_syms_amd64.bin | 149 | fb48e7a4b5b6b1e007d6576b81a2bf59eb60c9b5c9aa5d71eb3ffa782ce80e62 |
| fixture_syms_badcode.bin | 53 | 8d8c37b64d073112e5fd0779214008cca76c619a672f054e3f98274e741cc2f5 |
| fixture_syms_basic.bin | 113 | 98e84ed3c7b081780df4c198d779cdee141390358adfdbb1f2017c00d6dc5af9 |
| fixture_syms_empty.bin | 34 | 3dec901bf0afa8276269774ee49f5a7c873aa23759a506d8991250b46797d6b0 |
| fixture_syms_nodata.bin | 48 | 109bb99ce87225909127ad0c3027c3afccf16cedbd4c9e067cfe32d865c9242f |
| fixture_syms_trail.bin | 46 | 17c0388544309b8ab697025c131c95685e13fc8defa8da3df50bfdc344e848a7 |
| fixture_syms_trunc.bin | 38 | 308878e8ffd1bff6814adb46c215600d565a23028f4cebfa53e6d974e0826d0c |
| fixture_syms_zempty.bin | 49 | 0f361d6bfd433ac78457df41c959e05c3a581d615ce7391c4c9c1a5a803f1190 |
| fixture_syms_zodd.bin | 42 | 3c954817273d35dfc894451720021495d78060a394534378621c37ae829b1dcb |
| fixture_trunc20.bin | 20 | b7e9f58dbd5585092859817017782f03b6ce52a3cd19aabce9757d39891aca8c |
| fixture_trunc3.bin | 3 | cf7605ed1bc735f6c825554154627467e1cac9df54cee8699218ed434603c568 |
| fixture_trunc36.bin | 36 | ec27dfae8bb6fa8e05afd969a7357c6c880bbbd87610b300e20c028082b7fc39 |

The two golden fixtures are byte-identical to the box Go tree testdata
(386-plan9-exec 358edbb1…, amd64-plan9-exec 1d4edda4…, verified on the box
2026-11-30 ~06:0x).

## Go mimic

goplan9obj-mimic_test.go (206 lines, a2d7576831af6548d05e4894f2d2e81eae0e9325b58ae22c754d5589ee74ce9d):
**MIMIC-ALL-OK, go test PASS** on the box (output goplan9obj-mimic.json,
2b99244623b6e150d94d83c958e2921b71573407d840a964760a2c6fc32597ce, 16571 bytes).
Runs the real Go 1.27.2 debug/plan9obj (stdlib, no vendored copy) over the
same 17 fixtures + the box Go-tree testdata goldens (386-plan9-exec,
amd64-plan9-exec — both parse, err nil; 1063 / 751 syms). fmtErr maps
io.EOF → ["EOF"], io.ErrUnexpectedEOF → ["unexpected EOF"], *formatError
→ [900396, msg], ErrNoSymbols → [900397, msg], "cannot load symbol
section" → [900398, msg]. Model vs mimic cross-check (xcheck.py, 40 lines,
b44ba1b0ba3f5a5d5daf2de053f20e8bd9eeaf76384e1c5984378cd27d398fa5):
**XCHECK-ALL-OK, 222 keys** (skipped model-only: open.admission — Go's
Open needs a real file; the corpus has no file IO). Mimic lives on the box:
 /media/vdb/xiaohuoche-work/task170/wave2-oracle/debug_plan9obj/mimic/.

## Public API (13 go_debug_plan9obj_* fns; 100 fns, 13 structs, 10 consts total)

Parse/open: new_file, open (admission 900399), file_close. Lookup:
header, file_section, section_data. Symbols: symbols.
Demos (6): demo_new_file (25 checks), demo_amd64 (15), demo_errors (9),
demo_symbols (23), demo_badcode (10), demo_symtab_errors (27) — 109 checks total.

## Codes claimed (corpus-wide free checks 2026-11-30 ~06:0x CST)

Panics LIVE: none. Reserved: 77636–77639. Target ids LIVE: 900396
(all plan9obj format errors — bad magic / unexpected EOF; the message
carries Go's exact text), 900397 (ErrNoSymbols), 900398 ("cannot load
symbol section"), 900399 (Open no-file-IO admission error). Reserved:
900400. (Grep-collision-checked against the landed corpus + CENSUS-170.md
before assigning; the only hits were the pe report's forward reference.)

## Disclosed deviations (model/corpus vs Go)

1. **No marshal/write surface.** debug/plan9obj is read-only in Go (no
   Marshal methods). The Muse 23243 executed-round-trip rule has nothing
   to round-trip here; executed coverage is model + mimic + XCHECK.
   Stated explicitly, not omitted.
2. **Section embeds no seekable reader.** Go's Section embeds
   io.ReaderAt; the corpus returns the same bytes from Data without a
   seek position, and Section.Open is not ported (no seekable reader
   surface in the corpus).
3. **FileHeader.Magic is i64, Bss is u64.** Go's are uint32; the corpus
   stores Magic as i64 and Bss as u64 — same values, same comparisons.
4. **fname is a Vec of pairs, not a map.** Go's newTable uses
   map[uint16]string; the corpus uses a Vec<GosPlan9objFnameEnt> with
   linear lookup — same observable content (the corpus has no map type).
5. **The swallowed "bad filename code" error is modeled, not reproduced
   as an error.** Go's newTable constructs &formatError{-1, "bad
   filename code", eltIdx} but walksymtab ignores the callback's return
   value, so the error never surfaces and the z symbol keeps the partial
   name. The corpus implements the OBSERVABLE behavior (stop at the
   first unresolvable code, keep the prefix, no error) — verified
   first-hand against real Go 1.27.2 on the box (see the WAVE2 report).
6. **Go's `%#x` of -1 is "-0x1".** Only reachable for the swallowed
   badcode error, which never surfaces; the corpus formats only
   non-negative offsets ("0x%x").
7. **zodd fixture shape.** The model fixture for the unterminated-z
   case is a single z record (value 5, name bytes 00 01 02); the error
   offset is len(symtab) = 8, exactly as Go reports it.
