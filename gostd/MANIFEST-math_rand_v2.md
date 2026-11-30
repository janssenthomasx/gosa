# MANIFEST — math/rand/v2 (wave-2, splice 75)

Package: math/rand/v2 (CENSUS-170.md, tsgo-closure queue 6 second package,
prefix go_math_rand_v2_*). Depends on the landed math/bits helpers
(go_math_bits_mul64/add64/leading_zeros64) in the base splice.
Base: splice74_math_bits.gsa (219,954 lines, sha256 5b0e48190ceb8da9648cfcc2871f4b08089ff4df64020770b14ac49072134b61).
Splice: splice75_math_rand_v2.gsa, 222,217 lines, sha256 cd8208c126d62c6070a4ff8fa00d0315594ab03587f82cd0612326aaa50bb910.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice75_math_rand_v2.gsa." Log check75_fresh.log (2 lines, 49f834e23c0fbfeeb8eeec7dd7d86088abb234547807d13eb4d23cfc40084565).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED — "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check75_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1). Reason: the stale 0.1.8 predates the .gsa frontend registration (landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the old binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Type Check Error: failed to verify types: Undefined call: go_math_bits_mul64 (error.UndefinedVariable)". Log check75_single.log (2 lines, 0eb83ce15791ffcb4c666ffacb167a16214069b917688bcc967e9fdaa8a1e623). Reconciliation: `go_math_bits_mul64(x: u64, y: u64) -> GosMathBitsMulResult` IS defined in the splice75 base (line 217812, verified by grep on the box 2026-11-30; leading_zeros64 at 217620, add64 at 217778); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/math_rand_v2_body.gsa | 883 | e23f59d70bb608e72ca045ac0ca3074d81191b0dcedbf106a5b7396ce3a35b9d |
| wave2/math_rand_v2_demo.gsa | 1380 | dd0702fce84f6066bebc8c3a6d31503bad253ad8f87037caf1c7fa07c14ab590 |
| wave2/math_rand_v2.gsa | 2263 | 96b155f98f77c674292f685222263b375dd4ce09aa07e29d2976dd0ec23c89c4 |
| wave2/assemble75.py | 20 | 15eb3309fbc91f449f9856112ef15704d99bf83815de297f276f5502a278942e |
| wave2/build75_math_rand_v2.py | 76 | b74558e948f130057bff271dfc650d6d3b042b71a1bf59cf7bc47879e1ff6bf3 |
| wave2/run75_math_rand_v2.sh | 41 | 36b3c3485ffdbb9d84c991a55bcb2f6ff1106aebc72ad9934f1413ec87b9bcd7 |
| wave2/splice75_math_rand_v2.json | 21 | 6483fbddad237638d696f3fb9851cd7050d242ec51fc24b3689cc6c0d4d6dc75 |

Note: math_rand_v2.gsa is the concatenation of body (883) + demo (1380) = 2263.
Assembled file reproduced on the box byte-identical to the local build
(same sha 96b155f9...). The splice75 was also rebuilt locally from the
same inputs and reproduces the box splice byte-identically (cd8208c1...).
The splice75 json records base splice74 (219,954 lines, 5b0e4819...),
math_rand_v2 (2263 lines, 96b155f9...), out splice75 (222,217 lines,
cd8208c1...), transforms imports_dropped 0, extern_dropped 0,
ptr_rewritten 0 (no imports, no externs, no *GosError locals in this
package).

## Counts

- 24 public fns go_math_rand_v2_* (PCG new/seed/uint64; ChaCha8
  new/seed/uint64; Rand new_pcg/new_chacha8/uint64/int64/uint32/int32/
  int/uint/float64/float32/int64n/uint64n/int32n/uint32n/intn/uintn/
  perm/shuffle).
- 30 internal helpers __go_math_rand_v2_* in the body (8 literal
  constructors, clone_u64_vec, pad_seed, u64_le, qr, block_words,
  chacha8_block, chacha8_clone/init/refill/next/uint64, pcg_next,
  pcg_uint64_parts, pcg_seed_parts, rand_clone/to_chacha8/from_chacha8/
  uint64/uint64n/int64n, f64_bits, f32_bits).
- 6 demo fns go_math_rand_v2_demo_* + 5 demo helpers (demo_fail + 4 seed
  builders); 65 rand_v2 fns total in splice75 (24 public + 30 internal
  + 6 demo + 5 demo helpers, verified by grep on the box).
- 19 result structs (GosMathRandV2PCG, GosMathRandV2ChaCha8,
  GosMathRandV2Rand, GosMathRandV2QrResult, GosMathRandV2BlockResult,
  GosMathRandV2PCGU64Result, GosMathRandV2ChaCha8NextResult,
  GosMathRandV2ChaCha8U64Result, GosMathRandV2RandU64Result,
  GosMathRandV2RandI64Result, GosMathRandV2RandF64Result,
  GosMathRandV2RandF32Result, GosMathRandV2RandU64NResult,
  GosMathRandV2RandI64NResult, GosMathRandV2RandPermResult,
  GosMathRandV2RandShuffleResult, GosMathRandV2DemoResult); 2 consts
  (ERR_INVALID_N 900439, ERR_SHUFFLE_NEG 900440). The Rand struct is
  FLAT (kind + PCG hi/lo + ChaCha8 buf/seed0-3/ci/cn/cc) so the state
  threads through result structs with exactly one Vec to clone.
- Demos 6, 200 checks: pcg 26, chacha8 41, rand_int 48, rand_n 27,
  rand_float 16, rand_perm_shuffle 42. Fail sites 201 (200 checks + 1
  definition). Demo inputs are scalars and small literal vectors (no
  tables file). The demo expected values are the model outputs
  (XCHECKed against real Go); the demos are the executed round-trip
  coverage for 23243.

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/math/rand/v2/ + internal/chacha8rand/)

