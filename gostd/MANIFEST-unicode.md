# MANIFEST — unicode (wave-2, splice 77)

Package: unicode (CENSUS-170.md, tsgo-closure queue 6 fourth package,
LAST writable package of the closure — after this lands, the writable
queue is empty; the other 14 unlanded direct imports are base gaps).
Prefix go_unicode_*. Depends on the landed strings/errors helpers in
the base splice (go_bytes_equal, go_errors_*).
Base: splice76_net_url.gsa (225,923 lines, sha256 8c3d9a1e92c2ae323a76c61c2828186881dab97fa782d7fb59ecdaf5a603c95d).
Splice: splice77_unicode.gsa, 233,457 lines, sha256 150a4292d6f661ece72eae1b38af1e1be9974eb938f19f583447c3a3e509bae8.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice77_unicode.gsa." Log check77_fresh.log (2 lines, abb7eeb41340697247c110189fb5695f47b12bad2e194913af9565764c164630). Run started 22:59, finished 23:08 (~10 min for the 233k-line splice).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED — "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check77_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1). Reason: the stale 0.1.8 predates the .gsa frontend registration (landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the old binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Type Check Error: failed to verify types: Undefined call: go_bytes_equal (error.UndefinedVariable)". Log check77_single.log (3 lines, 18e58e5e4f0efcdb15e10f955c651cc2e510c4de75c240d14029dfe4e2d1c8f7). Reconciliation: `go_bytes_equal(a: Vec<u8>, b: Vec<u8>) -> bool` IS defined in the splice77 base (line 8008, verified by grep on the box 2026-11-30; 339 uses in the splice); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/unicode_body.gsa | 6571 | f1a0e12a6c3205c8aa7f579ebae777289e76c77ca965db06e66dc79e498c9c7f |
| wave2/unicode_demo.gsa | 963 | fb5ed548887b7a2745af03fde0655470415e4b9e0aedf39e41782958aa54a57c |
| wave2/unicode.gsa | 7534 | 5bb78de8e233be82330270555f78c473b2d7f23b2ab989bae0140f6b8fecc0c2 |
| wave2/assemble77.py | 20 | 031314b396d5180955d28032504dbb7e5c7ba51fbdb7f6f7f2265786eb24fb29 |
| wave2/build77_unicode.py | 76 | 4885ecc1af6d3d705a44a90b8a84d51bdb6ca7dd4cdb49046b6ce1eb6ce8bfbc |
| wave2/run77_unicode.sh | 41 | b545cf243818f0938bd49e7648da52e38622bcd32001d43ee6f95b1cdb4eed62 |
| wave2/splice77_unicode.json | 21 | 1e54b70d9b077496b8c3766aa7aaa0bf5f3a9acea164395313d91fed81c783ef |

Note: unicode.gsa is the concatenation of body (6571) + demo (963) = 7534.
Assembled file reproduced locally byte-identical to the box build
(same sha 5bb78de8...). The splice77 was built on the box from base
splice76 (225,923 lines, 8c3d9a1e...) + unicode.gsa (7534 lines,
5bb78de8...); the json records transforms imports_dropped 0,
extern_dropped 0, ptr_rewritten 0 (no new imports, no externs, no bare
`ptr` locals in this package).

## Counts

- 43 public fns go_unicode_* (Is, IsUpper, IsLower, IsTitle, IsLetter,
  IsDigit, IsSpace, IsPrint, IsGraphic, IsControl, IsMark, IsNumber,
  IsPunct, IsSymbol, In, IsOneOf, To, ToUpper, ToLower, ToTitle,
  SimpleFold, Categories, Scripts, Properties, CategoryAliases,
  FoldCategory, FoldScript, GraphicRanges, PrintRanges,
  CategoriesGet, ScriptsGet, PropertiesGet, CategoryAliasesGet,
  FoldCategoryGet, FoldScriptGet, TableInfo, Version,
  TurkishCaseToUpper, TurkishCaseToLower, TurkishCaseToTitle,
  AzeriCaseToUpper, AzeriCaseToLower, AzeriCaseToTitle).
- 278 internal helpers __go_unicode_* in the body: 259 table
  constructors __go_unicode_rt_* (one per Go RangeTable var) + 19
  (r16/r32/case_range/fold_pair constructors, empty_table, clone_table,
  properties, ascii_fold, case_orbit, case_ranges, turkish_case,
  azeri_case, is16, is32, is_excluding_latin, lookup_case_range,
  convert_case, to_internal, special_to).
- 6 demo fns go_unicode_demo_* + 1 demo_fail helper + 26 demo lit
  helpers; 354 unicode fns total in splice77 (43 public + 278 internal
  + 6 demo + 1 demo_fail + 26 lit, verified by grep).
- 13 structs (GosUnicodeRange16, GosUnicodeRange32,
  GosUnicodeRangeTable, GosUnicodeCaseRange, GosUnicodeFoldPair,
  GosUnicodeNameTable, GosUnicodeAliasPair, GosUnicodeTableInfo,
  GosUnicodeCaseRangeResult, GosUnicodeToResult,
  GosUnicodeCategoryResult, GosUnicodeAliasResult,
  GosUnicodeDemoResult); 9 consts (MAX_RUNE 1114111,
  REPLACEMENT_CHAR 65533, MAX_ASCII 127, MAX_LATIN1 255, UPPER_CASE 0,
  LOWER_CASE 1, TITLE_CASE 2, MAX_CASE 3, UPPER_LOWER 1114112).
- Demos 6, **247 checks**: predicates 48, case 40, fold_special 35,
  tables_maps 55, table_info_version_alias 53, composition 16. Fail
  sites 248 (247 checks + 1 definition). Demo inputs are the model
  outputs (first-principles Python, XCHECK 0 mismatches vs real Go
  1.27.2) — see below; demo 4/5 expected values come from the model
  output rows, demos 1/2/3/6 call the model functions directly.

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/unicode/)

