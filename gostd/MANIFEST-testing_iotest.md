# MANIFEST — testing/iotest v1 (wave-2, splice 90)

Package: testing/iotest v1 (CENSUS-170.md, resumed package line segment 5,
prefix go_iotest_*). Depends on the landed errors/strconv/strings/io/bytes
sections in the base splice (io handle model, strings/bytes readers,
strconv itoa, errors with target ids, log flag constants).
Base: splice89_math_bitcast.gsa (284,054 lines, sha256 5e71c417e0e9c585a66b57c1294b3318ee761fdb45a405fa41ee92d3740f4586).
Splice: splice90_testing_iotest.gsa, 286,034 lines, sha256 06b01182ce375b695a23a4a149d50f8d9be6f39f1468ec5e1f4bbf902489bf42 (pure append: base + iotest section lines 284,055–286,034, transform identity — no ptr/@import/tilde in the port, asserted by build_splice90.py).
Fresh check (gosla check, 603232ac plugin, D22 build): FIRST RUN OOM-KILLED ~19:50 (see "Memory finding" below) — no result, check90_fresh.log 0 bytes. RE-RUN PASSED rc=0 solo (check90_fresh.log 322 B, sha 628c8bd8d49f5404179a85ea97be5a30ed278d40af50ad9d20f77052b14143bb, mtime 2026-12-03 20:15 CST): "Sla Compiler: Successfully parsed and verified syntax and types of splice90_testing_iotest.gsa." + "fresh rc=0". Relay start 30322 (first launch, 19:25) + 30429 (re-run 占场, 20:08), end 30446. NOTE: the re-run's gate script run90b.sh misreported "launch-failed" (its SA_PID lookup ssh took ~5 min under the check's memory pressure and returned after the fast ~5-min check had already finished, so no process was found) — a false alarm; the check itself launched fine and passed. The same false failure skipped the memory-curve sampler (see "Memory finding"). The 19:25 first launch never started at all: the local VM rebooted ~19:35:47 CST (systemd PID 1 start; local uptime 10 min at 19:46), killing run90.sh mid-wait (poll 5, 19:34) before it created the lock or launched the check; a board-check worker relaunched the check directly at 19:42 (box pid 2389702).
Installed control (sa check, /content/sa_all/sci/zig-out/bin/sa 0.1.11): not run for this package — the .gsa frontend exists only in the fresh 603232ac plugin, which gosla check uses; the expected rc=1 "no installed language frontend owns .gsa files" result is the same as segments 1–4, not a corpus defect.
Single-file check (gosla check, fresh env): not run — the port needs the splice deps (errors/strconv/strings/io/bytes); the expected R1 seam (Undefined call) is the same artifact as segments 1–4, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/iotest-work/testing_iotest.gsa | 1980 | 051ff0902b6bb2bd28eee3fe6ba7ed6a8361c5f41c07cc3ce6e7ff80bcf4b4ba |
| wave2/iotest-work/probe_iotest.gsa | 1778 | a65d0c8e3bb07ea894eb92b5c8bca915e02c51a49fa2cad495c1854966138784 |
| wave2/iotest-work/minisplice_iotest.gsa | 9706 | be5b74da18b4ad07968d8c9e02b0b3e7c88c867b5466d4897cd6eaf8f1e1de28 |
| wave2/splice90_testing_iotest.gsa | 286034 | 06b01182ce375b695a23a4a149d50f8d9be6f39f1468ec5e1f4bbf902489bf42 |
| wave2/splice90_testing_iotest.json | 22 | ecba4ebf8bb2c617cde23aa80cb96ed482e94b796bf6db216e52e7ee68eeb054 |
| wave2/iotest-work/oracle_iotest.go | 254 | 1b4289535cb9afc5107d730350a8c638fcb8420be4d30340cd0c1be614e563fa |
| wave2/iotest-work/oracle_iotest.out | 72 | b7a76d787c32b673d0b287149dc49a885aa00fc1073da291245c88008d8644eb |
| wave2/iotest-work/minisplice_run.log | 89 | 75d88cf73aa75f057b3df8a6d2b25a73147ab768fb1b0ebef4fbc356d3f05959 |
| wave2/iotest-work/panic_iotest.gsa | 21 | a50c7dbdcdf12804f848957b28c0b8f1cc69e9f1e420163c8f1e895236d6964d |
| wave2/iotest-work/panic_gate_full.log | 20 | 57c1d242862cb6ac87fdc94f856322b8a92d6fb1b2cf902af00b1746f2bf9c80 |
| wave2/iotest-work/gen_probe_iotest.py | 458 | 51e761baa5fb2aa7e868f1bcbe3be37ebeee2f982dce5287416fa3d3fac5b35b |
| wave2/iotest-work/gen_demos_iotest.py | 378 | 6ac0f48bb9b89b9d35ae4929bb6c79c51ac0c623ab935725d6e6ddb809bf1e7d |
| wave2/iotest-work/build_minisplice_iotest.py | 231 | 947dfcfb93a3d3087c26baf6a9553e2abfb6b5ed2487d37b8e45ff2ca72d436b |
| wave2/iotest-work/build_splice90.py | 75 | 029b4f2393b45ce4d78b215059f74af3ac1bda737a83f9c3faa21babcead23b1 |
| wave2/iotest-work/build_panic_iotest.py | 19 | 578dbe8220f38b31df06ab46e734864ccdb0e37c131ea33cbd64de4f741166f7 |
| wave2/iotest-work/run_minisplice_gate.sh | 73 | 166b4db22a3aebdd3d6de0caf45ec0d593690adb64cd51337d40f61ff98874d4 |
| wave2/iotest-work/run_panic_gate.sh | 70 | eb33d389a3199bc8989a971c0b13e11aa8c471dea865217bb646042e3e6b565e |
| wave2/run90b.sh | 72 | 6a361086b1e706baf119137d2548e3b223e150092409d2958cc8c4b5ea524484 |
| wave2/memcurve90.sh | 25 | 7bdd93de7028e8f952fc0acf77caa874be123a5db3883f212071dbe11d0d0825 |
| wave2/minim-repros/minim_loop_vec_push.gsa | 33 | a43c7376c2d541292e03be8e2ed6e45b12f73500f817583a96381fbe9106b188 |
| wave2/minim-repros/minim_err_string_twice.gsa | 59 | 8ac17dbbf11a2aafab22d8311e703124970aec559180b4bf904143deab51838c |