| file | lines | sha256 |
|---|---|---|
| rand.go | 379 | 8b097f91d5db88095c9ce8d52b0b5192827ede1ed3fbd1ed3aa0dfa5a717d558 |
| pcg.go | 106 | 6ebd291420193e3d127c3c5bc46e7b3ee99eb5db6c3729e3ac9786c912a0ffa5 |
| chacha8.go | 115 | 5ef2db8fe067f08142bd5867b0f7a27e5b2fd0f20178971d766d1fe4324460c6 |
| exp.go | 222 | 1962b9394fb390cdbbba401ca7bb6c0e10b8597d095890ec6421811d18ff2f23 |
| normal.go | 157 | 355b9570ff06ec4825b4fb8a447e71208ac38ecacde0c289f88bf524fd85fa89 |
| zipf.go | 77 | ee4616e17c8b1d7ff33229b075f2e73c369307be02258f173393508cb2db0357 |
| chacha8rand.go (internal) | 170 | 6c460d84955fac536cbe55935c19d6c3df77b25122018013fab90c7f78731698 |
| chacha8rand_generic.go (internal) | 235 | 3202dcb9bb0750e7ec3ecff529a09331a9145a090a8c3b5fed57ff5c34e602b2 |

Go's math/rand/v2 is 6 files + the internal/chacha8rand generic block
(amd64 asm must produce identical streams — XCHECK confirms it does).
The oracle files were sha-verified against the box Go tree (VPS2 entry
31.59.138.83). Local copies in wave2-oracle/math_rand_v2/ (16 files
total, incl. the 8 Go sources above).

## Python model + mimic + XCHECK

gen_cases_math_rand_v2.py (114 lines, cfcfcfa61381e8ca1cde69b49f29b2c4f8ed94c297b830dfffdcbc18a479cd17)
+ model_math_rand_v2.py (370 lines, 31659385d02f61958c899d979fc23cdfb4752a4e9e9c3c0ae37f7da0fa5b2f7d)
+ mimic_math_rand_v2.go (224 lines, 4656592abb3ca3eaf03fcc2be6e71b0ee3ce059784f4d5808b2e989b25aa5c56)
+ xcheck_math_rand_v2.py (25 lines, 3a16614e0e3c1ce718a616c96b04a1404a299b1ad382828423a32c6f84af9f0e)
+ gen_body_math_rand_v2.py (731 lines, 3c30fd4bba432a50231e208a38806f1353a7e267a3ec2a63df9b1d984e6c92ae)
+ gen_demo_math_rand_v2.py (379 lines, 67b81794733bb41eecb47c3cfd2e16a82e8bf9168596fdc040456e869c87e839)
+ cases_math_rand_v2.json (228 cases, 4073a43cb04690fcf37055f919a3ece93d02898b385d0cfbb86f5502c2d40bc4).

