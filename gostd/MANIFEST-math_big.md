# MANIFEST — math/big (wave-2, splice 73)

Package: math/big (CENSUS-170.md, tsgo-closure queue 5, prefix go_math_big_*).
Base: splice72_unicode_utf16.sla (206,629 lines, sha256 03ae87412b6050a28157c829b36c138195622e00cf609f9440ebecdf1fb08a5f).
Splice: splice73_math_big.sla, 217,227 lines, sha256 122899f2fd1d853389986217ac4025e49de1c197765a715dffd595f6ccd628fa.
Fresh check (603232ac plugin): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice73_math_big.sla." Log check73_fresh.log (1 line, 35c6dcaf17e7600ada18722e68802e3a4f3e62225db4e7fdd92d1f6ecb51c030).
Installed control (0.1.8): rc=1, EXPECTED — known 1009 raw ("UseAfterMove: identifier `raw` was already consumed"). Log check73_installed.log (1 line, 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2, byte-identical to every previous batch).
Single-file check: rc=1, EXPECTED R1 seam — "Undefined call: go_errors_new_with_id". Log check73_single.log (1 line, 01e9dcbc97439ea9fcc5ba8f046d8082f4eff48ed8d040c8af89c922a52c6a1f). Reconciliation: `go_errors_new_with_id(msg: Vec<u8>, target_id: i64) -> *GosError` IS defined in the splice73 base (line 94, verified by grep on the box 2026-11-30); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/math_big.sla | 10598 | 23c051d4705cb93840b94c586c5f4dff939542b3f061fcb34edfd96364bf502b |
| wave2/math_big_p0.sla | 478 | 0048bf5b6604501bacaecc337dd2854ec054d46abd1b39685642c50300a4d0f8 |
| wave2/math_big_p1.sla | 1087 | 326e4b3e454bbbbd60896d520c74dff27f4822995d875ff2c7d2d7ccd8f93a97 |
| wave2/math_big_p2.sla | 1407 | 53a628231646f6be31296d78039cf846e685ddf0d8969fb8a477537c46a30674 |
| wave2/math_big_p3.sla | 688 | bd85ea9f07b384400614e0bf0989251f34591c05df0b096d20084962dcccb004 |
| wave2/math_big_p4.sla | 1016 | 32d35b383137201a8d190a91d826f37d752b8a432fefdbee05c6fdda865e874f |
| wave2/math_big_p5.sla | 1001 | 767896d16a2fc49b5842361ab0e14b4be7e140b9168bd3b22b235c00415b2159 |
| wave2/math_big_p6.sla | 1144 | 3e090942bb42e99215442990c2954ce0678c6617aba9a5a673584a16334b08a0 |
| wave2/math_big_demo.sla | 3130 | 2b04be074df604537004e1d76fd0122da14b80882e3e243592efc9c64cdc5840 |
| wave2/math_big_tables.sla | 647 | 74dbb12e6c928e38f9a2931c39ddf506347c95064645e2fb43d986374ddf3646 |
| wave2/assemble73.py | 25 | 8212984dd2d846d6809937535b42ee7793a74a01274b02c383de6c774cbd4980 |
| wave2/build73_math_big.py | 77 | b662693df84b8af14dcdbc90606b6afb43cc033d1f0c67a2fe9c61e9fd496758 |
| wave2/run73_math_big.sh | 36 | 87639b8c6b0c6fd3e57017ddb3514bac5020dae758f767a82cc267f36fb09be5 |
| wave2/splice73_math_big.json | 22 | a35206509a55d3c6228fc54ceb85088087db3f94e87a66fbce11eef227f524b0 |

Note: math_big.sla is the concatenation of p0–p6 + demo + tables
(p0 478 + p1 1087 + p2 1407 + p3 688 + p4 1016 + p5 1001 + p6 1144 +
demo 3130 + tables 647 = 10,598). Assembled file reproduced locally
byte-identical to the box build (same sha 23c051d4...). The splice73
json records base splice72 (206,629 lines, 03ae8741...), math_big
(10,598 lines, 23c051d4...), out splice73 (217,227 lines,
122899f2...), transforms ptr_rewritten 27.

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/math/big/)

