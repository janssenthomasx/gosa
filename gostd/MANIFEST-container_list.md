# MANIFEST — container/list (task 170, wave 2, splice position 37)

- File: `container_list.sla` — **661 lines, 19,739 B**
- sha256: `bb3f7588f45d77c02370b8c222e93cab95f230420e8ca291922db869ce076a9f`
- Oracle: Go 1.27.2 `container/list` — `list.go` (235 lines,
  sha256 `88d1eadd6ac199fe42872bf52ff71264235fa51b0c5034be3d099fcfddcf640e`),
  mirrored under `wave2-oracle/container_list/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/container/list/`,
  box 25027) on 2026-11-29 02:2x CST.
- Splice: `splice37_list.sla` — **45,149 lines**,
  sha256 `3bc4b7993e9c10ed108903abed2d304fa9220fdc89da887efd856c4d5d2b2e11`
  (base `splice36_heap.sla` 44,489 lines,
  sha256 `f7bfad3498f91640ab526c4b0b5edec813ddaf32b5a1213d0b15024bc19c969f`;
  builder `build37_list.py`
  sha256 `7e1edac5671164664246e5ec09553ab3eb0d8bd6f8747bd64c1ebb2c79858069`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already in the
  base), 0 `@extern` dropped, 0 word-boundary `ptr` rewritten;
  manifest `splice37_list.json`
  sha256 `639fd0da33e81722988ea5e784173c3c93310c8194d7fe070949ee722721620c`).
- Status: 37-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化). Installed 0.1.8 control fails
  with the known `UseAfterMove: raw` (expected, stale plugin).
  Single-file check stops at `Undefined call: go_val_nil` — the
  fmt.sla seam (this file calls sibling-defined `go_val_nil` /
  `go_val_int` and uses sibling-defined `GosVal`); a single-file-only
  artefact, same class as the earlier R1 struct-literal artefact.
  The splice is the acceptance check and it passes.

## Public API (18)

List (Go `container/list`, Box-pointer ring model; `*GosList` handle):

| fn | Go source |
|---|---|
| `go_list_new() -> *GosList` | `list.New` |
| `go_list_init(l: *GosList) -> *GosList` | `List.Init` |
| `go_list_len(l: *GosList) -> i64` | `List.Len` |
| `go_list_front(l: *GosList) -> *GosListElement` | `List.Front` |
| `go_list_back(l: *GosList) -> *GosListElement` | `List.Back` |
| `go_list_element_next(e: *GosListElement) -> *GosListElement` | `Element.Next` |
| `go_list_element_prev(e: *GosListElement) -> *GosListElement` | `Element.Prev` |
| `go_list_push_front(l: *GosList, v: GosVal) -> *GosListElement` | `List.PushFront` |
| `go_list_push_back(l: *GosList, v: GosVal) -> *GosListElement` | `List.PushBack` |
| `go_list_insert_before(l: *GosList, v: GosVal, mark: *GosListElement) -> *GosListElement` | `List.InsertBefore` |
| `go_list_insert_after(l: *GosList, v: GosVal, mark: *GosListElement) -> *GosListElement` | `List.InsertAfter` |
| `go_list_remove(l: *GosList, e: *GosListElement) -> GosVal` | `List.Remove` (returns the moved-out value) |
| `go_list_move_to_front(l: *GosList, e: *GosListElement) -> void` | `List.MoveToFront` |
| `go_list_move_to_back(l: *GosList, e: *GosListElement) -> void` | `List.MoveToBack` |
| `go_list_move_before(l: *GosList, e: *GosListElement, mark: *GosListElement) -> void` | `List.MoveBefore` |
| `go_list_move_after(l: *GosList, e: *GosListElement, mark: *GosListElement) -> void` | `List.MoveAfter` |
| `go_list_push_back_list(l: *GosList, other: *GosList) -> void` | `List.PushBackList` |
| `go_list_push_front_list(l: *GosList, other: *GosList) -> void` | `List.PushFrontList` |

## Helpers (15, all `__go_list_*`)

- Nil: `__go_list_nil_element`, `__go_list_nil_list`.
- Link setters: `__go_list_set_next`, `__go_list_set_prev`,
  `__go_list_set_list` (stores go through these so the caller's
  pointer copy survives — field stores move the RHS).
- Allocation: `__go_list_new_element`, `__go_list_alloc_sentinel`.
- Value deep copy: `__go_list_copy_val`, `__go_list_copy_bytes`,
  `__go_list_copy_val_items`, `__go_list_copy_names`.
- Ring internals: `__go_list_insert`, `__go_list_insert_value`,
  `__go_list_remove`, `__go_list_move` (Go's insert /
  insertValue / remove / move).

## Structs (2)

- `GosListElement` (next: *GosListElement, prev: *GosListElement,
  list: *GosList, value: GosVal) — Go `Element`.
- `GosList` (root: *GosListElement, len: i64) — Go `List`
  (root is a heap-allocated sentinel pointer, not a value
  field — see the file header).

## Demos (2, check-verified only)

- `go_list_demo_example() -> bool` — Go's Example
  (PushBack 4, PushFront 1, InsertBefore 3, InsertAfter 2;
  iterate 1, 2, 3, 4).
- `go_list_demo_ops() -> bool` — Back/Prev, MoveToFront,
  MoveAfter, Remove (returns the value), PushBackList,
  PushFrontList (reversed), a foreign mark (nil), MoveToBack,
  MoveBefore.

## Constants (0)

- Go `list.go` defines no constants; neither does this file.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **none** — list.go contains no panic call.
- Reserved, not attached: 77500–77503.

## Error target ids (verified free corpus-wide)

- Live: **none**.
- Reserved, not attached: 900135–900139.
