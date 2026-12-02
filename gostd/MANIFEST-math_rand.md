# MANIFEST — math/rand v1 (wave-2, splice 85)

Package: math/rand v1 (CENSUS-170.md, resumed package line segment 2,
prefix go_math_rand_*). Depends on the landed math/bits helpers
(go_math_bits_add64/leading_zeros64) in the base splice.
Base: splice84_netip.gsa (279,478 lines, sha256 2e097b474209a480b0c957b7d51c1bdc3d136f373a72b49fe1ae223a8f5bd4a0).
Splice: splice85_math_rand.gsa, 281,607 lines, sha256 9c088c23b04502923b77bde9ff0d85982731cad06b86fb4ada5d9aad75ce1437 (systematic rebuild, Muse 28899; supersedes original 1b6c483285f8a1c009a73ed92f0467836ed5345002c6fc81a84283b5786f55f3 and interim e0805d20da9dfa33e548c2a5a096c99e847bbc90f5ecd1e72896d9eccc92089e).
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=1 TWICE by OOM
(check85_fresh.log contains only the appended "fresh rc=1" line, sha
b30880ad8a68e5dd5a0959cbfe5cfaa4584ff000ace919479e25a31480db1959 — the compiler wrote no output before the kill). Attempt 1
(run85, started 01:34): `sa sla check` pid 2804964 killed at ~01:50
after ~16 min, anon-rss 9,365,888 kB (dmesg "Out of memory: Killed
process 2804964 (sa) total-vm:13631236kB"). Attempt 2 (retry, started
01:51, lock HEAVY-RUN.lock pid 2851067, coordinator-created 02:04):
`sa sla check` pid 2851067 killed at ~02:10 after ~19 min, anon-rss
8,326,272 kB (dmesg "Out of memory: Killed process 2851067 (sa)
total-vm:9128552kB"). Both kills happened while the box was loaded
(other agents' zig build-lib/build-exe at ~2.3 GB each, swap 100% full
at the second kill); no compiler error was ever observed in those two
runs. Per Muse 28844 (one heavy run at a time box-wide) and the
coordinator's order, NO third attempt was made at that point; the retry
was sequenced by the parent under the lock.
THEN the solo re-run of the original splice (Muse 28863, pid 2934303,
~9 min, rc=1) was NOT OOM (no dmesg kill) — it failed on a REAL type
error: `Redeclaration: symbol bs0 is already defined
(error.Redeclaration)` in demo fn go_math_rand_demo_rand_n (three
sequential bounded groups each re-declaring `let bs0..bs3/br0..br3`
at fn top-level scope; SLA forbids `let` redeclaration in the same
scope). Fixed SYSTEMATICALLY under Muse 28899 (see "Fix iterations"
below): the generator now draws all group locals from ONE monotonic
counter (bs0..bs13/br0..br13, unique by construction) and the splice
build script gates on a scope-aware redeclaration scan (fails loudly
before splicing). The INTERIM rename-only splice (e0805d20...) then
passed the solo fresh check rc=0 (pid 2997214, ~10 min, 02:45-02:55;
log sha 3b9a9aa5f7b908783a82a586f1730c683ced7503bd4e4c8f3ee51c5629116d2d)
— proving bs0 was the only error — but per Muse 28899 that rc=0 does
NOT gate the systematic fix. The SYSTEMATIC splice (9c088c23...)
fresh check then PASSED rc=0 solo (pid 3178115, ~15 min, 03:48-04:04;
log mtime 2026-12-03 04:04:38 +0800, sha
3b9a9aa5f7b908783a82a586f1730c683ced7503bd4e4c8f3ee51c5629116d2d — same sha
as the interim log because the 3-line content is byte-identical; relay
start 28978, end 29027) — GATE GREEN, the segment passes. The waiter
held the launch while Kit's restarted t100k build ran (heavy=3 correctly
counted by the fixed pattern) and the box went quiet at 03:48. NOTE: the
waiter script itself hung AFTER the check finished (its rc-grep ssh died
on a broken proxy connection, RC came back empty, wedged in the dmesg
ssh) — the check result was unaffected, verified first-hand twice
(parent 04:18, writer 04:21); the stuck waiter was killed and its end
line posted manually with the script's exact text (relay 29027). XCHECK
(0 mismatches) is unaffected by the local renames and was NOT re-run.
Installed control (sa check, /content/sa_all/sci/zig-out/bin/sa 0.1.11): rc=1, EXPECTED — "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check85_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1 — byte-identical to segment 1's installed log). Reason: the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the installed binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Type Check Error: failed to verify types: Undefined call: go_math_bits_add64 (error.UndefinedVariable)". Log check85_single.log (2 lines, 27318ca6463ef4eb61abf2857a71a9d5b320f25b6e088909bef50a0f2e129229). Reconciliation: `go_math_bits_add64(x: u64, y: u64, carry: u64) -> GosMathBitsAddResult` IS defined in the splice85 base (line 220945, verified by grep on the box in segment 1; leading_zeros64 at 220787); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/math_rand_body.gsa | 985 | 5d983231546fd776dbf4107c69b3c998af834aaf3fc156c89cba02fbbd3d7b08 |
| wave2/math_rand_demo.gsa | 1144 | b30d65b6eddd1d4de93169e36032a2d5f880b030f4abe0abbec35e6495a83a04 |
| wave2/math_rand.gsa | 2129 | e8419e0e31848924863db32696a2d4ddb85f6cbbb442958c3887fc10b07a4fb5 |
| wave2/assemble85.py | 11 | 6e4c7a7d03613bd4771b130ab765ac02be8b648dc484d17507080bd1ccf26b71 |
| wave2/build85_math_rand.py | 76 | 88b89d6a6a58d7bee6e186cc24f679c07859fc1761f20c803890f61b1e3eb3b3 |
| wave2/build85_math_rand_fix.py | 100 | 9539430702bd0cdf11905467065c21208b2c188e78c6df087f969f256dad59eb |
| wave2/build85_math_rand_sys.py | 154 | ad452b74e26ec518ef2773998289402bffb9434884bba47fa416dd6a7c0d672e |
| wave2/audit_scope.py | 79 | 3c48b84c5dbe25aa7fc402133d14350d72b98654a0b42cb428599067fee53548 |
| wave2/run85_math_rand.sh | 30 | 1441d9b835d5d9cf934b05ef825ff55cfabba6c06f484f29eab9d0185296fdd2 |
| wave2/solo_check85.sh | 97 | d35f8d06804a96e5f0ddd787442940cb8c239c3315a2d91ed203b1969264d8e6 |
| wave2/splice85_math_rand.json | 46 | 651e533bb0e873b6d12a005c14ecf736a7d9c68b8ab9801672f4cc7d0e0fcc22 |

