# MANIFEST — container/heap (task 170, wave 2, splice position 36)

- File: `container_heap.sla` — **434 lines, 14,069 B**
- sha256: `9e356e9f98f5bc1018301c477ef85f2c075ad181b82ae464144d93e44bb8fca8`
- Oracle: Go 1.27.2 `container/heap` — `heap.go` (118 lines,
  sha256 `5a04882f60417c2535138f37daeaeb254a77487d0abd0bc1958290d50b8043ec`),
  mirrored under `wave2-oracle/container_heap/` and sha-verified
  identical to the box Go tree (`/usr/local/go/src/container/heap/`,
  box 25027) on 2026-11-29 02:0x CST.
- Splice: `splice36_heap.sla` — **44,489 lines**,
  sha256 `f7bfad3498f91640ab526c4b0b5edec813ddaf32b5a1213d0b15024bc19c969f`
  (base `splice35_zlib.sla` 44,056 lines,
  sha256 `1ab2f549fe0a1e9323dca14cd96f318069968c78efb7a2ffd3bbfe7c0cc132f0`;
  builder `build36_heap.py`
  sha256 `e80e995fd13b59cf1b8e70f9becfe3b28480f7d2ab0309f2a32d7d91b219dbd6`;
  transforms: 1 `@import` dropped (`sa_std/vec.sa`, already in the
  base), 0 `@extern` dropped, 0 word-boundary `ptr` rewritten;
  manifest `splice36_heap.json`
  sha256 `1630ffb6e2fe9358d91062e1d14c264e59eb65cc1cec6e75ae57ca141988106b`).
- Status: 36-file splice `sa check` **rc=0 PASS** on the fresh 603232ac
  plugin (canonical sa 0.1.11-优化). Installed 0.1.8 control fails
  with the known `UseAfterMove: raw` (expected, stale plugin).
  Single-file check **rc=0 PASS** as well — a first for wave 2: this
  file defines its only struct literal type itself (`GosHeapItem`)
  and calls no sibling-defined type, so there is no R1 artefact.

## Public API (8)

Heap (Go `container/heap`, Vec + less model as in `go_sort_vec`):

| fn | Go source |
|---|---|
| `go_heap_init<T>(v: &Vec<T>, less: fn(&T, &T) -> bool) -> void` | `heap.Init` |
| `go_heap_push<T>(v: &Vec<T>, x: T, less: fn(&T, &T) -> bool) -> void` | `heap.Push` |
| `go_heap_pop<T>(v: &Vec<T>, less: fn(&T, &T) -> bool) -> T` | `heap.Pop` |
| `go_heap_remove<T>(v: &Vec<T>, i: i64, less: fn(&T, &T) -> bool) -> T` | `heap.Remove` |
| `go_heap_fix<T>(v: &Vec<T>, i: i64, less: fn(&T, &T) -> bool) -> void` | `heap.Fix` |
| `go_heap_is_heap<T>(v: &Vec<T>, less: fn(&T, &T) -> bool) -> bool` | corpus helper (heap-invariant check, no Go equivalent) |
| `go_heap_demo_int_heap() -> bool` | Go `Example_intHeap` (+ Remove phase) |
| `go_heap_demo_priority_queue() -> bool` | Go `Example_priorityQueue` |

## Helpers (10, all `__go_heap_*`)

- Core: `__go_heap_swap_vec` (local copy of sort.sla
  `__go_sort_swap_vec`, kept local so this file does not depend on
  sort.sla internals),
  `__go_heap_up`, `__go_heap_down`.
- Orderings: `__go_heap_less_i64`, `__go_heap_less_item`
  (priority greater-than, so Pop gives the highest priority first).
- Vec helpers: `__go_heap_vec_copy_u8`, `__go_heap_vec_eq_u8`.
- Demo: `__go_heap_demo_item`, `__go_heap_demo_sync_index`,
  `__go_heap_demo_find`.

## Structs (1)

- `GosHeapItem` (value: Vec<u8>, priority: i64, index: i64) — Go
  `Example_priorityQueue` Item (value is Vec<u8> because SLA has
  no string literals in code).

## Constants (0)

- Go `heap.go` defines no constants; neither does this file.

## Panic codes (gostd block 77400–77499; verified free corpus-wide)

- Live: **none** — heap.go contains no panic call and no error
  return; Pop/Remove/Fix on an empty or out-of-range heap fail
  with the ordinary index-out-of-range failure, exactly as in Go.
- Reserved, not attached: 77496–77499.

## Error target ids (verified free corpus-wide)

- Live: **none**.
- Reserved, not attached: 900130–900134.
