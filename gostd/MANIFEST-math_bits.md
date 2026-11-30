# MANIFEST — math/bits (wave-2, splice 74)

Package: math/bits (CENSUS-170.md, tsgo-closure queue 6 first package, prefix go_math_bits_*).
Base: splice73_math_big.gsa (217,227 lines, sha256 122899f2fd1d853389986217ac4025e49de1c197765a715dffd595f6ccd628fa).
Splice: splice74_math_bits.gsa, 219,954 lines, sha256 5b0e48190ceb8da9648cfcc2871f4b08089ff4df64020770b14ac49072134b61.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice74_math_bits.gsa." Log check74_fresh.log (2 lines, 60cce2f4d4ce0972a9c701cb476d05bf44bf3024423b9baa1797e05d1d4fc617).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED — but NOT the usual 1009 raw: "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check74_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1). Reason: the stale 0.1.8 predates the .gsa frontend registration (landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the old binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Type Check Error: failed to verify types: Undefined call: go_errors_new_with_id (error.UndefinedVariable)". Log check74_single.log (2 lines, f5fd40c6ca7ee79165f7eec42193a9db409eac410b47904a9cd850cd98ba93c3). Reconciliation: `go_errors_new_with_id(msg: Vec<u8>, target_id: i64) -> *GosError` IS defined in the splice74 base (line 94, 380 hits, verified by grep on the box 2026-11-30); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/math_bits_body.gsa | 613 | a77fc3141f3cd1b05dab37f9ed2eb9d974dd77bf192dd88302781a9076bf401b |
| wave2/math_bits_demo.gsa | 2114 | 1568605cd5955ab53e36718d20f614bdc800de5321e9182f9b63b9c467318895 |
| wave2/math_bits.gsa | 2727 | 38db99bba652d518a16f05f27b6063de81792590c5ef0a8c9347563037f30f9f |
| wave2/assemble74.py | 20 | e699b68e7fb2efec4903528cb273c24dd229fb6bb50bbdab11516e2c3925e1b1 |
| wave2/build74_math_bits.py | 76 | 2787f5fbb99a938dcf749cf14783483632ec2f0b1b6413a3202676817a528b6d |
| wave2/run74_math_bits.sh | 41 | d291b14e9a5fa1d2049c0486c91c4c2cc0f997d34ef3d1814bb050837d2e284b |
| wave2/splice74_math_bits.json | 21 | 50d12600e1b3be0e7aab3bc5349869444b739f6fabe318f7571364ba10a59cbd |

Note: math_bits.gsa is the concatenation of body (613) + demo (2114) = 2727.
Assembled file reproduced on the box byte-identical to the local build
(same sha 38db99bb...). The splice74 json records base splice73
(217,227 lines, 122899f2...), math_bits (2727 lines, 38db99bb...),
out splice74 (219,954 lines, 5b0e4819...), transforms imports_dropped 0,
extern_dropped 0, ptr_rewritten 0 (no imports, no externs, no *GosError
locals in this package).

## Counts

- 49 public fns go_math_bits_* (all of Go's math/bits public surface):
  LeadingZeros/TrailingZeros/OnesCount/Len/RotateLeft/Reverse (uint +
  8/16/32/64), ReverseBytes (uint + 16/32/64; Go has no ReverseBytes8),
  Add/Sub/Mul/Div/Rem (uint + 32/64), const UintSize = 64.
- 16 internal helpers __go_math_bits_* (14 algorithm helpers + 2 literal
  constructors __go_math_bits_u64_lit/__go_math_bits_vec_u8_lit).
- 6 demo fns go_math_bits_demo_*; 72 total fns in math_bits.gsa.
- 6 result structs (GosMathBitsUnaryResult, GosMathBitsAddResult,
  GosMathBitsSubResult, GosMathBitsMulResult, GosMathBitsDivResult,
  GosMathBitsRemResult); 3 consts (UintSize, DIV_ZERO_ID 900437,
  DIV_OVERFLOW_ID 900438).
- Demos 6, 652 checks: unary64 64, unary_narrow 144, rotate_reverse 148,
  add_sub 100, mul_div_rem 160, roundtrip 36. Fail sites 653 (652 checks
  + 1 definition). Demo inputs are scalars (no tables file).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/math/bits/)

| file | lines | sha256 |
|---|---|---|
| bits.go | 599 | 694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2 |
| bits_test.go | 1347 | 4cfd1b20f33a9c6a892c08d25d2af0cb2767d8fe410531c9988801a1682d166b |

Go's math/bits is 2 files. The oracle files were sha-verified against the
box Go tree (backup entry 31.59.138.83). Local copies in
wave2-oracle/math_bits/ (8 files total).

## Python model + mimic + XCHECK

gen_cases_math_bits.py (164 lines, a983913c6d6b24e6f5a1b8b9fbeaa0d18dd31e9b5fb6d7c5bd4c2ee2ed7be31)
+ model_math_bits.py (539 lines, fe5b710a4dfdb0b2d4a0bfb1bd8bbf7f5cd9c7f7e5dd1c26e4f9bb7cafae0b7b)
+ mimic_math_bits.go (220 lines, c4f9dc5e4faa0a6d2da4c5beea0b0dfd3d70e6e6c1e5cd3d6cd37a1b0b27f4e9)
+ xcheck_math_bits.py (55 lines, 6f3fda8dc8f7ee46f9a0e08a5f0c8dbbb1fcd8fa1c7fbd5bfe7aafcd62d1f0e8b)
+ gen_math_bits.py (322 lines, 12d9930147b990f8e2bc9ec7ba1b1dcaec0c2d1bda80ddf5d2cfde5b9b47aae5)
+ cases_math_bits.json (3,706 cases, 49 ops, 5e2d0412bf6f7e85e2f62b6172c0de71436f45ded859d232933c8a61f4f7e4a9).

**MODEL-ALL-OK, 3,706 cases, 0 mismatches.** The model is first-principles
Python (big ints) PLUS a transliteration validation of the exact corpus
algorithms (limb-wise add/sub/mul, overflow-safe bit-loop div, binary-search
len, loop tz/ones/reverse, parameterized narrow rotate). Transliterations:
3,706 cases, 0 mismatches (re-run verified 2026-11-30 ~19:0x, same output
sha 5761b34da3c01d0b71a821a7eba92fd60d113391ea52ad37ee954bbfab2cc822).

**MIMIC-ALL-OK, 3,706 cases.** mimic_math_bits.go runs real Go 1.27.2
math/bits on the box; panics recovered per case and mapped to error ids.
24 div-zero cases, 42 overflow cases. mimic_out.json sha
87145877d78fd25464ceaa8eeb78fc305b369525ba804013cb2a57c8722c9ea5.

**XCHECK-ALL-OK, 3,706 cases, 0 mismatches** (model_out.json vs
mimic_out.json, re-run verified 2026-11-30 ~19:0x).

## Panics / target ids

- Panics: NONE live. Reserved from 77648 (77644-77647 reserved, unused).
- Target ids live: 900437 DIV_ZERO (Div/Rem y==0 — Go panics "integer
  divide by zero"), 900438 DIV_OVERFLOW (Div y<=hi, y!=0 — Go panics
  "integer overflow"). On error the corpus returns quo/rem 0 with the
  error set (encoding/binary 900419 precedent). 900429 stays unassigned.
- 23243 round-trips: N/A — math/bits has no marshal surface. Executed
  round-trip coverage = demo 6 composition checks (36 checks: unary
  results fed through Add/Mul/Div and back through unary ops).

## Deviations from Go (all deliberate, corpus-side)

- Div/Rem on error return 0 + error instead of panicking (Go panics;
  the corpus cannot panic — error ids 900437/900438 carry the signal).
- Add32 carryOut can be 2 (Go widens to u64; same value, documented in
  the corpus comment). Sub32 borrowOut is 0/1 via Go's bit trick (only
  defined for borrow 0/1 — the corpus keeps the contract).