| file | lines | sha256 |
|---|---|---|
| letter.go | 388 | b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe |
| graphic.go | 146 | 46a43107a87c88cf17a05a557e00dbf6b0f4bb53ebcd7d3035e02f1e67c428be |
| digit.go | 13 | dfb14dbbcb918a6c7ee9be15293327d022f9d64a4c1a90f9c8049b682e799761 |
| tables.go | 10249 | ac0e5d5d1b58ed4b02d7cb4a0085bdefbdb4f7aae6fadddbc9477f8463da8bd8 |
| casetables.go | 20 | b70c5009086ffaef3d8191924481b9b2a39108afb42d9f2b979ecf670c77670c |
| letter_test.go | 670 | bea1ce251a42d3a9e798d99f0724c203e049784872c04798830bb72419fe3a5d |
| graphic_test.go | 122 | 2fdcc62306ab3ab14426f557565d2812b476c433e523524e14c585e0004f1765 |
| digit_test.go | 126 | 99ab5483340c24eaefd238b6d8b371d7ce960e81be635ca76e5f51c28357717d |
| example_test.go | 256 | b4a8757ace262ea3a59f56b2a285436daca31f6cd9f44f3ae7b176584eabf667 |
| script_test.go | 139 | 05fff5b3b38bf6fd5d457451dd8eb3ca43fe9a91d64c1b490b3479933ae71f88 |

There is no separate unicode.go — the package IS these files. The
oracle copies live in wave2-oracle/unicode/ (local + box, sha-verified
identical). Table parser parse_tables_unicode.py (209 lines,
5042864e...) + tables_unicode.json (764f9fa7...): **259 RangeTable
vars** (250 `_X` + 9 fold tables), **r16 total 4,209 + r32 total 3,026
= 7,235 triples** (anchored-grep confirmed 7,235), **336 CaseRanges**,
**94 caseOrbit pairs**, **256 properties bytes**, **128 asciiFold**,
**4 TurkishCase entries** (AzeriCase == TurkishCase in Go), version
"17.0.0". Maps: categories 38, scripts 174, properties 39,
fold_category 6, fold_script 3, category_aliases 42. Aliases (var
blocks): 262. Parser asserts: all map values + aliases resolve;
sorted/non-overlapping invariant OK. Spot-verified: _Lu R16 head
[[65,90,1],[192,214,1],[216,222,1],[256,310,2]], latin_offset 3, 110
R16 + 42 R32; the odd `{0xa7f5, 0xff21, 22316}` stride range is
genuinely in Go's source (verified by grep). properties[65..90] = 160
(pp|pLu); ascii_fold[65..90] = 97..122; caseOrbit head
[[75,107],[83,115],[107,8490],[115,383]].

## Python model + mimic + XCHECK

- gen_cases_unicode.py (159 lines, eb2b5261...) +
  cases_math_unicode.json (b33304e2..., 2,551,974 bytes): **35,464
  cases**. Op breakdown: is_table 27,739; pred 2,853; case 2,853;
  fold_cycle 980; special 336; map_get 325; table_info 259; in 72;
  alias 46; version 1. Rune sets: exhaustive 0..0x2FF; CaseRange
  boundaries; caseOrbit endpoints; 1,500 fixed-seed LCG samples over
  the full range; edges (surrogates, 0xFFFD–0x10000, 0x10FFFF,
  0x110000, negatives -1/-2/-100). is_table covers every range edge
  of every table (lo/hi/lo-1/hi+1 + stride probes; 1,962 stride>1
  ranges). map_get covers every key + unknown keys. special covers
  Turkish/Azeri × cases 0/1/2 × 56 runes.