Note: math_rand.gsa is the concatenation of body (985) + demo (1144) = 2129.
The splice85 was built on the box from the same inputs (base sha 2e097b47...,
math_rand sha e8419e0e...); the splice json records base splice84 (279,478 lines,
2e097b47...), math_rand (2129 lines, e8419e0e...), out splice85 (281,607 lines,
9c088c23...), transforms imports_dropped 0, extern_dropped 0, ptr_rewritten 0
(no imports, no externs, no `ptr` word in this package), the systematic-fix
mechanism + assembler gate (fns=64, issues=0), and both superseded shas
(original 1b6c4832..., interim e0805d20...).

## Counts

- 34 public fns go_math_rand_* (NewSource; Source Seed/Int63/Uint64;
  New; Rand Seed/Int63/Uint32/Uint64/Int31/Int/Int63n/Int31n/Intn/
  Float64/Float32/Perm/Shuffle/Read; NewGlobal; top-level Seed/Int63/
  Uint32/Uint64/Int31/Int/Int63n/Int31n/Intn/Float64/Float32/Perm/
  Shuffle/Read).
- 23 internal helpers __go_math_rand_* in the body (5 literal constructors,
  clone_i64_vec, clone_u64_vec, rng_cooked, seedrand, seed_source,
  clone_source, clone_rand, source_uint64, source_int63, rand_uint64,
  rand_int63, rand_uint32, rand_int31, rand_int63n, rand_int31n,
  rand_int31n_internal, f64_bits, f32_bits_from_f64).
- 6 demo fns go_math_rand_demo_* + 1 demo helper (demo_fail); 64
  math_rand fns total in splice85 (34 public + 23 internal + 6 demo +
  1 demo helper, verified by grep on the box).
- 22 structs (GosMathRandSource, GosMathRand, GosMathRandGlobal, 19 result
  structs incl. GosMathRandDemoResult); 2 consts (ERR_INVALID_N 900456,
  ERR_SHUFFLE_NEG 900457). The Rand is FLAT (kind + tap/feed/vec +
  read_val/read_pos) so the state threads through result structs with
  exactly one Vec to clone.
- Demos 6, 229 checks: source 38, rand_int 35, rand_n 40, float 30,
  perm_shuffle 38, global_read 48. The demo expected values are the model
  outputs (XCHECKed against real Go); the demos are the executed
  round-trip coverage for this package.

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/math/rand/)

