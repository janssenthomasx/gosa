# MANIFEST — regexp/syntax v1 (wave-2, splice 91)

Package: regexp/syntax v1 (CENSUS-170.md, segment 6, prefix
go_regexp_syntax_*). Port of Go's regexp/syntax package (parse, simplify,
compile, Perl/POSIX flags, char classes, prog string). Depends on the
landed errors/strconv/strings/bytes/unicode sections in the base splice
(errors with target ids, strconv FormatInt base 16, strings/bytes
builders, unicode SimpleFold + Categories "Cn" + fold-special tables).
Base: splice90_testing_iotest.gsa (286,034 lines, sha256
06b01182ce375b695a23a4a149d50f8d9be6f39f1468ec5e1f4bbf902489bf42).
Splice: splice91_regexp_syntax.gsa — 407,693 lines, sha256
4779a569f8beb7aa… (pure append: base + regexp_syntax section,
transform identity asserted by build_splice91.py; the one `~` in the
port is inside a // comment at line 60 documenting that `~` is a parse
error — build_splice91.py checks tildes code-only).
Fresh check (gosla check, 603232ac plugin): rc=0, 283 s (run91.sh,
2026-12-04 19:18:29 CST) — "Successfully parsed and verified syntax
and types of splice91_regexp_syntax.gsa". Sampler caveat: run91.sh
sampled only the gosla wrapper RSS (4.6 MB); the real work runs in the
sa child — box avail fell 12.2 GB → 1.2 GB during the check, so the
check's peak footprint is ≈ 11 GB. Recorded in "Memory finding" below.
Minisplice XCHECK (gosla check + sa sla build-exe + run, gate-6):
minisplice 56,067 lines sha 02c62f03…; gosla check rc=0; build-exe at
8G rc=0, 184 s, scope peak 4.97 GB (Muse 32298: gate PASSES on measured
bounded peak ≤ 5.5 GB); run printed PASS parse_a/astar/class/fold (4/4)
then segfaulted rc=139 at parse_unclosed — PROVEN PRE-EXISTING by a
minimal repro (minim_parse_unclosed.gsa, 19,654 lines, zero demo code,
run rc=139), per Muse 32298 registered, not a gate failure. Full 370-case demo XCHECK — DONE, crash-free, on plugin 1df487e3
(sa_plugin_sla master 1df487e3, seg-90 fix landed; box 25024 new instance
2cf03869be39, 2026-12-07; RESULT-SEG6-XCHECK-1DF487E3-170.md, 360 lines,
sha 45e984159e3d7e86cf9a773e53e3eb7ff4031623ac09aa6cbda30a4a04296b97,
local + box byte-identical; threshold --fn-size-error 60000, 40G RSS
watchdog): c1 demo_first2 103 DONE, c2 75 DONE, c3 91 DONE, c4 101 DONE —
**370/370 DONE, 0 FAIL, every run rc=0**; step_braille STEP ALL DONE,
step_paren DONE, minim_unclosed PASS. Named set: parse_73 Braille FIXED
(stays fixed); parse_76 FIXED — lit_42 one-byte fix (src :637 space
deleted, port 121,672 → 121,671 lines, sha eeadc876…) confirmed in the
run; parse_104 FIXED — (cxiii) closed by seg-90; parse_138 FIXED —
(cxv) closed by seg-90; parse_6 and parse_9 no longer reproduce
(pre-existing crash points, closed under seg-90 per Muse DM 38019);
parse_66 FIXED (was a case FAIL on both arms); parse_79 FIXED (stays
fixed). (c) DEF-DEMO-PARSE-ACCUM: the crash-free complete run Muse DM
36757 ordered now exists, and Muse DM 38019 CLOSED (c) — c1 flat 14.8 MB
throughout, seg-80 fix fully confirmed; the c2/c3 linear run-RSS growth
(6.84 GB / 7.98 GB peaks) is a NEWLY REACHABLE case region after the old
crash points, split into new defect (cxxii) DEF-DEMO-PARSE-ACCUM-C23 —
case-family bisection is a separate follow-up, not this landing.
Installed control (sa check, /content/sa_all/sci/zig-out/bin/sa 0.1.11):
not run for this package — the .gsa frontend exists only in the fresh
603232ac plugin, which gosla check uses; the expected rc=1 "no installed
language frontend owns .gsa files" result is the same as segments 1–5,
not a corpus defect.
Single-file check (gosla check, fresh env): not run — the port needs the
splice deps (errors/strconv/strings/bytes/unicode); the expected R1 seam
(Undefined call) is the same artifact as segments 1–5, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/regexp-syntax-work/regexp_syntax.src.gsa | 4352 | 340a059f918f167602074d33ca597ee830639a0219e0699603b23be4bf45802e |
| wave2/regexp-syntax-work/regexp_syntax.gsa | 121671 | eeadc876362a092c9ce3535b91560a0d1c6817812b78863524854d50e89cbd3c |
| wave2/regexp-syntax-work/demos_regexp_syntax.gsa.part | 114935 | c91c7328a1706a49aae637b28b99cb2500abe543e5ebf333cd0388d1c1522af5 |
| wave2/regexp-syntax-work/oracle_syntax.out | 374 | 61c59027194d6663f53d2529703d8313db9b721c654abd74092e2a7eea373d08 |
| wave2/regexp-syntax-work/gen_demos_regexp_syntax.py | 678 | b7ea452cda9626defa506c4039dbf68430edcf688330f10977e71cfe2470ecbc |
| wave2/regexp-syntax-work/gen_regexp_syntax.py | 155 | 3afd8d2cc2b22e7825e00a43040d3fc866813ba924c560a8e38803d74e941d4a |
| wave2/regexp-syntax-work/build_minisplice_regexp_syntax.py | 247 | 44847d3a73c80903290cf856b081c4a54d198e95f04e9a2ba8079a93d1539fab |
| wave2/regexp-syntax-work/run_minisplice_gate_newsa.sh | 116 | 2c942856f9d467baf3085fcf0fbc53843ac9e499e4eacfccedf358beb0507abc |
| wave2/regexp-syntax-work/probe_regexp_syntax.gsa | 232 | 77836a818d86104ce1689007954aa988885ff3615b10e5f4ae29c97073ae8ea0 |
| wave2/regexp-syntax-work/minisplice_regexp_syntax.gsa | 56066 | 02c62f033273d65c5f8580e9c2ff9c1ac10eda544b4815d8be2def977903492e |
| wave2/regexp-syntax-work/build_splice91.py | 82 | 816a7e3f64602a795c98afa0eb70095dd0fceb1048b7e2ed3c25d3904ca7034a |
| wave2/regexp-syntax-work/run91.sh | 57 | dfcf02d94f24cd30ab132effba67dc921655b4afd097f808fa20786a89352a0e |
| wave2/regexp-syntax-work/build_minim_parse_unclosed.py | 261 | ff57bb806f1a4a7370af9245cbb85fb1338c26ace23f2375698eb0e77e2ef1ba |
| wave2/regexp-syntax-work/minim_parse_unclosed.gsa | 19653 | 9d6233818defc232588114350f7e3f01b3c32b45db77a77a82fc5cd6caead1d1 |
| wave2/regexp-syntax-work/probe_demo_first.gsa | 239 | 16446c562b96e54ffa146b40a81c017489ef7514a7c40ff0c8ecbb2ef091239e |