- model_unicode.py (366 lines, cc3d87fd...) + model_out.json
  (9ef08c89...): **MODEL-ALL-OK, 35,464 cases, 100,117 values**.
  Exact transliteration of Go's letter.go/graphic.go/digit.go
  (is16/is32 with linearMax=18 branch, Is/isExcludingLatin with
  int32-domain uint32 equivalence, lookupCaseRange binary search,
  convertCase UpperLower bit-clear via arithmetic
  `(r-Lo)-((r-Lo)%2)+(case%2)`, to/SimpleFold with asciiFold +
  caseOrbit + CaseRanges fallback, SpecialCase fallback rule).
- mimic_unicode.go (188 lines, b2cdb0fc...) + mimic_out.json
  (b764406e...): **MIMIC-ALL-OK, 35,464 cases** (real Go 1.27.2 on
  the box; ops mirror the model exactly, incl.
  unicode.Categories/Scripts/Properties/FoldCategory/FoldScript/
  CategoryAliases, GraphicRanges/PrintRanges,
  TurkishCase/AzeriCase).
- xcheck_unicode.py (32 lines, c5e19b13...): **XCHECK-ALL-OK,
  35,464 cases, 0 mismatches**.
- Determinism verified first-hand: model re-run reproduces
  model_out.json byte-identically (9ef08c89...); mimic re-run on the
  box reproduces mimic_out.json byte-identically (b764406e...).
- Spot checks (model == Go): pred A (letter/print/graphic/upper);
  pred 0x20 (space/print/graphic, in_print False); case 0x41 →
  [65,97,65,65,97,65,65533,65533,97]; case 0x130 → ToLower 105,
  SimpleFold 304; case 0x212A (Kelvin) → SimpleFold 75; fold_cycle
  0x212A → [8490,75,107]; Turkish lower I → 305, Turkish upper i →
  304.
- Transfer note: the 2.5 MB cases file needed chunked transfer to
  the box (11 × 250 KB parts, per-part sha verified, concatenated
  on the box — the single-shot transfer flapped twice on the VPS2
  proxy). Final box copy sha-verified identical (b33304e2...).

## Panics / target ids

- Panics: NONE live (reserved from 77648). unicode has no Go panic
  surface reachable from the ported API (table lookups return
  false/not-found, never panic).
- Target ids: NONE live. unicode has no error returns — To() with an
  invalid case returns ReplacementChar (65533), not an error, exactly
  like Go. 900429 stays unassigned. Next target id: 900451. Next
  panics: still from 77648.
