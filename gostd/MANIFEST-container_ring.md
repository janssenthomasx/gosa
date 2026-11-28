# MANIFEST — container/ring (task 170, wave 2, splice position 38)

- File: `container_ring.sla` — **409 lines, 12,249 B**
- sha256: `aa4ccf8ac5e084dd7c149be2a9aa2ef66e89f194a996096716beae9701c11674`
- Oracle: Go 1.27.2 `container/ring` — `ring.go` (136 lines,
  sha256 `afd2489e5a3ee55297061be3273ef9a0331aee2c3871b4f13c0b25ceb5783451`),
  mirrored under `wave2-oracle/container_ring/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/container/ring/`,
  box 25027) on 2026-11-29 03:0x CST. (`example_test.go`, 193 lines,
  sha256 `c515b7b0c2b020783678b0acc3d753fc5fb7a813fe5bfbd4c84f0feeaea7f19a`,
  mirrored alongside it for the demos; test files are not oracle
  sources.)
- Splice: `splice38_ring.sla` — **45,557 lines**,
  sha256 `36ae0b6fda52420f637115cfb5ac0c83e4e517a7ec3321ac6f7ce53d660e0739`
  (base `splice37_list.sla` 45,149 lines,
  sha256 `3bc4b7993e9c10ed108903abed2d304fa9220fdc89da887efd856c4d5d2b2e11`;
  builder `build38_ring.py`
  sha256 `38d92119fb384c0ee337f8aa58ca9dd27510fa686020e22b231b8c3381ab9efe`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already in the
  base), 0 `@extern` dropped, 0 word-boundary `ptr` rewritten;
  manifest `splice38_ring.json`
  sha256 `6c7de00f09989c701b00fb0888c826e61b1c0d9464375e95d2f9f8f3a4d67975`).
- Status: 38-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化), after 1 fix iteration (the first
  splice failed `UseAfterMove: r` — a plain `let p = r;` alias moves
  the pointer local; all live-pointer aliases now go through
  `__go_ring_id`). Installed 0.1.8 control fails with the known
  `UseAfterMove: raw` (expected, stale plugin). Single-file check
  stops at `Undefined call: go_val_nil` — the fmt.sla seam (this
  file calls sibling-defined `go_val_nil` / `go_val_int` and uses
  sibling-defined `GosVal`); a single-file-only artefact, same
  class as the earlier R1 struct-literal artefact. The splice is
  the acceptance check and it passes.

## Public API (8)

Ring (Go `container/ring`, Box-pointer model; `*GosRing` handle):

| fn | Go source |
|---|---|
| `go_ring_new(n: i64) -> *GosRing` | `ring.New` |
| `go_ring_next(r: *GosRing) -> *GosRing` | `Ring.Next` |
| `go_ring_prev(r: *GosRing) -> *GosRing` | `Ring.Prev` |
| `go_ring_move(r: *GosRing, n: i64) -> *GosRing` | `Ring.Move` |
| `go_ring_link(r: *GosRing, s: *GosRing) -> *GosRing` | `Ring.Link` |
| `go_ring_unlink(r: *GosRing, n: i64) -> *GosRing` | `Ring.Unlink` |
| `go_ring_len(r: *GosRing) -> i64` | `Ring.Len` |
| `go_ring_do(r: *GosRing, f: fn(GosVal) -> void) -> void` | `Ring.Do` |

## Helpers (8, all `__go_ring_*`)

- Nil: `__go_ring_nil`.
- Link setters: `__go_ring_set_next`, `__go_ring_set_prev`
  (stores go through these so the caller's pointer copy
  survives — field stores move the RHS).
- Link getters: `__go_ring_get_next`, `__go_ring_get_prev`
  (store the field back before returning it, so reading a
  link never empties it).
- Identity: `__go_ring_id` (returning a pointer param
  manufactures a fresh copy — the only way to alias a
  still-live pointer).
- Init: `__go_ring_init` (Go's unexported `init`).
- Demo callback: `__go_ring_demo_do_noop` (named no-op for
  the Do demo — closures cannot be passed as fn arguments,
  probes 1/3).

## Structs (1)

- `GosRing` (next: *GosRing, prev: *GosRing, value: GosVal) —
  Go `Ring` (the handle is a heap-allocated pointer, not a
  value; a zero ring is a *GosRing whose next/prev are nil,
  lazily initialised by Next/Prev/Move — see the file header).

## Demos (2, check-verified only)

- `go_ring_demo_examples() -> bool` — Go's ExampleRing_Len /
  Next / Prev / Move / Do (New(4).Len() == 4; New(5) filled
  0..4, forward 0..4, backward 4..0; Move(3) then 3,4,0,1,2;
  Do called with the named no-op).
- `go_ring_demo_link_unlink() -> bool` — Go's ExampleRing_Link /
  Unlink (two size-2 rings linked into 0,0,1,1; a size-6 ring
  with 3 elements unlinked, leaving 0,4,5 and removed 1,2,3).

## Constants (0)

- Go `ring.go` defines no constants; neither does this file.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **none** — ring.go contains no panic call.
- Reserved, not attached: 77504–77507.

## Error target ids (verified free corpus-wide)

- Live: **none**.
- Reserved, not attached: 900140–900144.
