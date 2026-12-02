# MANIFEST — net/netip (wave-2, splice 84)

Package: net/netip (CENSUS-170.md, tsgo-closure queue, prefix
go_netip_*). Depends on the landed errors/strings/math-bits helpers in
the base splice (go_errors_*, go_strings_index_byte, go_math_bits_*,
go_bytes_clone, GoConvU64/GoConvI64 result structs).
Base: splice83_rebuilt.gsa (270,826 lines, sha256 1842a4d4320798f9f3b49a13c1bdaaf9090578a4b0188ff476644b1eff86e3d3).
Splice: splice84_netip.gsa, 279,478 lines, sha256 2e097b474209a480b0c957b7d51c1bdc3d136f373a72b49fe1ae223a8f5bd4a0.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla
Compiler: Successfully parsed and verified syntax and types of
splice84_netip.gsa." Log check84_fresh.log (2 lines,
5ec14a048ef476d014e1029d07ae41e798bdec798989d0858e386e3fd206df28).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED —
"error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns
.gsa files; install a language frontend plugin for .gsa sources (dev
mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log
check84_installed.log (1 line,
23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1).
Reason: the stale 0.1.8 predates the .gsa frontend registration
(landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only
in the fresh 603232ac plugin, which gosla check uses. This is the
expected result for a .gsa file under the old binary, not a corpus
defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam —
"Type Check Error: failed to verify types: Undefined call:
go_errors_new_with_id (error.UndefinedVariable)". Log
check84_single.log (2 lines,
f5fd40c6ca7ee79165f7eec42193a9db409eac410b47904a9cd850cd98ba93c3).
Reconciliation: `go_errors_new_with_id(msg: Vec<u8>, target_id: i64)
-> *GosError` IS defined in the splice84 base (line 94, verified by
grep on the box); the netip body calls it (via the __go_netip_err_*
helpers); the single-file check has no access to sibling-defined
helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/net_netip_body.gsa | 1929 | 9509cf34fc55dfd574c6ae2e6e72036f60a2f256749bab5159253731b0d842fb |
| wave2/net_netip_demo.gsa | 6723 | db76c9ba4bb2302d24780068c8d0fadb167a047cfa8627f9ba8b43dfe0d84390 |
| wave2/net_netip.gsa | 8652 | 1aaf8b2e1015a5efadb1eaf657b27089877c9ba3e56c269fb64c05682258438f |
| wave2/assemble84.py | 20 | f759f5d484e0 |
| wave2/build84_netip.py | 76 | ca036c0e325f |
| wave2/run84_netip.sh | 30 | 56a9714aeda5 |
| wave2/splice84_netip.json | 21 | 9ec785464ad003fff30fdcd4a43c9fe339cfce7988a88bc145f330972665b28e |

Note: net_netip.gsa is the concatenation of body (1929) + demo (6723)
= 8652. Assembled file reproduced on the box byte-identical to the
local build (same sha 1aaf8b2e...). The splice84 was built on the box
from splice83_rebuilt.gsa + net_netip.gsa; probe verified first-hand:
the first 270,826 lines of splice84 equal splice83_rebuilt.gsa
(sha 1842a4d4...) and the last 8,652 lines equal net_netip.gsa
(sha 1aaf8b2e...). The splice84 json records base splice83 (270,826
lines, 1842a4d4...), net_netip (8652 lines, 1aaf8b2e...), out splice84
(279,478 lines, 2e097b47...), transforms imports_dropped 0,
extern_dropped 0, ptr_rewritten 0 (no new imports, no externs, no bare
`ptr` locals in this package). The splice84 file itself lives on the
box only (following the splice83 precedent — no local copy; the
10 MB file is not re-fetched over the chunked ssh sync).

## Counts

- 77 public fns go_netip_* (16 constructors + 33 Addr + 12 AddrPort +
  16 Prefix methods).
- 84 internal helpers __go_netip_* in the body (uint128, byte
  accessors, predicates, parsing, formatting, prefix/addrport
  internals) + 9 body lit fns + 1 demo_fail helper.
- 6 demo fns go_netip_demo_* + 239 demo lit helpers; 416 fns total in
  net_netip.gsa (77 public + 84 internal + 9 body lit + 6 demo + 1
  demo_fail + 239 demo lit, verified by grep).
- 12 structs (GosNetipU128, GosNetipAddr, GosNetipAddrPort,
  GosNetipPrefix, GoNetipParseAddrResult, GoNetipParseAddrPortResult,
  GoNetipParsePrefixResult, GoNetipAddrPrefixResult,
  GoNetipParseIPv4FieldsResult, GoNetipAddrFromSliceResult,
  GoNetipSplitAddrPortResult, GosNetipDemoResult). The Addr struct is
  FLAT (hi/lo u64 + valid/is4 + zone Vec<u8>); Prefix stores
  bits_plus_one (Bits() = bpo - 1); AddrPort stores port as u64.
- Demos 6, **1501 checks**: parse_valid 260, parse_errors 48,
  addr_methods 330, addrport 265, prefix 310, marshal 288. Demo inputs
  are scalars and deduped literal byte strings (239 lit fns, generated
  from mimic outputs, never hand-transcribed). The demo expected values
  ARE the mimic outputs (real Go 1.27.2, XCHECK 0 mismatches).
  Demo EXECUTION is blocked: `sa build-exe` on the 279,503-line
  harness copy (splice84 + a main calling the 6 demos + the base smoke
  main) fails at 00:22 after ~18 min with "Codegen Error: failed to
  generate SA code: error.CodegenError" (no source location) — the
  same class as the known build-exe blockage (lxxii)/(lxxiii). The
  base-only diagnostic did NOT reproduce the CodegenError: `sa
  build-exe` of splice83 alone was OOM-killed by the kernel at
  00:40:37 (pid 2599517, anon-rss 8,809,856 kB) — an environment-level
  memory failure, not a compiler error; no further build-exe
  bisection was run. Both failures are characterised in full in
  WAVE2-NET-NETIP-170.md, section "Harness build-exe CodegenError
  (00:22)"; the CodegenError and the bisection go to Muse for a
  ruling. The demos are check-level verified (fresh check rc=0
  covers them).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/net/netip/)

| file | lines | sha256 |
|---|---|---|
| netip.go | 1603 | 32295f4761825d8c6fdade4dad093b08683bdd1945010bee8a90a298e18cf208 |
| uint128.go | 81 | 34cb2ed4ee74833234158b4f1e3a052713cec5657af1fa18e2284e70c6ee5604 |
| netip_test.go | 2401 | 4eb8aeca58ed391a85cc86d5912c3f3a14df2adf7091855526bbd08d0de86364 |

Go's net/netip is netip.go + uint128.go (+ netip_test.go, the oracle
case source). Total 1,684 non-test lines. The oracle files were
sha-verified against the box Go tree. Local copies in
wave2-oracle/netip/ (incl. the 3 Go sources above).

