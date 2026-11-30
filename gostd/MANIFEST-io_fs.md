# MANIFEST — io/fs (wave-2, splice 70)

Package: io/fs (CENSUS-170.md line 315, "FS 接口 + 内存 FS；OS 文件系统见 os（§7.3）", prefix go_io_fs_*).
Base: splice69_path_filepath.sla (189,976 lines, sha256 e9c585f9b68eaeb8b788dfb07aa2bfd1a29f55414d955650fc7e03fd4a157ae1).
Splice: splice70_io_fs.sla, 194,907 lines, sha256 d23b12b6e4b1477ab211a758b1748ec9a17ef1b592a1fbb43e4fcf927c0fa3db.
Fresh check (603232ac plugin): rc=0 PASS — "Sla Compiler: Successfully parsed and verified syntax and types of splice70_io_fs.sla." Log check70_fresh.log (1 line, bac5a1243a4104d9c92353d8e2dd88a98b7480feefaa7de8515424de65719390).
Installed control (0.1.8): rc=1, EXPECTED — known 1009 raw ("UseAfterMove: identifier `raw` was already consumed"). Log check70_installed.log (1 line, 46bfe001989b4c7fb51bd6ec057055754a5eb4c0a4f8cd8af511e152619239d2, byte-identical to every previous batch).
Single-file check: rc=1, EXPECTED R1 seam — "Undefined call: go_bytes_clone". Log check70_single.log (1 line, 62f77ea9185afb204be9888c4204aa6300f286d7367d524bddfdc2abff2a45ef). Reconciliation: `go_bytes_clone(b: Vec<u8>)` IS defined in the base splice69 (line 7906, `fn go_bytes_clone(b: Vec<u8>) -> Vec<u8>`, verified by grep on the box 2026-11-30 ~08:26); the single-file check has no access to sibling-defined helpers — the stop is the R1 seam, not a defect.

## Delivered files

| file | lines | sha256 |
|---|---|---|
| wave2/io_fs.sla | 4931 | 2ae0f7151502069bce912b0e7bfde105fd5fde2afc56b060b9924011c923d2f5 |
| wave2/io_fs_body.sla | 1546 | 65b2dc88adf39f6b2af607ad863f7d4f2554164aa9044c3aa5c6f7139f1ece8d |
| wave2/io_fs_demo.sla | 811 | e5cc11236880c171820fd5da3ed33982ae68f83da7672ae3a1d3ae8f366a995f |
| wave2/io_fs_tables.sla | 2574 | 6547060d4fdadccfc8be51f36efce668aea0e4855d7f0426ea7ef4ecae394593 |
| wave2/build70_io_fs.py | 73 | 5fbc8942c183deaeae1ed6d23426e8e99311350a087ac83fc2a96668f4a7095e |
| wave2/run70_io_fs.sh | 36 | 4be8195d429d0891b07399cd77591ab2f25f75e806a7e5532bae69160429fb97 |
| wave2/assemble70.py | 29 | 8d3a8ec609f5e6da552475d5acdb51f494e34b62f8d45ef8734bcb05cda0bfa9 |
| wave2/splice70_io_fs.json | 21 | 4fe8985050a82469793c26eb76df98dca07c4c36fe207c89d3c05821400719d6 |

Note: tables 2574 lines is 306 generated literal fns (error-message
parts, path/data literals, interface method-name lists, fixture FS
builders) from wave2-oracle/io_fs/gen_tables70.py (281 lines,
3522ddea6365f5c74c081bd5d5e303a0064d8c846276c3927380bf26375b2be0);
demo 811 lines includes 6 demos (221 checks total, n = 43/29/51/34/45/19,
counted by script against fail-site counts).

## Oracle (Go 1.27.2, box 25027, /usr/local/go/src/io/fs/ + testing/fstest/)