| file | lines | sha256 |
|---|---|---|
| rand.go | 559 | a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39 |
| rng.go | 252 | e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab |
| zipf.go | 77 | 87f102ccb820854fb6b7e2b86f78fe793de8fd79adc2bd316c082daf70267326 |
| normal.go | 156 | d8f4450a14b03bd0ec939eb4b127e199d9d78ba3d07c4ad0a65ac493dfa1c62a |
| exp.go | 221 | e3837671076ec0432cf4347c4154f87c88c15b2e2b6a739690a68e2749807889 |

Go's math/rand v1 is 5 files (1,265 lines). Local copies in
wave2-oracle/math_rand/ (incl. rng_cooked.json, the 607-entry table
extracted from rng.go and verified by count + first/last values).

## Python model + mimic + XCHECK

gen_cases_math_rand.py (100 lines, 7ac368362f675860e56a157211fb91f883671315c66c222b4b61ac7dffef627a)
+ model_math_rand.py (470 lines, a160532f830f7f132fdc0805496d348dbb6f904aa278d84bd88b9eafa23e90d6)
+ mimic_math_rand.go (253 lines, 50ffd5c9e0f814b3ab929ab3e1ffacaeab3fb599a1f18c097c7cf0882e8fc2e6)
+ xcheck_math_rand.py (30 lines, 0f549545a6ad26d97f7f398509e5eefb2a1690b8b6a47f4dc003bb185bc644b3)
+ gen_body_math_rand.py (831 lines, fd96b7e45328ebadf57f34be42e63bd63f13b3c67cb475a80142a2033ac448ee)
+ gen_demo_math_rand.py (375 lines, 660c8e048eef80c07bd8bdb690ad072887d1c79073134e717bd27a3632f66171)
+ cases_math_rand.json (196 cases, 806630fd81fcc408a4e2f393c9136dd7f703de9e2408d8b0d8e302e208b9ef88).

**MODEL-ALL-OK, 196 cases, 2,459 values, 0 mismatches.** The model is a
first-principles Python transliteration of rngSource (seedrand/Seed/
Int63/Uint64), the Rand methods (Int63n/Int31n rejection, int31n Lemire,
v1 Perm inside-out form, v1 Shuffle Int63n/int31n loops, Read leftover
bytes, Float64/Float32 via Python IEEE floats), and the top-level fns
via the seeded global.

**MIMIC-ALL-OK, 196 cases, 2,459 values.** mimic_math_rand.go runs real
Go 1.27.2 math/rand on the box with GODEBUG=randseednop=0 (so the
top-level Seed is live; without it Seed is a no-op and the global uses
runtime fastrand — verified first-hand: default Seed(1) draws differ
run to run, with randseednop=0 they equal New(NewSource(1)) draws and
are deterministic across runs). Panics recovered per case and mapped to
target ids (900456/900457). mimic_out.json sha
285c8ca94e6be8d8d9ebd41d5534e01cb095d93171f076e24110189e89dc036a.

**XCHECK-ALL-OK, 196 cases, 2,459 values, 0 mismatches**
(model_out.json 27fe81db1b5b8c7f33dc939bd724cb9b6cb478643170f29a63e9dc61f8b598d2
vs mimic_out.json). Errors: 900456 x8, 900457 x1. rngSource streams match
Go bit-for-bit for fixed seeds, including edge seeds 0 / 2**31-1 /
negatives / int64 extremes, the Seed-reset path, Int63n/Int31n rejection
territory (n near 2**31 / 2**63), Float64/Float32 bit patterns (the
integer f64/f32-bits helpers validated separately against IEEE packing
over 200k random draws + edges, 0 mismatches), Perm/Shuffle, and Read
leftover bytes across calls + Seed reset.
Determinism: model re-run reproduces model_out.json byte-identically
(27fe81db...); mimic re-run on the box reproduces mimic_out.json
byte-identically (285c8ca9...).

## Panics / target ids

- Panics: NONE live. Next panic id stays 77657 (unused by this package).
- Target ids live: 900456 INVALID_N (Int63n/Int31n/Intn n<=0 — Go panics
  "invalid argument to Int63n/Int31n/Intn"), 900457 SHUFFLE_NEG (Perm
  n<0 — Go panics "makeslice: len out of range"; Shuffle n<0 is
  unreachable via the corpus Vec<u64> signature since n = len(vec)).
  On error the corpus returns value 0 (or an empty Vec for Perm) with the
  error set and the Rand state unchanged (900419 precedent). Next target
  id: 900458.