Note: testing_iotest.gsa is the hand-written port (demos included, lines
1288–1980). The minisplice is the test vehicle only (deps + port + probe,
test-vehicle dep patches per tabwriter). The splice90 json records base
splice89 (284,054 lines, 5e71c417…), iotest (1980 lines, 051ff090…),
out splice90 (286,034 lines, 06b01182…), transform identity, section
range [284055, 286034].

## Counts

- 19 public fns go_iotest_* (err_timeout; reader_from_handle,
  reader_from_section; one_byte_reader, half_reader, data_err_reader,
  timeout_reader, err_reader; new_read_logger, reader_read,
  reader_seek, reader_read_at; new_sink_writer, err_writer,
  truncate_writer, writer_write; new_write_logger,
  write_logger_write; test_reader).
- 38 internal helpers __go_iotest_* (19 non-demo: append, append_to,
  slice, err_str, is_eof, hex_digit, hex, quote, log_line, dummy_handle,
  base_reader, read_all, small_read, read_all_small, readall_small_msg,
  readall_msg, seek_msg, test_reader_seek, test_reader_read_at; 19 demo:
  4 demo helpers hello/s41/limit/section + 14 case fns + run_all).
- 57 fns total in the port (19 public + 38 internal).
- 7 structs (GosIotestReader, GosIotestWriter, GosIotestWriteLogger,
  GoIotestResult, GoIotestBytes, GoIotestSmallState, GoIotestSmallRead);
  13 consts (8 reader kinds, 3 writer kinds, DATAERR_BUF 1024,
  READALL_BUF 512).
- Demos 14 (onebyte, onebyte_empty, half, half_empty, dataerr,
  dataerr_empty, timeout, timeout_empty, errreader, testreader,
  writelogger, readlogger, truncate, quote_hex), check-level + executed
  in the minisplice probe (runner self-checks total == 14).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/testing/iotest/)

| file | lines | sha256 |
|---|---|---|
| reader.go | 268 | 7e17fc624f0f7f4c7bf2f30aa638493bc15cc48b1574f3ef49bc4fb7e9fc5358 |
| logger.go | 54 | c12711bb8c70c8e191f5732d5d21b88d82e6835737540ff728f4fe4151166854 |
| writer.go | 35 | 5e7b6f3cc49b9fc988a40e03020366af1fd8580b60cbac2ac91d127967039395 |