| file | lines | sha256 |
|---|---|---|
| fs.go | 278 | f1982b5825f05c3b4824b5a111f351e20c9974392554f6ab0a63f8a906cb094b |
| glob.go | 129 | da691a8eae2e1ff7041f8db049c1db5d601998a110112315dde75c928534e226 |
| readdir.go | 84 | a5e150a35e7efd103adba4c806117090067f3aa40473e534487388e6e9c97ae9 |
| readfile.go | 66 | 1d41e4fad9ffae33f88ef399e79834945966de328691807ecdb538e3d12ee4f6 |
| readlink.go | 45 | ffa574355de9871c697990db771088d92ad3f0ded7c6b9b701f9a6a60b81232b |
| stat.go | 31 | ea8c3499cae3f13bcc0efe09bcae49dd7eaa57d68224f01e8ed388e00fd11e5c |
| sub.go | 171 | 6e9f48f7ed0484a07e2a0f49e0b1063bcebedad975406b4f3fe6ed1c2ec9c540 |
| walk.go | 128 | 09de459e421e28f05c2eae1b5848cc616aa0879760d24e955faa056de47c26f0 |
| format.go | 76 | 8f0f84ae375932ef447ff0c3249548f7e0a3a7937bb0052341a521b78bd7d15c |
| fstest_mapfs.go | 341 | 98c8beeb9886df5114f6255e017569f03f53e8aab8fca21e776885ecb3cdf0f4 |
| fstest_testfs.go | 640 | 9f800335aca6e073c0ba1394506724b58eef7d2a2cb473b8fc89349aec009cb3 |
| path_match.go (path/) | 218 | 0c6f2ce8e03bd945c71e669e129e65c555917192e054b962e0ca7c473defe959 |
| fs_test.go | 49 | a9c4233c900fb115c230863c86d0ef2be067d235ec896cc7dcc6ffb95e77dd64 |
| glob_test.go | 88 | 52ebd7100487aada112b8d8eb32cddc037af54c1a91d870661fb35b8aa0b461d |
| walk_test.go | 183 | 5b21fa4b5193c1cb6ee1c94ec3ea1977c844c2e2819035ba7744abf51405fa0d |
| sub_test.go | 63 | cb51c69258c5976ed00565e09ab6bf86213f5e8684aad9be69f5308ef770cb7c |
| readlink_test.go | 106 | 154d3e6cf76c118661b22a2431d2e8fae763e833507d195cc2e988bd0c2b864d |
| readdir_test.go | 110 | b48d0a24f14635cb3bbc8502fb5f831d9a4c91255e932d50d0697df24930da21 |
| readfile_test.go | 69 | c47ebac715b4ee6032e65cd99bb41c05e553dd344eef8c61f75175f6e6cfe354 |
| stat_test.go | 36 | d6ba5eb8fc52401ede08b41acb27fa1e0f3aa80643968c5b9a5beed2df2c7ff1 |
| format_test.go | 123 | 306e0321fd7d95fc076a55907488280393080a49eba194e5bce196b0b1e52088 |

Go's io/fs is heavily interface-based (FS, File, DirEntry, ReadDirFile,
ReadFileFS, ReadDirFS, StatFS, GlobFS, SubFS, ReadLinkFS, FileInfo);
the oracle files were sha-verified against the box Go tree (backup entry
31.59.138.83). Local copies in wave2-oracle/io_fs/ (path_match.go in
wave2-oracle/).

## Python model