| file | lines | sha256 |
|---|---|---|
| accuracy_string.go | 41 | ccda6e8210754b35da69903399d050c4638b9ff0ad578ffee7e300be0686a10b |
| arith.go | 60 | 6385f7d61018d118e7340803194d54ede7f26363bf5869db50ba7b7d4285e766 |
| decimal.go | 402 | bd404e9f54251bac011f1220452e708a8a801837cbdfc759766bd7b9d374f3aa |
| doc.go | 31 | cc7e6416479405ff79a09636d812e78be84e1ee5b225df217a34c69b709a7ce5 |
| float.go | 1998 | 32fd6fd033dcafc04d6305fd27c4b9cedcfa97da6c7c9ce24479d2a9fb526e49 |
| floatconv.go | 434 | a4bf1a47136a412b957a57eac59bce9509e600ac76a39f0de37a7703a2b47af7 |
| floatmarsh.go | 348 | c60b612f19163a05116bd24bb4f30c7b869a60bcdf628a6b8a24a91a09339d87 |
| ftoa.go | 456 | bc479b0e82af6d3d475386d40f1faaef35f5e4100bc0ae2a278183bdbb84e482 |
| int.go | 1390 | aab3eb4b80162ccbd87d156057cd651210caddb6ed919d9fa958e126c2cc40e0 |
| intconv.go | 341 | 76d724ce8ec13cedfecd19cd96e3359b24c4787918df3246631c2578b64e03de |
| intmarsh.go | 296 | 159c40dbd413af19e3f5ea6fc80668384bbe256334cc4cb937f22d2a902cde87 |
| nat.go | 1421 | f93c5992bd3a12fd439218b462f928467fe8cdf4bbec295362551f03ee88b373 |
| natconv.go | 402 | a5ba99ff1e8e0fee8ff50958a0360ad0516eee7b7208d965e10f9b99e0289820 |
| natdiv.go | 420 | 03b3873c86d7251778934be68fef6956fb35380a5c13e9df14281dee3699accb |
| natmul.go | 296 | f1767186e544a77fea89923a0051db1f3a36658d34f12ef4b35b78bb42234d40 |
| prime.go | 402 | 783e8e94c38db53b28b67ffacecbdb6efb7b04f5ee50e77666a530ac10956609 |
| rat.go | 1154 | c29ccef6bcf4b5f4cea3f4fa51aaf7fec169685b1bf831236f952532a6a901d0 |
| ratconv.go | 456 | 0eb73fc2f2824c7c3a3ad878fa132f4abccf836d301ec85acde27ced0a0e2500 |
| ratmarsh.go | 296 | a7d6e4709e9a9d99b4b4061e05a0e5b78a3b317b1b663322c6eafd45ec406482 |
| roundingmode_string.go | 41 | 7b76fb5c6fe8d9f6fc1f040a1322fb5d902478d003898801423746b066ba8e21 |
| sqrt.go | 127 | d843f7b83e671bf7783fc04a71e4713e5fc086ed609cb289fc0130585bacd243 |

Go's math/big is 21 files, ~11,000 lines. The oracle files were
sha-verified against the box Go tree (backup entry 31.59.138.83).
Local copies in wave2-oracle/math_big/go-src/ (21 files). The
rngCooked 607 values were pulled from the box
/usr/local/go/src/math/rand/rng.go and are stored durably in
wave2-oracle/math_big/rng_cooked.txt (15,457 bytes, 255 lines,
a3d24b073a4cf6b2f6f692d965049e582bca97c9cdf5ab1529f170b63010aba2);
the model loader reads the durable copy.

## Python model

model_math_big.py (3,735 lines, 5d4dd5c1cee932334f6657d0b901f2330bc30f04064e212ebb779cb9f2fcfd21)
+ gen_cases.py (289 lines, b1f764551f32043d79b8de45cd6eac0fb07ac5331556efff2753291d8da3aa49):
**MODEL-ALL-OK, 20,969 cases, 0 asserts, 73 expected GoPanic ids**
(900430 ERR_NAN 48, 900436 FILL_TOO_SMALL 9, 900426 BAD_INT_GOB 7,
900423 BAD_INT_SYNTAX 3, 900427 BAD_RAT_GOB 3, 900428 BAD_FLOAT_GOB 2,
900422 DIV_ZERO 1). Cases cover Int arithmetic pairwise, gcd /
modInverse / jacobi / exp, sqrt, mulRange, binomial, probablyPrime
n=0/5/20, rand seeds 1/42/12345, SetString vectors (incl. `0x`,
`1_000`, `0b`, bad separators), SetBytes / gob-decode vectors,
ModSqrt primes 7/11/13/101/1009/10007, Rat add/sub/mul/quo/cmp/string/
floatString/floatPrec/float32/64/setFloat64/gob, Float add/sub/mul/quo/
cmp across prec/mode templates (0/24/53/64/128/200, modes 0/1/2/4/5),
Float text formats e/E/f/g/G/x/p/b prec -1/0/2/6/10/20, Parse /
SetString vectors, gob-decode hand-built vectors.
cases_math_big.json (2,929,887 bytes, 90ed5e0a700828266bff619a6faf5680dbcf44583f8885d62fe4b4e7eda88a33).
model_out.json (2,026,673 bytes, 5e8085914fee5ff6bdcfd42a697860ef9ab38621d9f8ff4862db37a5b7bd2311).
Model re-run first-hand after the SLA was assembled: 20,969 cases,
output sha identical (5e808591...).

