# sagrep-gsa: limited CLI checkpoint

This is an application change. **The gosla in this branch cannot emit it.**
Use the separate pinned public Go frontend below. No compiler, runtime,
standard library or host policy has been changed in this branch.

## Provenance

- Fork base: `janssenthomasx/gosa@9c5fb8001912240bf0ede5bfff276e458cd4a011`
  (P45). A fresh build of that frontend refused the original at
  `main.go:116:6` and this revision at `main.go:115:6` with
  `interface/any: no dynamic-value surface`, exit 1, no SLA.
- Original application by xiaohuoche: [main.go](https://github.com/layola13/gosa/blob/f26f9957b84e8d176b75186193002ea13ac64b4d/demos/sagrep-gsa-xiaohuoche/main.go)
  (parent `2356bebc90224c3df8c03f9c98e3d12cab3a8234`, original blob
  `dc75998d01d230f7e5900089d0f12c6a8125a5c8`). The earlier intake stays
  separate. No license file was found in these gosa trees. This fork
  does not grant a new license or change attribution.
- Compiler: [public gosla](https://github.com/layola13/gosa/tree/d7e9d40bdc795b1981e80430517a8d41fb23b52d),
  parent `f9fc5a00778ef0a0b066728eea114ea7c3139f23` (I/O surface),
  adding stderr emission. This is not the contributor's prebuilt tool.
- [SCI](https://github.com/layola13/sci/tree/ca28dc0f160e1bc2211a0badae6b26ecb5deff2c)
  and [SLA](https://github.com/layola13/sa_plugin_sla/tree/a274cb8a2dbd431acf975f80865814011b26330a)
  are the tested pair. Commands used the standalone SLA CLI and the SA
  CLI in separate steps.

## What changed

The KMP scanner and option parsing order are unchanged. `-l` suppresses counts
even with `-c`, in either order. Errors, usage and binary notifications go to
stderr. A failed file read returns 2 without reporting an unproven cause.
Input read errors also emit a diagnostic; no stdin fault was injected.
The two formatted filenames use the full Go string view `name[:]`.
Passing `name` directly moved it into the formatter temporary and was
rejected by the SLA checker (`UseAfterMove`). The view emits
`str_slice(name, 0 as u64, str_len(name))` on the original immutable
binding. The normal checker, generated SLA and generated SA were not edited.

## Reproduce on Linux/amd64

Use trusted checkouts at the pinned revisions, not moving branch names.
Set `GOSA_IO` to the external gosla tree, `SCI` and `SLA` to the matching
source trees, and put their built CLIs and Go on PATH. Use a clean build
directory. From this demo directory:

```sh
set -eu
test "$(git -C "$GOSA_IO" rev-parse HEAD)" = d7e9d40bdc795b1981e80430517a8d41fb23b52d
test "$(git -C "$SCI" rev-parse HEAD)" = ca28dc0f160e1bc2211a0badae6b26ecb5deff2c
test "$(git -C "$SLA" rev-parse HEAD)" = a274cb8a2dbd431acf975f80865814011b26330a
out=$(mktemp -d)
export LC_ALL=C TZ=UTC GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOENV=off CGO_ENABLED=0
export SCI_ROOT="$SCI" SA_STD_DIR="$SCI/sa_std" SLA_STD_DIR="$SLA/sla_std"
export SLA_NO_FRESHNESS_CACHE=1
(cd "$GOSA_IO" && go build -p 1 -trimpath -buildvcs=false -o "$out/gosla" ./cmd/gosla)
cp main.go verify_demo.py "$out/"
cd "$out"
go build -p 1 -trimpath -buildvcs=false -o oracle main.go
./gosla emit main.go -o main.sla
sla check main.sla
sla build main.sla --no-cache --out main.sa
sa check main.sa
sa build-exe main.sa --no-incremental -o sagrep-gsa
python3 -IB verify_demo.py ./oracle ./sagrep-gsa
```

The last command **currently exits 1** and prints every mismatch. Executables
must be trusted. Go 1.24.13, Zig 0.17.1, LLVM 14, ICU 74 and GNU grep 3.11
were used. On the test host the Zig CC link search path included the ICU 74
library directory. SA warned about 4,493 main instructions; unchanged limits
were 3,000 (warning), 10,000 (error). Build succeeded. Recorded SHA-256
values identify this run; paths and toolchain builds may change binary hashes.

| Item | SHA-256 |
|---|---|
| This main.go | `2e9c21a1fe22e29f4d19208f5d5eba4bf0b4ce97963ccb9f1b86eea867cfa900` |
| External gosla | `d7efa42e6b3082ae99d045c5325c8eafa855403ae19502bf3566c85b2c144aac` |
| sla | `05f84b8d1ea8a11f2424ce08963e7856d1965fb25eafdab0b55d25b7130c1ecd` |
| sa | `effaecfeb6652876629be46efab649efb3b6a5439724dfe4839603c9c154adf0` |
| Original native | `52a072ebe6e02390b164e04c1557d395740ccf3398becae8cb515f05539ea52b` |
| This native | `e6e9cc69054f01e57336588cf23340918c804f2565296df8306a96a1696a2757` |

## Results and limits

This is an independent subset, **not** a run of the full
[reference verifier](https://github.com/layola13/sala/blob/fb058a32d577b00ed0da4468dae0a2191d05ecfb/demos/grep/verify.py)
(SHA-256 `bab22ba95e8ddf3dc6133e541e51c927b033147d61869af1d151c78dde2d6686`).
The script shows raw status/stdout/stderr for both native and Go and, where
applicable, GNU. Q cases apply only the verifier's diagnostic prefix/binary
message normalization to compare against GNU. S cases test the separate
application contract.

| Test group | Original | Here |
|---|---:|---:|
| Basic GNU equality (3 stdin, 9 read-only files) | 12/12 | 12/12 |
| No-grant file denial with accurate stderr | 0/9 | 9/9 |
| Q01, Q02, Q06–Q16, Q19, Q20 | 11/15 | 13/15 |
| S1–S5 | 0/5 | 4/5 |
| Extra options including -lc and -cl | 1/11 | 11/11 |
| Explicit refusal of -r and --files | 0/2 | 2/2 |
| Other read-denial diagnostics | 0/2 | 2/2 |

- Both revisions denied ungranted file reads with exit 2. Only the new
  diagnostics go to stderr without mislabeling the reason. Positive tests
  pass at most one process-local, read-only descriptor for a named synthetic
  file. Normal ungranted file access is **not** demonstrated.
- Q19/Q20: native and Go agree, including matched lines and exit 2; both
  report `cannot read file`, not GNU's specific missing-file text.
- S1: an empty argument is lost on this native argv path. With `"" text`,
  native exits 1, Go rejects with status 2 as the application requires,
  and GNU grep -F accepts the empty pattern and prints every line (status 0).
  Do not rely on this build for empty operands.
- Recursion and file enumeration are **not implemented**. No directory,
  large-corpus, speed or full compatibility result is implied. No general
  Unicode case-fold, binary detection or short-write guarantee is made.
- The external frontend copies ReadFile bytes without emitting the
  documented read-buffer release. Treat resource lifetime for repeated
  reads as unresolved. Use only bounded, short-lived tests.