## Python model + mimic + XCHECK

gen_cases_netip.py (612 lines, 3170f5035129) + model_netip.py (1235
lines, ecce408c39b9) + mimic_netip.go (538 lines, ff6d8b6da05d) +
xcheck_netip.py (29 lines, cfad586bf25b) + gen_body_netip.py (1924
lines, 6a3dccec36dd) + gen_demo_netip.py (602 lines, 0830d4387303) +
assemble84.py (20 lines, f759f5d484e0) + build84_netip.py (76 lines,
ca036c0e325f) + run84_netip.sh (30 lines, 56a9714aeda5) +
cases_math_netip.json (2749 cases, 84c59d70854248526b3e1d8a3b2cae96c262a3233488c40acc2b6dd65d0c2908).

**MODEL-ALL-OK, 2749 cases, 8,528 values** (model_out.json
0949b242baf002184fc23fd7bf46f53d998af2b7508b599257c459778c4c4a12).
**MIMIC-ALL-OK, 2749 cases, 8,528 values** (real Go 1.27.2 on the box;
mimic_out.json aa3b666b0ea4cffcb02e6e325cb3774e0e624d31481caba1b272320dc72e1a4f).
**XCHECK-ALL-OK, 2749 cases, 8,528 values, 0 mismatches**
(model_out.json vs mimic_out.json). Case ops: parse_addr 176,
addr_string 176, addr_next_prev 176, addr_marshal 176, addr_append 176,
addr_as4 176, addr_unmap 176, must_parse_addr 176, addr_props 176,
parse_prefix 120, prefix_masked 120, prefix_marshal 120, prefix_append
120, must_parse_prefix 120, parse_addr_port 58, addrport_marshal 58,
addrport_append 58, must_parse_addr_port 58, prefix_overlaps 51,
prefix_compare 45, addr_compare 38, prefix_contains 34, addr_prefix 29,
addrport_compare 23, prefix_from 19, addr_with_zone 13,
addr_unmarshal_binary 11, addrport_from 9, addrport_unmarshal_binary 9,
prefix_unmarshal_binary 9, addr_from_slice 6, addr_unmarshal_text 6,
addrport_unmarshal_text 6, prefix_unmarshal_text 6, well_known 5,
addr_from16 5, addr_from4 4, prefix_overlaps_bits 3,
prefix_marshal_bits 2. Error cases 893 (err non-null on both sides,
identical counts): 900451: 646, 900452: 84, 900453: 144, 900454: 7,
900455: 12 — every live target id is exercised. Panic cases 195
(identical counts): 77653: 80, 77654: 27, 77655: 35, 77656: 53 — every
live panic id is exercised.