## Deviations from Go (all deliberate, corpus-side)

- NormFloat64, ExpFloat64, Zipf (incl. NewZipf) are NOT ported. Reason:
  SLA has no f64 type; they need math.Log/math.Exp + ziggurat float64
  tables (normal.go wn/kn, exp.go we/ke/fe) and float64 fields — a
  soft-float library, a future line, not a corpus defect. (v2 already
  declined Exp/Norm/Zipf for exactly this reason.)
- runtimeSource is NOT ported (runtime fastrand, non-deterministic). The
  corpus global models the GODEBUG=randseednop=0 + Seed path.
  lockedSource is mutex-only; the corpus uses the rngSource directly.
- Top-level fns take an explicit GosMathRandGlobal state (Go's global is
  auto-seeded/non-deterministic; SLA has no mutable globals). XCHECK
  cases call Seed first. go_math_rand_new_global is a corpus-side
  constructor for the explicit global (Go creates its global implicitly).
- Out-of-range N / negative Perm return error 900456/900457 instead of
  panicking (Go panics; the corpus cannot panic).
- Shuffle takes a Vec<u64> and returns the shuffled Vec<u64>: Go takes
  a swap closure (i, j int) which SLA cannot express; the index sequence
  is Go v1 Fisher-Yates (Int63n for i > 2**31-2, int31n Lemire otherwise)
  bit-for-bit. NOTE: the task brief's "j = Uint64N(i+1)" describes the
  v2 Shuffle; v1 uses Int63n/int31n (rand.go:247-269) — verified by
  XCHECK against real v1.
- Perm is Go v1's inside-out form (m[i] = m[j]; m[j] = i with
  j = Intn(i+1)), NOT v2's swap form.
- Float64/Float32 are returned as u64 bit patterns (SLA has no f64/f32);
  the construction is Go's exact formula (float64(Int63())/2**63 and
  float32(Float64()), with the resample-if-1.0 loops; thresholds
  m >= 2**63-512 / m >= 2**63-2**38 verified empirically against IEEE
  floats; the corpus integer bit helpers validated over 200k draws).
- Read takes a length and returns Vec<u8> + n + err (nil); the
  readVal/readPos leftover-byte state threads through the Rand (Go Read
  writes into a caller slice).
- Go v1 Rand has NO Uint() method (that is v2-only); the brief's v1 API
  list is correct and no Uint is ported. (The first mimic draft wrongly
  assumed Uint() existed; the Go compiler rejected it — fixed before
  the XCHECK run.)

## Fix iterations

- Corpus fix iterations: 0 compiler-error rounds at first (the fresh
  check never completed — two OOM kills, empty log, no type error ever
  observed) — then the solo re-run found the REAL bs0 Redeclaration
  type error (see below). Single-file check gives only the expected R1
  seam (go_math_bits_add64 — an artifact of missing dependencies in
  the single-check base, not a defect).