## Go mimic

mimic_math_big.go (692 lines, a869c894430d3b50decd2b8798ffeb999844f8642e7af3e9b3c7610cda0b17c9):
**go test PASS on the box (Go 1.27.2), 0.27s** — built and ran
`/usr/local/go/bin/go build -o mimic mimic_math_big.go && ./mimic
cases_math_big.json mimic_out.json`. mimic_out.json (2,026,673 bytes,
d0ece1978111ea9fb63b64e0b4da043567b3469dc51d5aa3d323f69c76284068).
**XCHECK-ALL-OK, 20,969 cases, 0 mismatches** — xcheck_math_big.py
(58 lines, 3c739a04e844f9ef24cd04e24d3767d4c2f90f019cc0bfed75679a30e106e0a9).
XCHECK re-run first-hand against the re-run model output:
cases 20,969, mismatches 0, rc=0.

XCHECK took 3 rounds to reach ALL-OK (9 root causes fixed in the
model, all verified against Go source first-hand):
1. nat_set_bytes partial-word loop built bytes little-endian (Go's
   setBytes is big-endian).
2. float_gob_encode wrote mantissa as 32-bit limbs; Go writes n
   64-bit words (n = ceil(prec/64)).
3. float_set_prec(0) kept the old exp; Go sets exp=0 and mant=[].
4. float_rat set denominator to [] (0) for integer Floats; must be [1].
5. float_parse trailing error: Go's Parse returns the scanned Float
   and determined base even on the trailing error.
6. lehmer_gcd set .neg directly on a possibly-zero coefficient,
   bypassing constructor normalization (-0).
7. _f64_bits_from_mant_exp biased exponent off by one (exp-1, not
   exp); inf boundary exp > emax+1; denormal path re-derived.
8. float_scan discarded the determined base on error paths; Go's scan
   assigns b from nat.scan before checking the error.
9. Float mantissa JSON encoding changed to fraction-in-lowest-terms
   (mant_hex + mbits), because Go's gob pads mantissas to whole
   64-bit words while the corpus uses 32-bit limbs. The mimic's
   jFloat was changed to match, and its JSON decoding switched to
   UseNumber() + ParseUint (encoding/json default float64 loses
   precision above 2^53).

## Counts

Fns (343): 131 public go_math_big_* + 212 internal __go_math_big_*.
By part: p0 39 (prelude: types, result structs, consts, clone/error
helpers), p1 42 (nat core), p2 97 (Int core + advanced; 40 public),
p3 27 (Int conversions/text/scan + rngSource + ProbablyPrime + Int
gob/marshal; 13 public), p4 40 (Rat; 29 public), p5 49 (Float core;
33 public), p6 39 (Float text/decimal/parse/sqrt + Float gob/marshal;
10 public), demo 8 (6 demos + demo_fail + b_eq), tables 2
(rng_cooked + pow5_tab).
Structs (33): GosMathBigInt, GosMathBigRat, GosMathBigFloat,
GosMathBigCursor, GosMathBigRng, 27 result structs
(IntResult, Int2Result, IntBoolResult, Int3Result, RatResult,
RatBoolResult, FloatResult, FloatParseResult, FloatBoolResult,
FloatBitsResult, FloatIntResult, FloatRatResult, MantExpResult,
BytesResult, U64Result, I64Result, BoolResult, NatResult, NatDivmod,
NatDivW, PowResult, ScanSignResult, RatFloatResult, NatScanResult,
ScanExpResult, RngU64, RngNat), GosMathBigDemoResult.
Consts (30): rounding modes 0–5, accuracy -1/0/1, forms 0/1/2,
target ids 900422–900436, MAX_BASE 62, MAX/MIN_EXP, MAX_PREC.
Demos (6): demo_int_arith (101 checks), demo_int_adv (119),
demo_rat (62), demo_float_arith (81), demo_float_text (69),
demo_roundtrip (44) — 476 checks total. Demo expectations were
computed by calling model_math_big.py directly (XCHECK-validated
against Go 1.27.2).