Determinism: the model re-run reproduces model_out.json
byte-identically (0949b242...), and the mimic re-run on the box
reproduces mimic_out.json byte-identically (aa3b666b...). The demo
expected values are the mimic outputs, so they are current — no
staleness.

The model is first-principles Python operating on BYTES throughout
(Go strings are byte strings; zones may hold arbitrary bytes), PLUS a
transliteration validation of the exact corpus algorithms (the body
generator is a transliteration of model_netip.py). Every string value
is emitted as lowercase hex of its bytes. On error with no usable
primary result values == []; panic cases carry the panic id and no
values. Any mimic error that cannot be classified into a target id
fails LOUDLY.

Two model bugs were found and fixed first-hand during this package
(both in the Python model, NOT in Go semantics):
- (a) `_append_hex` / `_append_hex_pad` used `DIGITS[x >> 12:x >> 12 + 1]`
  which Python parses as `DIGITS[x>>12 : x>>13]` (`+` binds tighter
  than `>>`) and `DIGITS[x & 0xf : x & 0xf + 1]` as
  `DIGITS[x&0xf : x&16]` — both silently empty slices. Symptom: model
  String() for IPv6 addrs was wrong (e.g. "::1" became "::"). Fixed
  with a `_d(i)` helper returning `DIGITS[i:i+1]` and fully
  parenthesised args. First XCHECK after the fix: 640 mismatches;
  after the fix, 8 remained (see (b)).