io_fs_model.py (1254 lines, 964ca3a64888d7fcc9204c13346d14796f86d60bae887e13a1c9efe325d18a01):
**MODEL-ALL-OK, 189 keys, 0 failures** — first-principles model of
ValidPath (byte-level UTF-8), FileMode String/IsDir/IsRegular/Perm/Type,
civil-from-days + FormatFileInfo/FormatDirEntry, path.Clean/Split/Join/
Base/Dir, path.Match (scanChunk/matchChunk/getEsc), MemFS mirroring
testing/fstest.MapFS exactly (resolve_symlinks incl. parent-dir loop,
synthesized dirs, open/stat/lstat/read_file/read_dir/read_link/
glob_with_limit depth 10000/sub/walk_dir_paths with the double-call-on-
ReadDir-error rule), PathError model ("op path: inner-msg", target id =
inner sentinel's id). Fixtures: Go test tables (ValidPath 28 cases incl.
invalid UTF-8 b"\xff"/b"a\xffb" → false, b"\xc3\xa9" → true; format_test
4 cases incl. size MinInt64 → "-9223372036854775808" and MaxInt64;
Clean 13 cases; Match 16 cases; testFsys hello.txt/sub/goodbye.txt 0456;
WALKTREE testdata/*; SYMLINKFS readlink_test tree; WALKLINKFS link→dir;
GLOBFS 5 files; glob patterns incl. CVE-2022-30630 deep-separator case
→ 900022; interface descriptors for 11 ifaces).
Output expectations.json (cd3fdfb38754d795e37e1523b64dc3a8c69debcbee046cf09fa445d1faa3a3ca,
6867 bytes, 189 keys).

## Go mimic

goiofs-mimic_test.go (485 lines, 43501a38da8efc1ea0546319ae112218ad226a0ce55a55ce917beab000c00162):
**MIMIC-ALL-OK, go test PASS** on the box (GO111MODULE=off; output
goiofs-mimic.json, 3ab71d9c3b43350b557908672bdeecf88b028c0ee734e14d8e667a1af12c7791,
7275 bytes, 189 keys). Uses real Go 1.27.2 io/fs + testing/fstest.MapFS
with the same fixture trees; errors rendered in the model's "E<id>:<msg>"
shape via a Go-side sentinel→id map (ErrInvalid 900411, ErrPermission
900412, ErrExist 900413, ErrNotExist 900414, ErrClosed 900415, "not
implemented" 900416, path.ErrBadPattern 900022, io.EOF 900010); interface
method names via reflection; implements via reflect on fstest.MapFS + an
openOnly wrapper. Cross-check (xcheck.py, 32 lines,
275d90f9ae9bb8f1ed3d631d1a50359c7bee82c3a91198b555ca8aae338ca286):
**XCHECK-ALL-OK, 189 keys** (0 model-only, 0 mimic-only, 0 mismatches).
Mimic lives on the box:
 /media/vdb/xiaohuoche-work/task170/wave2-oracle/io_fs/mimic/.

## Public API (48 go_io_fs_* fns; 423 fns, 24 structs, 27 consts total)

Sentinels: err_invalid, err_permission, err_exist, err_not_exist,
err_closed, err_not_implemented; predicate: is. Path/mode:
valid_path, file_mode_string, file_mode_is_dir, file_mode_is_regular,
file_mode_perm, file_mode_type, format_file_info, format_dir_entry,
file_info_to_dir_entry. Interfaces: interfaces, interface_named,
method_count, method_set_count, method, has_method, implements,
method_set_new, method_set_add, mem_fs_method_set. MemFS:
mem_fs_new, mem_fs_add_file, mem_fs_add_dir, mem_fs_add_symlink,
mem_fs_open, mem_fs_stat, mem_fs_lstat, mem_fs_read_file,
mem_fs_read_dir, mem_fs_read_link, mem_fs_sub, mem_fs_glob,
mem_fs_walk_dir_paths. MemFile: mem_file_stat, mem_file_read,
mem_file_seek, mem_file_read_dir, mem_file_close. Walk:
walk_dir, walk (both panic 77406), skip_dir, skip_all (delegate to
landed go_path_filepath_skip_dir/skip_all, ids 900409/900410).
Demos (6): demo_valid_path_mode (43 checks), demo_format_iface (29),
demo_memfs (51), demo_symlink_sub (34), demo_glob_walk (45),
demo_construct (19) — 221 checks total.

## Codes claimed (corpus-wide free checks 2026-11-30 ~08:26 CST)

Panics LIVE: none. Reserved: 77644–77647 (path/filepath reserved them,
claimed none — this batch claims none live either). Target ids LIVE:
900411 (ErrInvalid, "invalid argument"), 900412 (ErrPermission,
"permission denied"), 900413 (ErrExist, "file already exists"),
900414 (ErrNotExist, "file does not exist"), 900415 (ErrClosed,
"file already closed"), 900416 (not implemented, "not implemented"),
900417 (unknown interface name, message `io/fs: unknown interface "X"`),
900418 (method index out of range, message
`io/fs: method index <i> out of range`). Reserved: 900419+.
REUSED (not claimed): SkipDir/SkipAll 900409/900410 (path/filepath),
path.ErrBadPattern 900022 (via landed go_path_match), io.EOF 900010
(shared GO_BUFIO_ID_EOF). Collision-checked first-hand against the
landed corpus + CENSUS-170.md before assigning; no "file does not
exist" / ErrNotExist / ErrClosed target ids existed in the corpus yet
(only comments) — io/fs claims them as 900411–900415.

## Disclosed deviations (model/corpus vs Go)

1. **Interfaces are descriptors, not dynamic dispatch.** Go interfaces
   are satisfied implicitly and dispatched dynamically; the corpus has
   no implicit satisfaction and no dynamic dispatch (a known compiler
   gap on Muse's separate line). Interfaces lower to value structs +
   descriptors following the encoding discipline (GosIoFsIface {name,
   methods}, GosIoFsMethodSet, go_io_fs_implements); conformance is
   checked explicitly over a method set.
2. **MemFS only — no host IO.** The concrete executable core is an
   in-memory FS mirroring testing/fstest.MapFS exactly. No os-backed FS:
   os is a base gap (tsgo census: os woven into tsgo core).
3. **Walk/WalkDir panic (77406, shared).** No callback can be
   represented in the corpus; walk_dir/walk refuse with the shared
   77406 (already live from bytes.sla). The collecting surface is
   mem_fs_walk_dir_paths (return-form accumulator).
4. **Glob nil → empty Vec.** Go's Glob returns (nil, nil) on no match;
   the corpus returns an empty Vec (no nil Vec in the corpus) — same
   observable "no matches", different representation.
5. **ReadDir on a missing dir goes via Open.** Go's ReadDir opens then
   reads; the corpus does the same, so the error is the Open error
   (PathError "open" ErrNotExist 900414).
6. **MemFile ops return updated structs.** Go's File methods mutate the
   receiver; the corpus returns a fresh MemFile struct (value semantics)
   — same bytes/positions out, no receiver mutation.
7. **Sub-fs names are relative.** Through Sub, paths are relative to
   the sub root ("file", not "dir/file") — exactly as Go does.
8. **Open invalid path → PathError "open" ErrNotExist.** The MapFS
   choice (not ErrInvalid): Open("x/../y") errors "open x/../y: file
   does not exist" in Go's MapFS; the corpus matches.
9. **FileMode.String letters accumulate.** Go 1.27.2's String() appends
   ALL matching type letters from "dalTLDpSugct?" (no break, no
   setuid/setgid/sticky override — verified: mode_string(
   MODE_SOCKET|MODE_SETUID|0644) = "Surw-r--r--").
10. **Format appends "/" for dirs.** FormatFileInfo/FormatDirEntry
    append "/" when is_dir (Go-verified).
11. **23243 round-trip rule: N/A — io/fs has NO marshal/write surface**
    (read-only FS + admissions); executed coverage is model + Go mimic
    + XCHECK (189 keys) + 221 demo checks.
12. **Splice70 was built on splice69, which contains the PRE-FIX
    errors.sla and strconv.sla** (the errors fix 1bd2bb24 and strconv
    fix 41acf43e landed after path/filepath). Acceptable by precedent
    (gosym's splice64 was built on splice63 containing the pre-fix md5;
    the splice is a check artifact only). io/fs calls go_strconv_itoa
    (unaffected by the NumError fix) and go_errors_error_string
    (signature unchanged by the errors fix), so the check remains valid.
    The push base is 41acf43e, not 130a893a.
13. **Return-form append helpers (Muse 23678).** A Vec<u8> passed BY
    VALUE to a helper that pushes into it does NOT propagate (the push
    only changes the callee's Vec head — probe-verified). New corpus
    code uses return-form append helpers or inline while-loops on a
    local Vec; `__go_b_append` / `__go_err_append` (both by-value) are
    NOT relied on for observable results. walk_dir_paths is the
    return-form accumulator.