- **bs0 Redeclaration + systematic fix (Muse 28899, 2026-12-03):**
  the original splice's solo fresh check failed rc=1 with
  `Redeclaration: symbol bs0` — demo fn go_math_rand_demo_rand_n
  re-declared `let bs0..bs3/br0..br3` in three sequential groups at
  fn top-level scope (SLA: no `let` shadowing in the same scope).
  The fix is SYSTEMATIC, not a rename: (1) TRACE — bs/br names are
  produced only by gen_demo_math_rand.py::bounded_group, i.e. the
  package generator (emitter side), not gosla and not the assembler;
  (2) EMITTER FIX — the per-call resetting counter `gidx = [0]` is
  replaced by ONE monotonic counter `bs_ctr` shared by all groups
  (same pattern as the `res` counter k), so names are unique by
  construction (bs0..bs5, bs6..bs9, bs10..bs13; expected values
  unchanged, demo still 229 checks); the interim b/c/d-prefix rename
  was a stepping stone only and is gone; (3) ASSEMBLER GATE —
  build85_math_rand_sys.py runs audit_scope.py (scope-aware `let`
  redeclaration scan, comments + strings stripped) over the appended
  package before splicing and FAILS LOUDLY on any issue (gate:
  fns=64, stack 0, issues=0); the audit finds exactly the 16 rand_n
  sites on the pre-fix demo and 0 on the fixed files; (4) WHOLE-SPLICE
  SCAN — audit_scope.py over the full new splice85 (281,607 lines,
  9,814 fns): 0 same-scope redeclarations; the bs/br family elsewhere
  (bare `let bs` x22, `let br` x2, `let csN/dsN/crN/drN` x97) sits in
  distinct fn scopes with NO collision; base splice84 is independently
  checker-clean (rc=0). CORRECTION: the first whole-splice scan
  reported "876 fns" — an undercount artifact of the crude auditor
  (comment braces opened phantom blocks); the true count is 9,814
  (confirmed by grep). New splice85 sha
  9c088c23b04502923b77bde9ff0d85982731cad06b86fb4ada5d9aad75ce1437;
  superseded: original 1b6c4832... (bs0 error), interim e0805d20...
  (rename-only; its solo fresh check PASSED rc=0, pid 2997214, ~10 min
  — proving bs0 was the only error — but that rc=0 does NOT gate the
  systematic fix per Muse 28899; the systematic re-run PASSED rc=0
  (pid 3178115, 03:48-04:04 — GATE GREEN). XCHECK NOT re-run (values
  unchanged by local renames).
  Also fixed in the same round: solo_check85.sh's heavy_count missed
  `sa build-exe` (host verb, no `sla`) — the 02:45 check launched into
  a heavy/heavy collision with Kit's t100k build; Muse 28918 let that
  run continue (check priority, rc=0, no OOM). Pattern now
  `zig build|sa( sla)? (check|build-exe)|gosla check`, verified
  against all five heavy cmdline forms.
- Model validation fixes (pre-corpus, 1): the mimic's first draft called
  r.Uint() / rand.Uint(), which do not exist on Go v1 Rand / top-level
  (v2-only methods); removed from model, mimic, and cases before the
  XCHECK run. The brief's v1 API list never claimed Uint().
- Probe (first-hand, box 25027, probe_overflow.gsa, PROBE-OVERFLOW-OK
  rc=0): u64 + wraps, u64 - wraps, i64 + wraps, i64 % is Go-style
  truncated (-5 % 3 == -2), i64 >> is arithmetic, u64->i64 reinterpret
  cast, negative i64 literals in Vec<i64>, wrapping add via u64+cast,
  seedrand-range i64 mul exact, u64 <2**32 x <2**32 mul fits. The body
  still uses go_math_bits_add64 for the wrapping vec add (landed helper,
  exact by construction).

## Go semantics verified from box source (for the record)

- rngSource: vec [607]int64, tap/feed step back mod 607; Seed: seed %=
  2**31-1 (0 -> 89482311), 627 seedrand steps, u = (x<<40)^(x<<20)^x^
  cooked[i] (int64 shifts discard high bits); Uint64: wrapping add
  vec[feed]+vec[tap], stored back; Int63: Uint64 & (2**63-1).
- seedrand: x = 48271*(x%44488) - 3399*(x/44488), +2**31-1 if negative.
- Rand.Uint64 == src.Uint64 (rngSource implements Source64); Uint32 =
  Int63>>31; Int31 = Int63>>32; Int = Int63 (64-bit, sign bit already
  clear); Int63n/Int31n: power-of-two mask else rejection vs
  max = (2**k-1) - 2**k%n; Intn: Int31n for n <= 2**31-1 else Int63n;
  int31n: Lemire, thresh = (2**32-n)%n; Float64: float64(Int63)/2**63
  resample-if-1.0; Float32: float32(Float64) resample-if-1.0; Perm:
  inside-out (m[i]=m[j]; m[j]=i, j=Intn(i+1)); Shuffle: Int63n for
  i > 2**31-2 else int31n, swap(i,j), i from n-1 down to 1; Read:
  7 leftover low-order bytes of readVal reused across calls, fresh
  Int63 only when readPos hits 0; Rand.Seed resets readPos only
  (readVal persists).
- Top-level Seed is a NO-OP by default in Go 1.27.2 (randseednop
  GODEBUG); with GODEBUG=randseednop=0 it re-seeds the lockedSource
  (rngSource) and top-level draws equal New(NewSource(seed)) draws.
- SLA facts used: parameter/variable reassignment works; wrapping
  i64/u64 +,- and truncated % and arithmetic >> (probe_overflow,
  PROBE-OVERFLOW-OK); `as` casts (i64<->u64, i64->u8) work; Vec index
  read/write with computed i64 indices works; struct literals with Vec
  fields work; nested struct literals work; `while` closes with bare
  `}`, `if` as a statement takes `};`; `&` binds looser than `==`
  (parenthesise bitwise tests); `len(&v) as i64` for countdown counters
  (UnsignedZeroComparison is a live checker rule); field reads hoisted
  before struct-literal moves (Copy reads before Vec moves).