Note: line counts are `wc -l` (the generators' own counts run +1: the
.gsa is 121,660 lines and the demos part 114,936 by generator count).
regexp_syntax.gsa is the generated port (demos included, lines
~6,694–121,659). The chunking generation fix (Muse 32164/32260):
literals over 512 B are split into 64-byte chunk fns
(`__go_regexp_syntax_demo_lit_%d_c%d`, 1,388 chunk fns); the largest
single-fn push run is now 668 (package lit_120), down from 10,588.
The minisplice is the test vehicle only (deps + port + probe, 56,067
lines by generator count, sha 02c62f03…).

## Port contents

- 184 port fns: 19 public `go_regexp_syntax_*` (Parse, ParseWithFlags,
  Compile, Regexp.String/MaxCap/CapNames/Equal/Simplify, Op.String,
  Inst.OpString/IsWordChar/EmptyOpContext/MatchRunePos/MatchRune/
  MatchEmptyWidth, Prog.Prefix/StartCond/String, Inst.String,
  NewError) + 165 private `__go_regexp_syntax_*` helpers (incl. 3 D5
  recursion helpers compile_literal/compile_concat/compile_alt).
- 13 structs (GoSyntaxRegexp/Prog/Inst/Frag/Parser/IdGen/FlagMap/Name +
  5 more), 63 consts (ops, flags, insts, empty-width bits).