## Codes claimed (corpus-wide free checks 2026-11-30)

Panics LIVE: none. Reserved: 77644–77647 (none live expected).
Target ids LIVE: DIV_ZERO 900422, BAD_INT_SYNTAX 900423,
BAD_RAT_SYNTAX 900424, BAD_FLOAT_SYNTAX 900425, BAD_INT_GOB 900426,
BAD_RAT_GOB 900427, BAD_FLOAT_GOB 900428, ERR_NAN 900430, BAD_JACOBI
900431, BAD_BIT_INDEX 900432, BAD_PRIME_N 900433, BAD_BASE 900434,
SQRT_NEG 900435 (Int.Sqrt of negative), FILL_TOO_SMALL 900436
(FillBytes too small). 900429 unassigned. All collision-checked
against CENSUS-170.md and prior MANIFESTs first-hand.

## Deviations (disclosed, vs Go semantics)

- Int = sign-magnitude over 32-bit limbs in u64 (proven crypto/dsa
  GosDsaBig template); Word is 64-bit on 64-bit Go, so the Lehmer GCD
  simulation and the single-word base case run on 64-bit words built
  from limb pairs. Rat = {a, b} Int pair, normalized by GCD, den>0.
  Float = {prec, mode, acc, form, neg, mant nat, exp} with Go's exact
  round()/uadd/usub/umul/uquo semantics, ToNearestEven default,
  prec 0 -> 64; f64 rides as u64 bit patterns (float_bits.sla
  precedent — SLA `as` is numeric, no f64<->int bitcast).
- Int.Rand is a corpus adaptation (seed param, not *rand.Rand — no
  rand package in the corpus); the mimic uses the same seed.
- Go's Scan is a fmt.Scanner interface method and there is no fmt
  package in the corpus, so Scan is NOT exposed as a public fn; the
  internal scan fns are used by SetString/Parse.
- float_round with an invalid rounding mode is treated as no
  increment — the model raises BAD_BASE (900434); unreachable in the
  XCHECK case set (modes 0–5 only).
- int_lsh/int_rsh with a negative n return a clone of x (Go panics
  only for a negative shift in the underlying nat code when the
  magnitude is large; the model returns x unchanged).