**MODEL-ALL-OK, 228 cases, 2,966 values, 0 mismatches.** The model is
first-principles Python (PCG 128-bit state via big ints, DXSM output,
ChaCha8 quarter-rounds + block/feed-forward + refill/reseed state
machine, Lemire multiply-high with the no-wrapping thresh formula,
float bit construction) PLUS a transliteration validation of the exact
corpus algorithms (the corpus helpers are the same shapes, verified
case by case).

**MIMIC-ALL-OK, 228 cases, 2,966 values.** mimic_math_rand_v2.go runs
real Go 1.27.2 math/rand/v2 on the box; panics recovered per case and
mapped to target ids (900439/900440). mimic_out.json sha
087e45217a8ded71b3a3110b64a63fd11780dbc3dcc9ff639a7846bc9135d51e.

**XCHECK-ALL-OK, 228 cases, 2,966 values, 0 mismatches**
(model_out.json 737012b7e0542b7cbd82b9b7ad137dfaead0f51b0728ad9200c30791425d6412
vs mimic_out.json). PCG/ChaCha8 streams match Go bit-for-bit for fixed
seeds, including the 140-output ChaCha8 long stream (refill at 32,
reseed after 124 outputs) and the uint64n rejection territory
(n near 2^63, n = 2^64-1).

## Panics / target ids

- Panics: NONE live. Reserved from 77648 (77644-77647 reserved, unused).
- Target ids live: 900439 INVALID_N (IntN/Int64N/Int32N n<=0;
  UintN/Uint64N/Uint32N n==0 — Go panics "invalid argument to <Fn>"),
  900440 SHUFFLE_NEG (Shuffle/Perm n<0 — Go panics "invalid argument
  to Shuffle" / makeslice "len out of range" for Perm). On error the
  corpus returns value 0 (or an empty Vec for Perm) with the error set
  and the Rand state unchanged (900419 precedent). 900429 stays
  unassigned.
- 23243 round-trips: N/A — math/rand/v2 has no marshal surface in the
  corpus (PCG/ChaCha8 MarshalBinary deliberately not ported). Executed
  round-trip coverage = the 200 demo checks, incl. demo 6 determinism
  (two Rands from the same seed agree on the first 4 uint64s) and the
  140-output ChaCha8 long stream with the refill/reseed crossings
  checked at indices 31/32 and 123/124/125/139.

## Deviations from Go (all deliberate, corpus-side)

- ExpFloat64, NormFloat64, Zipf, N (generic), ChaCha8.Read,
  MarshalBinary/UnmarshalBinary/AppendBinary (PCG + ChaCha8), and all
  top-level auto-seeded functions are NOT ported. Reason: SLA has no
  f64 type; Exp/Norm/Zipf need math.Log/math.Exp + f32 ziggurat
  arithmetic (a soft-float library, a future line, not a corpus
  defect). The top-level functions are auto-seeded (non-deterministic)
  and cannot be oracle-checked. Go's math.Log/math.Exp on amd64 use
  assembly (log_amd64.s transcribes log.go's algorithm with the same
  constants — SSE2 ops are IEEE, so bit-identical to pure Go in
  principle; exp_amd64.s is SLEEF-based with FMA/non-FMA paths — may
  differ from pure-Go exp.go by 1 ulp; Exp only affects accept/reject
  decisions, never returned values).
- Out-of-range N / negative Shuffle/Perm return error 900439/900440
  instead of panicking (Go panics; the corpus cannot panic).
- Shuffle takes a Vec<u64> and returns the shuffled Vec<u64>: Go
  takes a swap closure (i, j int) which SLA cannot express; the index
  sequence is Go's Fisher-Yates (j = Uint64N(i+1)) bit-for-bit.
- ChaCha8 seed arrives as Vec<u8>; shorter than 32 bytes is
  zero-padded, longer is truncated to 32 (Go takes a fixed [32]byte).
- Float64/Float32 are returned as u64 bit patterns (SLA has no
  f64/f32); the construction is Go's exact formula (low 53 / low 24
  bits of the draw — the `<<11>>11` / `<<8>>8` shifts clear the TOP
  bits, they do NOT take the high bits).
- PCG next() uses the landed go_math_bits_mul64/add64 helpers for the
  128-bit multiply-add (no wrapping reliance); DXSM uses Mul64 .lo
  (exact wrapping multiply). ChaCha8 words are u32 values carried as
  u64; every u64 op is provably in-range (sums < 2^33, shifts < 2^48,
  buf assembly < 2^64) except the Mul64/Add64 helpers, which are
  exact by construction.