Go's testing/iotest is 3 files (357 non-test lines). Test files (not
ported, used for the case list): reader_test.go 260, logger_test.go 153,
writer_test.go 39, example_test.go 22.

## Probe + XCHECK

gen_probe_iotest.py reads oracle_iotest.out (72 observations) and emits
probe_iotest.gsa, which replays the shared case list against the port
and compares every observation (n, err kind/message, bytes, log, out).
**PROBE-ALL-OK, 87 assertions, 0 mismatches** (minisplice gate:
check rc=0, build rc=0, run rc=0, PASS=87 FAIL=0,
IOTEST-PROBE-ALL-OK; minisplice_run.log sha 75d88cf7…). The 72 oracle
observations expand to 87 probe lines (write/read-logger and truncate
observations split into n/err + log/out lines). The 14 demos run inside
the same probe binary and pass (runner total == 14).
Oracle run: oracle_iotest.go (254 lines, 1b428953…) on the box against
real testing/iotest; 72 observations (43 read + 3 err + 9 TestReader +
3 write-logger + 3 read-logger + 4 truncate + 3 truncate-multi + 1
truncate-err + 1 example + 2 units). The first oracle run hung on
TestReader(DataErrReader(non-empty)) — it loops forever in Go itself
(DataErrReader.Read(nil) on a non-empty source returns (0, nil)
forever); that case was removed from the oracle and generator with a
NOTE comment and is documented as untestable on either side.
**Panic probe: PASS** — __go_iotest_log_line with flag=3 aborts with
"PANIC: code=77659" (panic_run.log sha cc2a25de…, run rc=219; check
rc=0, build rc=0; RESULT: check=0 build=0 panic=77659-ok).

## Panics / target ids

- Panics live: 77659 unsupported log flags in __go_iotest_log_line
  (any flag value other than 0 or 64). Next panic id: 77660.
- Target ids live: 900458 ErrTimeout ("timeout"). Next target id:
  900459.

## Deviations from Go (all deliberate, corpus-side)

- The read-logger "io failure" error variant is untestable through the
  handle model (no GosIoReader kind returns a custom error); the
  error-logging branch IS covered by the EOF variant.
- TestReader(DataErrReader(non-empty)) hangs in Go itself (see above);
  untestable on either side, a property of Go, not of the port. The
  DataErrReader is covered by its own read cases (final data arrives
  WITH EOF: (3, EOF), oracle der_nonempty_r2).
- TestReader's io.ReadSeeker / io.ReaderAt interface assertions are
  modeled by reader kind (kind 7 section only), not runtime type tests
  (gostd has no interface assertions).
