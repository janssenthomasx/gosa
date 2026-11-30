# MANIFEST — net/url (wave-2, splice 76)

Package: net/url (CENSUS-170.md, tsgo-closure queue 6 third package,
prefix go_net_url_*). Depends on the landed strings/errors helpers in
the base splice (go_strings_index_byte, go_errors_*).
Base: splice75_math_rand_v2.gsa (222,217 lines, sha256 cd8208c126d62c6070a4ff8fa00d0315594ab03587f82cd0612326aaa50bb910).
Splice: splice76_net_url.gsa, 225,923 lines, sha256 8c3d9a1e92c2ae323a76c61c2828186881dab97fa782d7fb59ecdaf5a603c95d.
Fresh check (gosla check, 603232ac plugin, d88a2889): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice76_net_url.gsa." Log check76_fresh.log (2 lines, 7b82c8d6a94f114a7713f6abc81ab7b4e69e822e439fe2b677a4fae305cb44f0). Re-run first-hand by the resume coordinator (the previous coordinator's 20:34 run passed identically; its logs were overwritten by the re-run).
Installed control (sa check, stale 0.1.8): rc=1, EXPECTED — "error[SA-LANGUAGE-FRONTEND]: no installed language frontend owns .gsa files; install a language frontend plugin for .gsa sources (dev mode: SA_PLUGIN_DEV=1) or pass a .sa source". Log check76_installed.log (1 line, 23541ded2b0b3040724aef89318295397e6c13b1752512b1ac15723ecadebec1). Reason: the stale 0.1.8 predates the .gsa frontend registration (landed as d88a2889, 2026-11-30 ~17:07); the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses. This is the expected result for a .gsa file under the old binary, not a corpus defect.
Single-file check (gosla check, fresh env): rc=1, EXPECTED R1 seam — "Type Check Error: failed to verify types: Undefined call: go_strings_index_byte (error.UndefinedVariable)". Log check76_single.log (2 lines, 4ec214671303fad294d4a63718e407ff5dcc22b531f2387412c73149f3bd7515). Reconciliation: `go_strings_index_byte(s: Vec<u8>, c: u8) -> i64` IS defined in the splice76 base (line 2875, verified by grep on the box 2026-11-30; called from the net/url body at lines 222628, 222911, 222915); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/net_url_body.gsa | 1728 | 4f0a808e32d9678f9dad4238967c6ca4ad9469c406c0df17ad9184176e1468a7 |
| wave2/net_url_demo.gsa | 1978 | 651413e37bc0bc7be77b815f5dbdac7da662bcfe0e6e648a1f9dad2a6ae57924 |
| wave2/net_url.gsa | 3706 | 5c62bd9ed566edfefae081113a9173e4b2a4ede75e4b82a0a49967b903adc121 |
| wave2/assemble76.py | 20 | 909c0f2bab6100ffde7894b2f62c4837d9a37bd4c8ecf5a7d670e30e431fe5a0 |
| wave2/build76_net_url.py | 76 | 021ea81afb03d5cb2268c50d755e4de99ba7f0e0a4aae49e24f2d814f4d15daf |
| wave2/run76_net_url.sh | 41 | d862907f1c977753e8d549a027c74e52cc2dbba67c2878b919ed153dc8482144 |
| wave2/splice76_net_url.json | 21 | 4444f4392a3eb6feb3a75316bd48f8e3f92ec5d9aa952eb26b328f20ab12c315 |

Note: net_url.gsa is the concatenation of body (1728) + demo (1978) = 3706.
Assembled file reproduced on the box byte-identical to the local build
(same sha 5c62bd9e...). The splice76 was also rebuilt locally from the
same inputs and reproduces the box splice byte-identically (8c3d9a1e...).
The splice76 json records base splice75 (222,217 lines, cd8208c1...),
net_url (3706 lines, 5c62bd9e...), out splice76 (225,923 lines,
8c3d9a1e...), transforms imports_dropped 0, extern_dropped 0,
ptr_rewritten 0 (no new imports, no externs, no bare `ptr` locals in
this package).

## Counts