## Fix iterations

- Corpus fix iterations: 1. (1) First full run: fresh gosla check
  rc=1, "checkExpr failed at node tag binary_expr (error.TypeMismatch)"
  with no location. Root cause: `if n & (n - 1u64) == 0u64` — `&`
  binds LOOSER than `==` in SLA, so it parsed as
  `n & ((n - 1u64) == 0u64)` (u64 & bool). Fixed to
  `if (n & (n - 1u64)) == 0u64` in the generator + body; re-ran
  run75, fresh check rc=0 PASS. (The writer rule "write
  `(bb & 1) == 1`" is in the parent's memory; the generator was
  written before that rule was re-checked.)
- Corpus design fix (pre-check, caught by reading the model against
  Go): the ChaCha8 round structure is column rounds EVERY round plus
  diagonal rounds only on odd rounds (4+8+4+8 = 24 qr per block), NOT
  alternating column/diagonal (16 qr). The first generator draft had
  the 16-qr shape; it was corrected before the first check run by
  comparing against the model (which XCHECKs 0 mismatches vs Go).
- Model validation fixes (pre-corpus, 4): (1) the model's Float64
  used m = x>>11 (top 53 bits); Go keeps the LOW 53 bits
  (`<<11>>11` clears the top 11) — XCHECK failed on 5 float64 cases,
  fixed to m = x & (2^53-1), XCHECK 0 mismatches; (2) the mimic's Go
  struct had two fields tagged `json:"seed2"` (encoding/json ignores
  both on conflict) — renamed to distinct tags; (3) case "n" was
  emitted as a JSON number for rand_perm/rand_err but the mimic struct
  declared it string — gen now emits "n" always as a string;
  (4) intn/int64n n-lists wrongly included 2^63+1, 2^63+3 (do not fit
  Go int) — removed from signed lists (kept for unsigned); Perm(-1)
  panics with "makeslice: len out of range" — errID mapping extended.
  None of these touched the corpus. (5) XCHECK itself crashed on a
  nil-vs-[] mismatch for empty perms (mimic emitted null, model []);
  fixed by initializing vals to []string{} in the mimic and
  normalizing None to [] in xcheck.

## Go semantics verified from box source (for the record)

- PCG: 128-bit state (hi, lo), next = state*mul+inc mod 2^128
  (mulHi 2549297995355413924, mulLo 4865540595714422341,
  incHi 6364136223846793005, incLo 1442695040888963407); Seed: state
  (0,0), next(), add seed1/seed2 with carry, next(); DXSM output
  (cheapMul 0xda942042e4dd58b5).
- ChaCha8: state buf [32]u64, seed [4]u64, i, n, c; Init block counter
  0; Refill c+=4, reseed from buf[28..31] at c==16, n=28 when c==12
  (124 outputs per reseed cycle); block = 4 ChaCha blocks of 16 u32
  words (constants "expand 32-byte k", seed words, counters, zeros),
  4 rounds (column always, diagonal on odd), feed-forward add-back on
  words 4..11 only, buf[2k]/buf[2k+1] from word pairs.
- Rand.uint64n: Lemire multiply-high with rejection; power-of-two n
  masks; thresh = (2^64-n)%n computed as ((2^32%n)^2)%n.
- Rand.Float64: float64(Uint64()<<11>>11)/(1<<53) — LOW 53 bits.
  Rand.Float32: float32(Uint32()<<8>>8)/(1<<24) — LOW 24 bits of the
  top 32 bits. Rand.Int64: Uint64() & (1<<63-1). Rand.Int32:
  Uint64()>>33. Rand.Uint32: Uint64()>>32. Perm: Fisher-Yates with
  j = Uint64N(n-i), swap m[i]/m[i+j]. Shuffle: j = Uint64N(i+1),
  swap(i, j), i from n-1 down to 1.
- SLA facts used: parameter reassignment works; large decimal u64
  literals incl. 2^64-1 work; `as` casts (i64<->u64, u8->u64) work;
  Vec index read/write with computed i64 indices works; struct
  literals with Vec fields work; `while` closes with bare `}`, `if`
  as a statement takes `};`; `&` binds looser than `==` (parenthesize
  bitwise tests); `len(&v)` works on owned Vecs; partial field moves
  out of result structs work when the struct is not used after.
  (All probed first-hand with a gosla check probe, rc=0, before the
  corpus was written.)