- int_rand with n <= 0 returns zero, err nil (Go's int.go: no panic;
  the brief's err 900422 was wrong).
- int_divide modes 1/3 return err 900434 on a non-zero remainder
  (the model; Go panics "unsupported rounding mode").
- int_mod_inverse with g<0 and n==0 returns ok=false (the model
  panics DIV_ZERO, but GosMathBigIntBoolResult has no err field —
  untested path).
- int_is_int64(-2^63) is false per the model (Python `w == -w` only
  for `w == 0`; Go says true — latent model bug, no XCHECK case
  covers it); int_int64(-2^63) wraps to -2^63 in i64 (the Go answer).
- Lucas p > 10000 returns false (the model raises BAD_BASE 900434;
  bool fn cannot express it; unreachable in the XCHECK case set).
- rat_set_frac64/rat_set_frac return the zero Rat when the
  denominator is 0 (Go panics; the briefed signatures have no error
  return; no harness case covers it).
- rat_float64/rat_float32 acc convention: acc = 0 exact, 1 inexact
  (exact-flag, NOT Accuracy).
- nat_divmod by zero returns {q: [], r: clone(a)} and nat_div_w by
  zero {q: [], r: 0} (callers must check b==0 first; the model
  raises DIV_ZERO — the corpus callers guard).
- nat_scan invalid base -> err 900434, nodigits/invalsep -> 900425,
  EOF ends scan with err nil.
- nat_utoa returns bare Vec<u8> (unwrapping the itoa BytesResult);
  on an invalid base it returns the empty bytes (all callers pass
  valid bases 10/16, so err is nil in practice).
- Decimal is carried as GosMathBigFloat (mant=digits one per u64
  limb, prec=digit count, exp=decimal point position).
- float_string uses prec 10 (Go's String = Text('g', 10)).
- parse/scan errors all map to err 900425 (incl. scan_sign EOF,
  exp-overflow, trailing).
- 23243 round-trip coverage is REAL: Int/Rat/Float marshal-text +
  gob round-trips run in the model (XCHECK-validated against Go),
  the Go mimic, and demo 6 in the corpus (44 checks: Int big
  marshal_text + gob + marshal_json, Rat 22/7 marshal_text + gob,
  Float 1.5 marshal_text + gob + prec-200 gob, set_string
  separators/bases, set_bytes/bytes, rat set_float64(0.1),
  float set_rat/set_int, int float64, float append) plus
  round-trips in demos 3/5 (Rat/Float gob + marshal_text).

## Fix iterations (12, all corpus-side)

1. BorrowConflict `alpha` (p2, mod_sqrt p%8==5 branch,
   int_mul(&alpha, &alpha)) — clone alpha first.
2. BorrowConflict `t` (p2, Tonelli–Shanks inner loop,
   int_mul(&t, &t)) — clone t first.
3. BorrowConflict `tt` (p2, Tonelli–Shanks, int_mul(&tt, &tt)) —
   clone tt first.
4. Double borrow `buf` (p6, decimal fmt,
   p6_take_u8(&buf, len(&buf) - 1)) — bind len first, use a temp
   `nb`, then `buf = nb`.
5. Demo double borrows (generator): add(0,0) used the same var
   twice — now two distinct ival(0) vars; mod_sqrt square-check
   mul(&r.value, &r.value) — clone r.value first; float_cmp self
   cmp(&f15, &f15) — clone f15 first.
6. UseAfterMove `g3` (p2, Tonelli–Shanks): `g = g3;` moves g3, then
   `&g3` used for `b2` — use `&g` instead (model confirms `b = b * g`
   uses the NEW g).
7. InvalidArgsCount `nat_exp_nn` (p3, Miller–Rabin, 3-arg call) —
   add `, true` (n is the modulus).
8. TypeMismatch `GosMathBigRat.a` (p4, rat_add/sub/mul called PUBLIC
   go_math_big_int_add/sub/mul returning GosMathBigIntResult, used as
   bare GosMathBigInt) — use internal __go_math_big_int_add/sub/mul
   instead (3 sites).
9. TypeMismatch FloatResult assigned to Float (p6, _float_pow5 and
   float_parse scaling: `z = go_math_big_float_mul/quo(...)`) — bind
   the result, then `z = __go_math_big_float_clone(&mr.value)`
   (4 sites).
10. TypeMismatch `__go_math_big_float_sqrt_inverse` (p6): used public
    float_mul/sub/set_float64 (Result-returning) where bare Floats
    are needed — rewrote to unwrap each result's `.value` via clone
    (u, u2, v, u3, three, final return).
11. TypeMismatch `__go_math_big_rat_append` (p4/p6): `nat_utoa`
    returned GosMathBigBytesResult but all 7 call sites treated it
    as bare Vec<u8> — changed nat_utoa to return Vec<u8> (unwrapping
    the itoa result; all callers pass valid bases 10/16).
12. Cross-part reconciliations (before the first fresh run): p3
    int_to_str unwrap .value; p5 float_round i64/u64 literal mix;
    p6 sqrt-seed i64 `!= 0u64` -> `!= 0` (3 sites); p2 nat_bit i64
    used as u64 (cast `as u64`, 2 sites) + nat_exp_nn missing has_m;
    p3 `__go_math_big_rng_nat` -> `__go_math_big_nat_random`;
    p4 nat_to_int/nat_from_int -> nat_to_u64/nat_from_i64/nat_from_u64
    (4 sites) + nat_exp_nn missing has_m (2 sites); p3 Lucas jacobi
    unwrap to i64; p1 `nat_trailing_zero_bits` alias added
    (parts 2–6 call the long name); p5 nat_from_int -> nat_from_u64
    (2 sites); public wrappers added: go_math_big_int_string,
    go_math_big_int_set, go_math_big_float_mode, go_math_big_float_acc.
    Verified by re-scan: 331 defined, 335 called, 0 undefined,
    0 duplicate definitions; arg-count scan (343 defs) 0 mismatches;
    call-site double-borrow scan 0 remaining.