- Mul64 uses Go's w0/t/w1/w2 limb decomposition with lo = x*y
  (wrapping); the naive w1&mask form is WRONG — caught by the model on
  the all-max case (x=y=2^64-1).
- Div uses an overflow-safe bit loop (no wrapping arithmetic anywhere in
  the corpus; all intermediates provably < 2^64). Narrow inputs are
  masked to width before every op.
- ReverseBytes has no 8-bit form (Go has none either).

## Fix iterations

- Corpus fix iterations: 0. The body + demo passed the fresh gosla check
  on the first full run.
- Model validation fixes (pre-corpus, 3): (1) the model's width detection
  for suffixed ops initially defaulted to 64 (1,219 mismatches) — fixed
  via op_width() suffix parse; (2) a parameterized narrow-rotate
  transliteration (t_rotl_w) was added and validated (0 mismatches);
  (3) a dropped `def t_add64` header was restored after an edit.
  None of these touched the corpus.

## Go semantics verified from box source (for the record)

- Add32 widens to u64 (carryOut can be 2); Sub32 borrowOut is 0/1 via bit
  trick (only defined for borrow 0/1); Div32: y==0 -> divide panic,
  y<=hi (y!=0) -> overflow panic; Rem32/Rem64 panic only on y==0;
  Mul64 uses w0/t/w1/w2 decomposition with lo = x*y (wrapping);
  divideError = "integer divide by zero", overflowError =
  "integer overflow" (runtime/panic.go).
- SLA facts used: hex u64 literals incl. 0xffffffffffffffffu64 work;
  variable shifts as `x >> (s as u64)`; `__go_b_eq` and
  `go_errors_error_string` exist in splice73; u64 `+`/`-`/`*`
  intermediates in this corpus are all provably in-range so no wrapping
  semantics are relied on.