- (b) `_parse_uint16` accepted a leading '+' (modelled on a wrong
  memory of Go's ParseUint). Real Go 1.27.2 rejects it
  (strconv.ParseUint: "a sign prefix is not permitted"), verified by a
  direct Go program on the box: ParseUint("+80") = invalid syntax.
  Fixed the model to reject any non-digit. The 8 remaining mismatches
  (all "+80" ports) then cleared; XCHECK went to 0 mismatches.

## Panics / target ids

- Panics live: **77653 MustParseAddr, 77654 MustParseAddrPort, 77655
  MustParsePrefix, 77656 As4 on zero/IPv6**. Next panic: 77657.
- Target ids live: **900451 PARSE_ADDR** (ParseAddr, incl.
  embedded-IPv4 and UnmarshalText), **900452 PARSE_ADDR_PORT**
  (ParseAddrPort and everything under it), **900453 PARSE_PREFIX**
  (ParsePrefix and everything under it), **900454 ADDR_PREFIX_BITS**
  (Addr.Prefix out-of-range bits), **900455 UNMARSHAL_SIZE**
  (UnmarshalBinary size errors). One id per top-level function (an
  inner ParseAddr failure inside ParseAddrPort/ParsePrefix maps to the
  outer id). Next target id: 900456.
- Panic cases (Must* failures, As4 on zero/IPv6) are NOT demo-able: a
  demo calling a panicking fn would abort the demo. They are covered by
  XCHECK (model vs mimic, 195 cases) only; the demos cover the success
  cases.

## Deviations from Go (all deliberate, corpus-side)

- (1) All Go errors become target ids instead of Go error values
  (900419 precedent); error message strings are Go-like but XCHECK
  compares target ids only.
- (2) Go nil []byte (AsSlice on an invalid Addr) is the empty Vec<u8>.
- (3) AddrPortFrom takes port as u64 (Go uint16); Prefix bits are i64
  (Go int); the Addr value is a flat struct (hi/lo u64 + valid/is4 +
  zone Vec<u8>) instead of Go's addr+zone internals. The observable
  semantics (String, Compare, equality, marshal) are identical.
- (4) AppendText/MarshalText/AppendBinary/MarshalBinary return just the
  Vec<u8>: the Go error is always nil for these, so it is dropped
  (documented in the body header). UnmarshalText/UnmarshalBinary keep
  their errors as result structs (net_url precedent).
- (5) AddrFrom4/AddrFrom16 take Vec<u8>; a wrong length gives the zero
  Addr (documented deviation: Go's array type cannot express a wrong
  length; unobservable via XCHECK since the mimic cannot call Go with
  a wrong length).
- (6) strconv is NOT used for parsing: the landed
  go_strconv_parse_uint / go_strconv_atoi diverge from Go 1.27.2 for
  base-10 input (they accept a leading '+' and skip '_' inside the
  digits; Go rejects both — verified by a direct Go program on the box
  and by reading __go_sc_scan_prefix / __go_sc_parse_uint_digits in
  splice83). netip hand-rolls the port parse
  (__go_netip_parse_uint16) and the prefix-bits parse
  (__go_netip_atoi) as digit-only loops. The strconv divergence itself
  is a base-package matter, flagged to the parent for a Muse ruling;
  no strconv file is touched here.
- (7) String building uses only EXECUTED-proven patterns (probes on the
  box: probe_append*, probe_core, probe_vals*): direct pushes on a Vec
  created in the current function; helpers return fresh Vecs; no helper
  ever pushes into a caller-owned Vec. The clone pattern
  (__go_sc_append(out.clone(), ...)) and the functional pass-by-value
  append are BROKEN at runtime (length grows but bytes do not land;
  one variant segfaults). This body does not use them. The base
  packages that do use them are check-level only and were never
  executed; that latent base issue is flagged to the parent alongside
  the strconv divergence.
- NOT ported: Addr.IsZero / Prefix.IsZero (unexported isZero;
  test-only wrappers in export_test.go), IPv4(), Uint128, MkAddr,
  Mk128, Z4, Z6noz, MakeAddrDetail, AddrDetail, parseIPSlow (all
  export_test.go or slow_test.go test-only). JSON goes through
  MarshalText/UnmarshalText (no separate methods). unique.Handle
  interning: equality is by value, which is the same observable
  semantics.

## Fix iterations

- Body/demo fix iterations recorded on disk: the demo generator was
  revised once before the splice (addr_from_slice demo: bind the
  result-struct field to a let before borrowing, instead of passing
  `r.a` directly to `&`; the base does use `&m.mu` field borrows, so
  the original form was probably fine, but bind-first is the safer
  form).
- Check iterations (2 rounds, `sa check` reports one error at a time):
  round 1 fresh check rc=1 — UnsignedZeroComparison: `let i = len(s)
  - 1; while i >= 0` in __go_netip_last_index_byte made `i` a usize
  (`len()` returns usize), so the `>= 0` comparison is always true.
  Fixed by casting (`let i = len(s) as i64 - 1;`, the base's own idiom
  from go_strconv_format_uint) and, in the same pass, casting the two
  mixed-arithmetic sites in parse_ipv6 (`let end = len(in_b) as i64;`,
  `end - (len(zone) as i64) - 1`, `end - (len(s) as i64)`). Round 2
  fresh check rc=0 PASS. Installed (rc=1) and single-file (rc=1) are
  the expected seams in both rounds.

## Go semantics verified from box source (for the record)

- ParseAddr dispatches on the first of '.', ':', '%' (else "unable to
  parse IP"; '%' first is "missing IPv6 address"). parseIPv4Fields:
  leading-zero octet, value >255, empty field, too-long/too-short
  errors. parseIPv6: zone split at first '%', zone must be non-empty,
  leading "::" ellipsis, hex groups of at most 4 digits, single "::",
  embedded IPv4 only at i==12 without ellipsis (or any i with
  ellipsis, i+4<=16), "::" must expand to at least one zero field,
  trailing garbage check.
- Next/Prev: uint128 +1/-1 with overflow to the zero Addr (Next on the
  zero Addr returns addr bits 1, still invalid, String "invalid IP").
- String: v4 dotted, 4in6 "::ffff:"+dotted, v6 RFC 5952 (longest zero
  run of at least 2, first wins ties, a single zero group is not
  compressed), zone appended as "%"+zone. StringExpanded expands all 8
  groups (4in6 NOT special-cased).
- Addr.Prefix: b<0 errors even for the zero addr; zero addr + b>=0
  gives (Prefix{}, nil); v4 effective bits = b+96. PrefixFrom strips
  the zone; bits+1 is stored (invalid gives 0). Contains: zoned ip is
  false; family/bitlen mismatch is false; v4 via xor>>shift, v6 via
  xor&mask6. Overlaps: invalid is false; equal is true; family
  mismatch is false; minBits==0 is true.
- ParsePrefix: last '/', zones rejected, bitsStr leading-zero/sign
  rejected (len>1 first char must be '1'..'9'), Atoi then range 32/128.
- AddrPort: splitAddrPort on the LAST ':', brackets only for v6; port
  via ParseUint(...,10,16) (no sign prefix, digits only, <=65535).
- MarshalBinary: zero gives [], v4 gives 4B, v6 gives 16B+zone;
  AddrPort appends 2B little-endian port; Prefix appends 1B bits
  (invalid gives 0xFF). UnmarshalBinary sizes: Addr 0/4/16/>16 else
  error; AddrPort len<2 error; Prefix len<1 error.
- SLA facts used (all verified first-hand by executed probes on the
  box in this package): strings are Vec<u8> throughout; `&` binds
  looser than `==` (all bitwise tests parenthesised); `&&`/`||` are
  EAGER (any condition whose right side indexes a Vec or calls a
  function guarded by the left side is written as nested ifs);
  `while` closes with bare `}`, statement-level `if` takes `};`;
  `break;` exists; u64 shifts are always <64 by construction; no u8
  bitwise ops (cast to u64 first); no tilde anywhere incl. comments;
  Vec building only by direct pushes on a Vec created in the current
  function, helpers return fresh Vecs.