- 35 public fns go_net_url_* (Parse, ParseRequestURI, QueryEscape,
  QueryUnescape, PathEscape, PathUnescape, User, UserPassword,
  UserinfoString, UserinfoUsername, UserinfoPassword, ValuesNew,
  ValuesGet, ValuesSet, ValuesAdd, ValuesDel, ValuesHas, ValuesEncode,
  ValuesClone, ParseQuery, URLString, EscapedPath, EscapedFragment,
  RequestURI, Redacted, IsAbs, Hostname, Port, Query, ResolveReference,
  JoinPath, URLJoinPath, MarshalBinary, UnmarshalBinary, Clone).
- 77 internal helpers __go_net_url_* in the body (escape-table
  lookups, hex helpers, getAuthority, validOptionalPort, validEncoded,
  parseAuthority, parseQuery internals, IPv6 validator, join/merge
  helpers, clone helpers).
- 6 demo fns go_net_url_demo_* + 1 demo_fail helper + 138 demo lit
  helpers; 257 net_url fns total in splice76 (35 public + 77 internal
  + 6 demo + 1 demo_fail + 138 lit, verified by grep).
- 16 result structs (GosNetUrl, GosNetUrlUserinfo, GosNetUrlValuePair,
  GosNetUrlValues, GosNetUrlCutResult, GosNetUrlSchemeResult,
  GosNetUrlParseResult, GosNetUrlUnescapeResult, GosNetUrlQueryResult,
  GosNetUrlHostResult, GosNetUrlAuthorityResult, GosNetUrlHostPortResult,
  GosNetUrlPasswordResult, GosNetUrlJoinPathResult, GosNetUrlBytesResult,
  GosNetUrlDemoResult); 10 consts (ERR_INVALID_ESCAPE 900441,
  ERR_INVALID_HOST 900442, ERR_INVALID_CTL 900443, ERR_EMPTY_URL 900444,
  ERR_MISSING_SCHEME 900445, ERR_FIRST_SEGMENT_COLON 900446,
  ERR_INVALID_URI_FOR_REQUEST 900447, ERR_INVALID_USERINFO 900448,
  ERR_QUERY_PARAM_LIMIT 900449, ERR_INVALID_SEMICOLON 900450). The URL
  struct is FLAT (no nested Userinfo pointer): username, password,
  password_set and user_set live on GosNetUrl directly; GosNetUrlUserinfo
  is a standalone struct for User, UserPassword and the String method.
- Demos 6, **255 checks**: parse_valid 48, parse_errors 20, escape 40,
  query_values 35, resolve_join 59, string_marshal 53. Fail sites 256
  (255 checks + 1 definition). Demo inputs are scalars and deduped
  literal byte strings (138 lit fns, generated from mimic outputs, never
  hand-transcribed). The demo expected values ARE the mimic outputs
  (real Go 1.27.2, XCHECK 0 mismatches); the demos are the executed
  round-trip coverage for 23243.

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/net/url/)

| file | lines | sha256 |
|---|---|---|
| url.go | 1353 | 44c33f88526abf3b5955d6c97297be5c9d228e741b33e52c940dcac5a496e091 |
| url_test.go | 2595 | 6a65494bd54a807be1350ec2a952075a623a91fbf5b9b6f370fe534c9440bdd3 |
| encoding_table.go | 114 | 274e5ad203d6c38c41fe435eb9e5fc65ae1a38e98b44daa9b6355ba0d3fdac09 |
| example_test.go | 387 | 5f54f2634f1d44bed9c4be25154bf9461bcf7bd059fe414cefb410242c7a0fea |