- 127 port lit helpers (push-built `S"..."` literals), 2,427 demo fns
  (370 case fns + 665 demo lit helpers + 1,388 chunk fns from the
  generation fix + demo_hex/demo_dump/demo_dump_re/demo_run_all) —
  2,738 `fn` definitions in the .gsa.
- Panics claimed: 77660 (`compiler_compile` unreachable default —
  faithful to Go's `panic("regexp: unhandled case in compile")`),
  77661 (`inst_match_empty_width` unreachable default). 77662 claimed by
  text/template/parse G2, 77663–77666 by G1 (WAVE2-TEXT-TEMPLATE-PARSE
  census/G1). Next free: 77667.
- Target ids: none new (next free 900459).

## Oracle + XCHECK — minisplice gate done; full demo XCHECK 370/370 crash-free on plugin 1df487e3

Oracle: `/tmp/oracle_syntax/oracle.out`, Go 1.27.2, 374 lines = 370 case
lines + 4 harness lines, sha 61c59027… (re-verified first-hand on the
box). Counts: PARSE 163, FOLDCASE 6, LITERAL 1, MATCHNL 4, NOMATCHNL 4,
STRING 16, SIMPLIFY 99, COMPILE 16, INVALID 59 (44 both + 9 perl-only +
6 posix-only), FOLDCONST 1 (65, 125251), APPENDRANGE 1 ("AZaz").
Per-category: PARSE compares dump + String (or error message);
FOLDCASE/LITERAL/MATCHNL/NOMATCHNL compare dump (or error); STRING
compares String; SIMPLIFY compares Simplify().String(); COMPILE compares
prog string or parse/compile error; INVALID compares both Perl (212)
and POSIX (0) error messages or nil-ness.
Minisplice gate (new artifact): gosla check rc=0; build-exe 8G rc=0,
184 s, scope peak 4.97 GB; run 4 PASS then segfault rc=139 at
parse_unclosed — proven pre-existing (minim repro, zero demo code).
Per-lit byte-identity of the chunking fix verified by reconstruction
(16 chunked lits + repeat lits lit_611/lit_612 byte-identical).
Per-case diagnostic (probe_demo_first2.gsa, 466 lines, sha b9e0076d…):
check rc=0, 8G build rc=0 (163 s, scope peak 4.41 GB), run crashed at
the FIRST case: `RUN parse_8` then `free(): double free detected in
tcache 2`, rc=134 (glibc double-free abort, not a segfault). Pattern
"(a)" (oracle PARSE 8); its lits lit_0/lit_1 are 5/10 lines with 0
chunk fns — chunking EXONERATED. Crash inside parse("(a)") /
demo_dump / regexp_string / go_bytes_equal; capture groups and
demo_dump were never exercised before (the 8G run died at check #5
parse_unclosed before parse_named #9). Demo XCHECK is therefore
blocked on two pre-existing defects outside the generation fix: this
double-free (case #1) and the error-path parse segfault (minim-proven).
Next: a step-minim (parse "(a)" alone, then dump, then string) after
Sunny's oracle 169 ends, to pin which call double-frees; Muse decides
ownership. Full 370 needs c2/c3/c4 minisplice variants (4 runs total);
a whole-splice91 build-exe is infeasible on the 15G box.
Step-minim round 1 (probe_step_paren.gsa, 179 lines, sha 54a4c1fb…;
run 2026-12-04 20:11:39): assembled minisplice_step_paren.gsa 56,013
lines sha e32e4721…, check rc=0, 8G build rc=0 (134 s, scope peak
4.98 GB, memcg/global-OOM unchanged). Run printed only `STEP0 parse
a OK`, then crashed INSIDE go_regexp_syntax_parse("(a)") (line 167,
STEP1 OK never printed) — scripted run rc=134 double-free in tcache
2; rerun of the same binary rc=139 segfault. Same call site, two
heap-corruption symptoms; dump/string never reached. Round 2 launched
20:16:25 (probe_step_paren2.gsa, 215 lines, sha db64fb14…;
run_step_paren2.sh, 120 lines, sha 48796f6b…): STEP0 "a" → STEP1 "a"
again (state-pollution test) → STEP2 "(?:a)" (grouping generally) →
STEP3 "(ab)" → STEP4 "(a)" (known crash, last). Reported to Muse
DM 32455. Round 2 first launch ABORTED 20:26:26 on a derivation
error of mine: assembled 56,049 lines sha 3c6304e5… but the script's
line-count assert still held round 1's 56013 (55834 + 215 = 56049 is
correct; the assert wasn't updated when the script was sed-derived).
Abort path auto-removed the lock (verified gone). Fixed: assert →
56049, script re-synced sha-verified (de66088e…), relaunched
20:29:00. Reported to Muse DM 32475. ROUND 2 RESULT (20:33:23):
check rc=0; 8G build rc=0 (139s, scope peak 4.85GB); run: STEP0 "a"
OK, STEP1 "a" AGAIN OK (state-pollution REFUTED), crash at STEP2
"(?:a)" rc=139 segfault — group-with-body pinned ("(a)" + "(?:a)"
crash; "(?i)AbC" flag-only group passed in the 8G run). Reported to
Muse DM 32491 (acked 32501). GDB LAYERING (20:50–21:30): round-1
binary under gdb twice — (a) segfault free(0x171f, garbage pointer);
(b) glibc double-free abort free(0x171fb80, same heap ptr as run
(a)'s rsi). Both backtraces land in parse_right_paren's
concat/collapse/calc_size cluster (parse_right_paren frame 0x12eb8a0
identical both runs; CGU .o symbols recovered by byte-anchor matching
— find_anchors.py / identify_frames.py; inner frame names carry a
layout-shift caveat, cluster conclusion stands). THREE STANDALONE
MINIS ALL PASS rc=0 (negative evidence, all in regexp-syntax-work/):
v1 minim_struct_truncate.gsa (49 lines, 0faa9ced… — bare
read+truncate-to-0+sub-push); v2 minim_struct_truncate2.gsa (135
lines, 1887f62f… — full "(a)" trace mirror + read-back); v3
minim_struct_truncate3.gsa (66 lines, 5b02e531… — push-then-
check_limits(&re) with calc_size recursion). Bare struct-copy dance
and push-then-use-&re both EXONERATED; trigger needs the real
parse's full context. SCI MAIN CHECK: 31 commits from toolchain pin
51519e9e to head 9f0b23d7 contain NO D4 fix (asm-host, memcpy,
relhome-panic, MEM-EXT verifier fix) — toolchain rebuild unlikely to
fix it. HANDOFF per Muse 32401 made in DM 32564 (minim + gdb evidence
to Muse for assignment; asked whether this joins Kit's D4 line —
21:00 scoreboard says Kit batch-2 tasks 181/182/183 done — or is a
new instance).

Landing: dispatched by Muse DM 38019 (2026-12-07 ~10:00 CST, three-point
ruling): (c) CLOSED, parse_6/parse_9 closed under seg-90, segment 6
lands, gosla 86 → 87/180. This MANIFEST's XCHECK TBD is filled above
with the verified results only.

## Defects found + frozen (codegen, not port bugs)

- D5 (trap 1009 UseAfterMove, loop + accumulator): the
  `f = cat(p, f, f1)` shape traps at build-exe (check rc=0) — codegen
  drops the moved accumulator and flags its own drop. Frozen minim
  `probes/minim_cat_loop.gsa` (38 lines, sha 6dfb0355…), control
  `probes/minim_cat_simple.gsa` (24 lines, sha 9d392922…). Variants:
  fresh-bind-then-assign traps (V4), borrow args trap (V1), recursion
  builds + runs (V2), straight-line builds (V3, loop required). Port
  fix: OpLiteral/OpConcat/OpAlternate loops rewritten as recursive
  helpers (identical semantics, incl. the i==0 no-cat case).
- D5b (trap 1009 UseAfterMove, if/else branch move + merge drop):
  `cleaned` moved by value into `negate_class` in THEN and into
  `re.rune` in ELSE; the scope-exit drop is flagged on every path
  (flow-insensitive across branches — cloning in only one branch still
  traps). Frozen minim `probes/minim_clean_branch.gsa` (52 lines, sha
  3025f524…); fix verified in `probes/minim_clean_clone2.gsa` (clone at
  BOTH sites, check/build/run rc=0). Port fix: `negate_class(
  cleaned.clone())` + `re.rune = cleaned.clone()` in parser_parse_class.
- D6 (trap 1012 MemoryLeak, live register at return): an inline call
  result in a tuple-return error slot (`return (p, go_errors_nil())`)
  stays Active at the return (the tuple store does not consume it).
  Frozen minims `probes/minim_leak_inline.gsa` (sha e15d8264…) and
  `probes/minim_leak_both.gsa` (sha 73768f2f…); fix verified in
  `probes/minim_leak_var.gsa` (sha f01b1d9c…) and
  `probes/minim_leak_bothvar.gsa` (sha 2be0c5b1…). Port fix: bind the
  call to a variable first at all eight tuple-error returns
  (compile:1381; parse:3285/3288/3295/3302/3309/3312/3314).
- Earlier frozen defects carried forward: D1 closure-literals-never-
  fn-values, D2 landed sort.sla unbuildable trap 1009, D3
  go_sync_once_do codegen failure, D4 checker accepts Vec<i32> for
  Vec<i64> (minim repros in `probes/`).

## Follow-up batch (separate, not attempted here)

GoSyntaxProg cannot plug into the landed matcher — the regexp.sla
follow-up batch (wiring the compiled prog into the matcher) is a
separate batch; the port exposes `go_regexp_syntax_compile` returning
(GoSyntaxProg, *GosError) for it.

## Memory finding (measured 2026-12-04, sci-clean sa 51519e9e)

- Minisplice (56,067 lines) build-exe: 3G cap FAILED (rc=143, 230 s,
  inner peak 2.59 GB, scope 3.07 GB, OOM-killed); 8G cap PASSED (rc=0,
  184 s, max RSS 4.74 GB, scope peak 4.97 GB). Growth is BOUNDED.
  Muse 32298: the minisplice gate passes on measured bounded peak
  (≤ 5.5 GB); 3G still applies to push2000-type shapes only.
- Old (pre-chunking) minisplice (68,107 lines): 8G FAILED (151 s,
  inner 7.36 GB still rising, scope 7.85 GB, OOM-killed); 12G FAILED
  (157 s, inner 10.5 GB still rising, scope 11.25 GB, OOM-killed) —
  it cannot be built on this 15 GB box at all. Chunking cut the build
  peak from > 11.25 GB to 4.97 GB.
- Minimal repro (19,654 lines, package + deps + one parse call, zero
  demo code): 3G cap FAILED (OOM-killed); 8G PASSED (64.7 s, max RSS
  4.09 GB). The 3G yardstick was unachievable for this package's dep
  closure (unicode tables etc.) regardless of generation — the memory
  is dominated by the deps, not the demo lits.
- Splice91 fresh check memory (run91.sh, 2026-12-04): gosla check rc=0,
  283 s. The sampler measured only the gosla wrapper (4.6 MB RSS);
  box avail fell 12.2 GB → 1.2 GB over the check, so the check's peak
  footprint is ≈ 11 GB (sa child, unsampled). Lesson for the next
  splice check: sample the sa child process too, not just the wrapper.