- 23243: N/A — unicode has no marshal surface (no
  MarshalBinary/UnmarshalBinary/Text in Go's unicode package). No
  executed round-trip test applies; the demos are the executed
  coverage (247 checks against XCHECK-verified expected values).

## Deviations from Go (all deliberate, corpus-side)

- Maps (Categories/Scripts/Properties/FoldCategory/FoldScript/
  CategoryAliases) are ordered association lists (Vec of name/table
  or name/name pairs), not Go maps: the splice HashMap
  key-enumeration surface is flagged UNCONFIRMED, so no HashMap is
  used; lookup is a linear scan with go_bytes_equal, exactly like
  Values in net/url. Map iteration order is the Go source order
  (insertion order of the parsed tables), which is deterministic.
- Range tables are passed by borrow (&GosUnicodeRangeTable) instead
  of Go pointers; table constructors return fresh tables by value.
- isExcludingLatin is implemented with an offset parameter on is16
  (search starts at latin_offset) instead of sub-slicing r16 — same
  search, no slice type exists in SLA.
- Runes are i64 (Go rune is int32); equivalence holds on the int32
  domain: every comparison is guarded exactly as Go's uint32
  comparison decides (explicit `r >= 0` guards where Go's uint32
  comparison decides; documented in model_unicode.py).
- CaseRange deltas are i64; UpperLower (1114112) is the only delta
  above MaxRune and takes the arithmetic bit-clear path, exactly
  like Go.
- NOT ported: the 262 unexported per-table alias vars are internal
  only — they resolve through the maps (ALIASES) and are not
  separate corpus fns; the fold* tables ARE ported as data (they are
  the FoldCategory/FoldScript values). No other Go API is omitted:
  Is/IsLetter/IsDigit/IsSpace/IsPrint/IsGraphic/IsControl/IsMark/
  IsNumber/IsPunct/IsSymbol/IsUpper/IsLower/IsTitle, In, IsOneOf,
  To/ToUpper/ToLower/ToTitle, SimpleFold, Categories/Scripts/
  Properties/CategoryAliases/FoldCategory/FoldScript,
  GraphicRanges/PrintRanges, CaseRanges, TurkishCase/AzeriCase,
  Version are all ported.

## Fix iterations

- Body generator (gen_body_unicode.py, 866 lines, 3106ca28...):
  8 fixes, all generator-side, none in the model or the Go data.
  Pre-first-check (6): (1) CaseRanges/Turkish entries are nested
  `[lo, hi, [d0, d1, d2]]` — flatten to 5 args; (2) map keys are
  lowercase in tables_unicode.json (`categories`, not `Categories`);
  (3) map values resolve through ALIASES (`Cc` → `_Cc`) before
  fn-name mapping; (4) `category_aliases` is the 42-entry map inside
  MAPS, not the 262-entry ALIASES var-block map; (5) `name.encode()`
  yields ints — use `list(bytes)`; (6) predicate table names
  (`Lu`, `Nd`, `White_Space`, …) resolve through ALIASES to the
  underscore-prefixed table vars. Post-first-check (2): the fresh
  gosla check failed with a SyntaxError at `case_orbit` — the
  generator had dropped the closing `}` of `__go_unicode_case_orbit`
  AND of `__go_unicode_case_ranges` (both emitted `return v;` then
  a blank line, no `}`). Fixed in the generator, body regenerated
  (6571 lines, f1a0e12a...), brace-balance audit now passes
  (1042/1042, no unbalanced fn). No corpus-side workaround was
  needed; the defect was in the generator, not the compiler.
- Demo generator (gen_demo_unicode.py, 237 lines, 0f9708a4...):
  4 fixes, all pre-run: (1) `d.n - 1` index capture bug in the
  map_get/table_info/alias blocks (evaluate the index before the
  check increments it); (2) demo 6 composition expectations must
  come from the model functions, not hand-written stubs; (3) demo
  runes must be model-computed, not looked up in the case rows
  (0x4E2D has no pred case — exhaustive range is 0..0x2FF);
  (4) is_table picks must be indices into the FILTERED list, not
  the full list.
- Model/mimic: 0 fixes — XCHECK 0 mismatches on the first run.
- Probes (both rc=0 in the fresh env on the box): probe77.gsa
  (105 lines, 8a8fbb48...) — struct-in-Vec push via helper AND
  direct struct literal, borrow params, `&t.r16` field-borrow,
  binary-search while loops, if/else chains, negative literal as fn
  arg, result structs; probe78a.gsa — Vec<GosUnicodeFoldPair> as a
  fn return type with from_rune/to_rune fields.
- Bisect note (for the record): during debugging, one box-side
  bisect file (bisect_c.gsa) was found TRUNCATED at line 3715
  (587 lines missing) after a flaky single-shot transfer — its
  "failure at rt_so" was void. All box files are now transferred
  with per-part sha verification; every file cited here was
  sha-verified on the box after transfer.
- run77 note: the first run77 invocation's SSH session dropped
  mid-fresh-check; the box-side script survived and the fresh check
  PASSED, but the script then died on SIGPIPE writing to the broken
  pipe, so the installed + single checks were re-run directly
  afterwards with fresh logs (see checks above). The fresh-check
  log itself is from the original run77 invocation (23:08).

## Go semantics verified from box source (for the record)

- `Is` checks r16 first (only if `0 <= r <= last.Hi`), then r32
  (only if `r >= r32[0].Lo`); `isExcludingLatin` skips the first
  `latinOffset` r16 entries. Both ported exactly (offset param).
- `IsUpper`/`IsLower`/`IsLetter`/`IsNumber`/`IsPunct`/`IsSymbol`/
  `IsPrint`/`IsGraphic`/`IsControl` use the Latin-1 `properties`
  table for `r <= 255` (bit masks pp|pLu|pLl|pN|pP|pS|pZs|pC:
  160/32/64/4/2/8/128/1) and the category tables above it.
  `IsDigit` is the ASCII `'0'..'9'` check for Latin-1, Nd above.
  `IsSpace` is the 8-value Latin-1 list
  (9,10,11,12,13,32,133,160), White_Space above. `IsMark` has no
  Latin-1 branch. `IsTitle` returns false for `r <= 255`.
- `To` with case < 0 or >= MaxCase returns ReplacementChar;
  `convertCase` takes the UpperLower arithmetic path only when
  delta > MaxRune (delta == 1114112). `SimpleFold` is ASCII-table
  below 128, caseOrbit binary search, then CaseRanges fallback
  (lower first, else upper). `SpecialCase.To` falls back to the
  plain To* only when the special table has no entry AND the rune
  is unchanged. TurkishCase == AzeriCase (same Go var).
- Version is Unicode 17.0.0 ("17.0.0").