Go's net/url is url.go + url_test.go (+ example_test.go); the escape
table (encoding_table.go) is Go's own generated file (from `go
generate` via gen_encoding_table.go in the Go tree) — the corpus escape
table is generated from it by gen_body_net_url.py, never hand-transcribed.
The oracle files were sha-verified against the box Go tree (VPS2 entry
31.59.138.83). Local copies in wave2-oracle/net_url/ (15 files total,
incl. the 4 Go sources above).

## Python model + mimic + XCHECK

gen_cases_net_url.py (460 lines, c573fab6a9edcf7419ad2663992c885326e6b85633981121e14beaf7764b16ad)
+ model_net_url.py (847 lines, c580ea511c19cf5ba7a0c55415ec9a02695631037afc1d61ceec928ea19f4030)
+ mimic_net_url.go (291 lines, 53f436e0f04f57109faa183d856d3e32b1debd822133f78853fba331fbe75f6b)
+ xcheck_net_url.py (29 lines, 4c13ed722f02ef1b79f722faa0b4032712538d71aac9c86f02194259a59e67c4)
+ gen_body_net_url.py (1629 lines, 3f7bcd82b013ab092abceca649ad50b3a92e091dd5fe72220aeec68beaef99d8)
+ gen_demo_net_url.py (299 lines, 498b60764fff59c6ade2b7d5aa66425f95b5e1fbdf04e501627ca56b6a6837b2)
+ gen_encoding_table.go (234 lines, cd0f5020e4a5aa9741411afb4ab1bf73b9e9f40cd950e2bb9b369a773fdd9033)
+ check_base_net_url.py (42 lines, 0764231c81287e026be9298537c18a239b883d80edb012a71e3285fe1feaf949)
+ cases_math_net_url.json (776 cases, a861a62917499e40db64910bc73c2fd4916c8774ba9bcd8a498f40ad72db6883).

**MODEL-ALL-OK, 776 cases, 5,602 values** (model_out.json
623ff68c80a57482734b4ff499bcc99036b32c43b23a39c0ff0f9d86bb1496aa).
**MIMIC-ALL-OK, 776 cases, 5,602 values** (real Go 1.27.2 on the box;
mimic_out.json f9ba91d7f4097a56deae449e136683e13bf3044325875a7f1a236bd9f955006e).
**XCHECK-ALL-OK, 776 cases, 5,602 values, 0 mismatches**
(model_out.json vs mimic_out.json, re-run first-hand by the resume
coordinator). Case ops: parse 199, parse_request_uri 130,
resolve_reference 94, parse_query 44, query_unescape 42,
path_unescape 42, path_escape 36, query_escape 34, join_path 24,
url_join_path 24, hostname_port 21, url_string 16, redacted 16,
resolve_reference_path 12, marshal_binary 6, clone_string 6,
values_get/has/set/add/del/clone 5 each. Error cases 140 (err
non-null on both sides, identical counts): 900441: 48, 900442: 42,
900450: 16, 900447: 15, 900446: 8, 900448: 4, 900443: 3, 900445: 2,
900444: 1, 900449: 1 — every live target id is exercised.

Determinism (verified first-hand by the resume coordinator): the mimic
re-run on the box reproduces mimic_out.json byte-identically
(f9ba91d7...), and the model re-run reproduces model_out.json
byte-identically (623ff68c...). The demo expected values are the mimic
outputs, so they are current — no staleness.

The model is first-principles Python operating on BYTES throughout
(Go strings are byte strings; %-escapes can produce non-UTF-8 bytes),
PLUS a transliteration validation of the exact corpus algorithms (the
body generator is a line-by-line transliteration of model_net_url.py).
Every string value is emitted as lowercase hex of its bytes; query
pairs as sorted [[hexkey, [hexval...]], ...]. On error with no usable
primary result values == []; for parse_query / values_* ops the
(partial) map IS usable, so pairs are emitted even when err != null.
Any mimic error that cannot be classified into a target id fails LOUDLY.

## Panics / target ids

- Panics: NONE live. Reserved from 77648 (77644-77647 reserved, unused).
- Target ids live: **900441 INVALID_URL_ESCAPE** (EscapeError:
  invalid URL escape), **900442 INVALID_HOST** (InvalidHostError /
  invalid port / invalid IP-literal / missing ']'), **900443
  INVALID_CONTROL_CHAR** (invalid control character in URL), **900444
  EMPTY_URL** (empty url, ParseRequestURI), **900445 MISSING_SCHEME**
  (missing protocol scheme), **900446 FIRST_SEGMENT_COLON** (first
  path segment in URL cannot contain colon), **900447
  INVALID_URI_FOR_REQUEST** (invalid URI for request), **900448
  INVALID_USERINFO** (invalid userinfo), **900449 QUERY_PARAM_LIMIT**
  (number of URL query parameters exceeded limit), **900450
  INVALID_SEMICOLON** (semicolon in query — Go's url.Parse rejects
  `;` in the query string). On error the corpus returns the zero value
  (or an empty Vec) with the error set (900419 precedent). 900429 stays
  unassigned. Next target id: 900451. Next panics: still from 77648.
- 23243 round-trips: REAL — URL has a marshal surface
  (MarshalBinary/UnmarshalBinary/AppendBinary are ported; AppendBinary
  is MarshalBinary with a prefix, covered by the same round-trip).
  Executed round-trip coverage = demo 6 (string_marshal, 53 checks:
  Parse(MarshalBinary(u)) == u) + the 6 marshal_binary oracle cases.

## Deviations from Go (all deliberate, corpus-side)

- (1) All Go errors become target ids instead of Go panics or
  *url.Error values (900419 precedent); error message strings are
  Go-like but XCHECK compares target ids only.
- (2) IPv6 validation is a hand-written transliteration of
  netip.ParseAddr acceptance (hex groups, single :: compression,
  embedded IPv4 tail, %zone); it matches netip on every oracle case
  including the TestParseErrors IPv6 table. (netip itself is not landed.)
- (3) urlstrictcolons defaults to strict (http/https multi-colon hosts
  are errors); the urlstrictcolons=0 mode from TestParseStrictIpv6 is
  environment-dependent and is not in the oracle.
- (4) Values is an ordered list, not a Go map: Encode sorts keys
  (go_slices_sort_str) exactly like Go; Get returns the first value;
  duplicate keys keep insertion order.
- (5) JoinPath takes elems as Vec<Vec<u8>> (Go takes variadic strings).
- NOT ported: url.Error type (error identity is the target id);
  ValidEncoded as a public fn (internal only); URL.String on a nil URL
  (no nil spelling in SLA). JSON/gob are not part of net/url.

## Fix iterations

- Corpus fix iterations recorded on disk: NONE. The previous
  coordinator left no fix log; the gen scripts record only the final
  state (776 cases, 0 mismatches). This resume coordinator found no
  failing step: XCHECK re-run 776/0 mismatches, fresh gosla check re-run
  rc=0, installed rc=1 expected, single-file rc=1 expected seam. The
  previous coordinator's 5 failed exec calls are not visible in any log
  on disk; the only candidate failing steps (the three checks) all pass
  on re-run, so no fix was needed to complete this package.
- Model/mimic (pre-corpus, from the previous coordinator's scripts):
  no fix notes recorded on disk; the model, mimic and XCHECK scripts
  as delivered produce 0 mismatches on first run by this resume
  coordinator.

## Go semantics verified from box source (for the record)

- Parse is a state machine over scheme / authority / path / query /
  fragment with getAuthority, validOptionalPort, validEncoded and the
  first-segment-colon rule; ParseRequestURI adds the empty-URL and
  invalid-URI-for-request rejections. All 199 parse + 130
  parse_request_uri oracle cases pass bit-for-bit, including the
  TestParseErrors table (invalid escapes, control characters, bad
  hosts/ports, IPv6 tables, semicolons in query).
- Escaping is table-driven per mode (7 modes: Path, PathSegment, Host,
  Zone, UserPassword, QueryComponent, Fragment); QueryEscape maps space
  to `+`, PathEscape leaves `/` escaped in segments. Escape/unescape
  round-trips are covered by 34 + 42 + 36 + 42 oracle cases.
- Values.Encode sorts keys and emits `k=v` pairs joined by `&` with
  `+` for spaces, exactly like Go; Get returns the first value for a
  key; Set replaces all values for a key.
- ResolveReference merges paths per RFC 3986 (dot-segment removal,
  empty-path inheritance, query inheritance); JoinPath joins with `/`
  and cleans; URL.JoinPath resolves against the receiver.
- URL.String re-encodes scheme/host/path/query/fragment with the same
  escape tables; Redacted masks the password as `xxxxx`.
- MarshalBinary is the String form as bytes; UnmarshalBinary is Parse
  of those bytes; the 6 marshal_binary oracle cases + demo 6 verify
  Parse(MarshalBinary(u)) == u.
- SLA facts used: strings are Vec<u8> throughout (Go strings are byte
  strings); `&` binds looser than `==` (all bitwise tests parenthesised
  in the generator); `while` closes with bare `}`, statement-level `if`
  takes `};`; struct defined before first literal use; clone one side on
  double borrow; never borrow a temporary; u64 shifts cast as u64; no
  u8 bitwise ops; no `~` anywhere incl. comments. (All probed first-hand
  in earlier wave-2 packages; the fresh check rc=0 confirms them here.)