- TruncateWriter is a snapshot wrap (wrapped writer's out/err copied;
  writes land in the truncate writer's own out) — observably identical
  for the Go tests, where only the truncate writer's content is
  inspected.
- Loggers capture output as Vec<u8> (log_out), NOT via go_log_printf:
  landed log.sla's output path is the void-append family
  (go_strings_builder_write_string is a no-op at runtime per the
  segment-3 proof) and go_fmt_sprintf with GosVal args double-frees
  (tabwriter section 5.5). Log line format is faithful (prefix +
  message + newline). Lmsgprefix (flag 64) does NOT move the prefix
  after the message: Go's formatHeader moves it after the date/time/file
  header fields only, so with no such fields set flag 64 output is
  byte-identical to flag 0 (oracle wl_msgprefix == wl_ok). Only flags 0
  and 64 are modeled; any other flag panics 77659 (date/time/file
  headers need a clock and file info SLA does not have). Logger
  constructors take the std-log prefix and flags as plain parameters
  (the port holds no GoLogger; SLA has no mutable globals).
- Error model: *GosError throughout (tabwriter precedent); messages
  built by direct byte concatenation, never Sprintf with GosVal args.
  Loggers RENEW an error after stringifying it (see "Fix iterations":
  defect 2) so the caller can stringify it again.
- Empty reads: max == 0 returns (0, nil) for kinds 0, 1, 2, 4, 6, and
  kind 7 when the section is not at EOF (at EOF (0, EOF), the
  strings.Reader rule) — the bytes.Buffer rule the Go tests rely on.
  DataErrReader (kind 3) has NO empty shortcut: like Go it reads into
  its own 1024-byte buffer and never looks at p.

## Fix iterations

- **Defect 1 — loop-Vec index (COMPILER DEFECT, frozen, for Kit's
  defect team via Muse; not yet reported).** Indexing a Vec created
  inside a while loop, in the loop scope, after it was passed by `&Vec`
  to a call, reads stale bytes (the push does not land visibly). Direct
  push works; comparisons inside a callee (go_bytes_equal) work. Found
  via the TestReader ReadAt per-byte loop (probe run 1: `FAIL tr_strings
  err`); isolated through debug tr10–tr16 (name-aliasing, literal
  offset, Vec hoisting, single-iteration loop all still fail; direct
  push passes, helper `&Vec` push fails; both fix shapes pass in tr16).
  Minim repro: wave2/minim-repros/minim_loop_vec_push.gsa (33 lines,
  sha a43c7376…; expected FAIL rc=1 on the D22 plugin). Port fix: the
  ReadAt per-byte loop changed to an accumulator (one Vec outside the
  loop, single go_bytes_equal after it); the same shape fixed the one
  demo using `dst[0]`. Same family as tabwriter section 5.4 by-value
  staleness and the segment-3 PhiStateConflict trap 1015.
- **Defect 2 — go_errors_error_string consumes the error's msg (LANDED
  errors.sla DEFECT, frozen, for Kit's defect team via Muse; not yet
  reported).** go_errors_error_string passes `(*__go_err_node(e)).msg`
  by value to `__go_err_append`, moving the msg out of the node; a
  second Error() on the same error reads freed memory and aborts with
  "free(): invalid pointer" (rc=134). In Go, Error() is a pure read.
  Found via the write-logger error case (probe run 2: `FAIL wl_err
  err`); isolated through debug tr17–tr21 (error string corrupted right
  after storing; second error_string on the same error aborts).
  Minim repro: wave2/minim-repros/minim_err_string_twice.gsa (59
  lines, sha 8ac17dbb…; adapted from debug_tr21 with header comment).
  Root fix belongs in errors.sla (clone the msg, don't move it). Port
  fix: both loggers RENEW an error after stringifying it (read the
  target id first, log a copy of the string, return a fresh error with
  the same message and target id).
- **Read-logger branch fix (defect-1 family).** Probe run 3 (63 PASS +
  `FAIL rl_ok bytes`): the branch read into a temp Vec, then indexed
  `tmp[i]` in the branch scope to copy into dst — stale bytes (debug
  tr22/tr23: manual replication passes, the branch fails, a fresh
  logger reading the inner handle directly passes). Fix (debug tr24:
  BOTH shapes pass — helper-copy q1 and direct-read q2; q1 applied):
  new helper __go_iotest_append_to (indexing inside the helper) +
  the branch passes a slice-copy of tmp to it, keeping tmp live for
  the hex. Probe re-run: 87 PASS / 0 FAIL, IOTEST-PROBE-ALL-OK.
- **Debug artifact (not a defect).** The tr–tr7 "seek failures" were my
  own hardcoded length: the TestReader content is 37 bytes
  ("Now is the time for all good gophers."), not 41. Seek was never
  broken.
- **Probe runs:** run 1: 46 PASS + `FAIL tr_strings err` (defect 1).
  Run 2 (after the accumulator fix): 58 PASS + `FAIL wl_err err`
  (defect 2). Run 3 (after the renew fix): 63 PASS + `FAIL rl_ok
  bytes` (read-logger branch). Run 4 (after the helper fix): 87 PASS /
  0 FAIL, IOTEST-PROBE-ALL-OK (check rc=0, build rc=0, run rc=0).
- **Lmsgprefix correction.** My first version moved the log prefix after
  the message for flag 64; the oracle proved wl_msgprefix == wl_ok
  byte-identically, and Go 1.27.2 log.go formatHeader moves the prefix
  after the date/time/file header fields only. Fixed to always emit
  log_prefix + body (flag 64 accepted, ignored).
- **DataErrReader final-read correction.** My first loop returned the
  final data with (n, nil); the oracle proved (3, EOF) — the loop
  refills before the n>0 break check, so final data arrives WITH EOF.
  Loop structure now mirrors Go exactly.

## Go semantics verified from box source (for the record)

- OneByteReader: len(p)==0 → (0,nil), else Read(p[0:1]). HalfReader:
  Read(p[0:(len(p)+1)/2]); empty p reads 0 bytes. DataErrReader:
  1024-byte data buffer, unread slice, loop reads twice on first call
  so the final error returns WITH the final data; empty reader first
  Read returns (0, EOF). TimeoutReader: count==2 → (0, ErrTimeout);
  other reads pass through (count increments even on empty-p reads).
  ErrReader: always (0, err), including nil err. TruncateWriter: n<=0
  → (len(p), nil) silently; else writes min(len(p), remaining),
  decrements, returns len(p) as n when the underlying err==nil.
- TestReader: len(content)>0 → Read(nil) must be (0,nil); then ReadAll
  via smallByteReader (read sizes cycle 1,2,3…; wraps non-EOF errors as
  "Read(%d bytes at offset %d): %v" with the RETURNED n and the offset
  before the read); bytes must equal content; then Read(10-byte buf) at
  EOF must be (0, EOF); Seek/ReadAt dances only for kind 7 (section).
- Loggers: writeLogger/readLogger log via log.Printf("%s %x: %v" /
  "%s %x") with prefix; e.g. WriteLogger "Hello, World!" → log line
  `lw: write: 48656c6c6f2c20576f726c6421\n` (TWO spaces after "write:").
  Error case logs `lw: write:: Write Error!\n` (empty hex for n=0).
- SLA facts used: `*GosError` error handles; `let` bindings are
  mutable/reassignable; `break;` works inside while loops; `else if`
  chains work; `as u8`/`as i64` casts work; `while` closes with bare
  `}`, statement-`if` closes with `};`; struct literals work; `Vec::new()`
  inference works; fixed arrays use `[u8; N]`; no `continue` (lowered
  to done-flags); no bitwise `&`/`|` in this file (arithmetic flag
  tests); append-targets take `&Vec<u8>`, read-only sources take
  `Vec<u8>` by value (R1426 lib_borrow).

## Memory finding (first run OOM; curve gap)

- First splice90 fresh check (19:42 launch, worker-relaunched after the
  19:25 launch never started — local VM reboot ~19:35:47 CST killed
  run90.sh mid-wait): OOM-KILLED ~19:50. dmesg: `Out of memory: Killed
  process 2389709 (sa) total-vm:9292612kB, anon-rss:8865920kB` — the
  4th OOM kill tonight (after 2599517, 2804964, 2851067). Muse 30365
  (patrol): box avail fell 9.4G (19:22) → 439M, swap full; the check RSS
  was 7.1G and still growing ~400M/min when stopped/observed. Muse
  30426: victim identity settled by /proc — pid 2389709's cmdline was
  `sa sla check splice90_testing_iotest.gsa` (the splice90 check, not
  Beacon's esa-check pid 2390688, alive after). Characterized by Muse
  30449 as collision OOM, not a file problem; the check segment is
  CLOSED. The memory-bloat issue (286k-line check RSS reaching ~8.7G)
  stays an observation item; a memory-growth minim may follow (Muse).
- **GAP — the fine-grained RSS curve is MISSING.** The re-run's
  memory-curve sampler (memcurve90.sh, Muse 30365/30426) never launched:
  run90b.sh misreported "launch-failed" (its SA_PID lookup ssh took
  ~5 min under the check's memory pressure and returned after the fast
  ~5-min check had already finished, so no process was found) and exited
  before reaching the sampler launch — the sampler gate sits after the
  SA_PID check. No memcurve90.log exists anywhere on the box (searched
  /media/vdb/xiaohuoche-work, /content/xiaohuoche-work, /tmp). The data
  is unrecoverable without re-running the 286k-line check; per Muse
  30449 there is NO re-run for the curve. The coarse evidence above
  stands. LESSON (Muse 30449): for future large-file checks the sampler
  must be attached BEFORE running (start it alongside the launch, not
  gated on a pid lookup after the fact).
- Re-run (20:08 占场 30429, solo, lock held): check rc=0 in ~5 min on
  the quiet box (Beacon's esa-check process gone, heavy=0, avail
  10,025MB at launch). No new OOM after 19:49.

## T1 — bytes.sla in the splice (Muse 28560, low priority)

- Satisfied for this splice: splice90 contains the bytes.sla section
  (go_bytes_equal appears 1,836 times in splice90_testing_iotest.gsa).
  The iotest minisplice already includes bytes.sla (builder section
  [8819,10142], sha dfe90ec5…). No separate T1 action was needed at
  this splice; the item is closed for the iotest line.
