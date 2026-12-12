"""Small Linux differential test. Exit 1 on any mismatch, including known ones.

This is not sala's verifier. Use only your own trusted, freshly built executables.
The native process receives at most one read-only descriptor for a test fixture.
"""
import argparse
import json
import os
from pathlib import Path
import stat
import subprocess
import tempfile


TEXT = b"needle\nNeEdLe\nnot it\nneedle needle\n\nlast needle"
BINARY = b"needle\x00data\nneedle\n"
LATE = b"needle\n" + b"x" * 200000 + b"\x00needle\n"
SMALL = b"first\nneedle here\nsecond needle\nother\n"
FILES = {
    "text": TEXT, "empty": b"", "binary": BINARY, "binary-miss": b"data\x00\n",
    "late-nul": LATE, "literal": b"a.b\naxb\n-leading\n",
    "small.txt": SMALL, "empty.txt": b"", "literal.txt": b"axb\na.b\n-leading\n",
}
BASIC = [
    ("stdin-hit", ["-F", "needle"], SMALL),
    ("stdin-miss", ["-F", "nope"], SMALL),
    ("stdin-n", ["-Fn", "--", "needle", "-"], SMALL),
    ("file-hit", ["-F", "needle", "small.txt"], b""),
    ("file-miss", ["-F", "nope", "small.txt"], b""),
    ("file-n", ["-Fn", "--", "needle", "small.txt"], b""),
    ("file-count", ["-Fc", "--", "needle", "small.txt"], b""),
    ("file-ignore-case", ["-Fi", "--", "NEEDLE", "small.txt"], b""),
    ("file-list", ["-Fl", "--", "needle", "small.txt"], b""),
    ("file-escape", ["-F", "--", "-leading", "literal.txt"], b""),
    ("file-literaldot", ["-F", "--", "a.b", "literal.txt"], b""),
    ("file-empty", ["-F", "--", "needle", "empty.txt"], b""),
]
# IDs refer to the frozen 21 GNU queries and five specification cases in README.
QUERIES = [
    ("Q01", ["needle", "text"], b""),
    ("Q02", ["-ni", "needle", "text"], b""),
    ("Q06", ["needle", "empty"], b""),
    ("Q07", ["x", "text"], b""),
    ("Q08", ["a.b", "literal"], b""),
    ("Q09", ["--", "-leading", "literal"], b""),
    ("Q10", ["needle", "binary"], b""),
    ("Q11", ["needle", "binary-miss"], b""),
    ("Q12", ["-c", "needle", "binary"], b""),
    ("Q13", ["-n", "needle"], TEXT),
    ("Q14", ["-inc", "NEEDLE", "-"], TEXT),
    ("Q15", ["needle"], BINARY),
    ("Q16", ["needle", "text", "-"], TEXT),
    ("Q19", ["needle", "absent"], b""),
    ("Q20", ["needle", "text", "absent"], b""),
]
OPTIONS = [
    ("opt-lc", ["-lc", "needle", "text"], b""),
    ("opt-cl", ["-cl", "needle", "text"], b""),
    ("opt-cl-split", ["-c", "-l", "needle", "text"], b""),
    ("opt-lc-miss", ["-lc", "zzz", "text"], b""),
    ("opt-lc-stdin", ["-lc", "needle"], TEXT),
    ("opt-lc-bin", ["-lc", "needle", "binary"], b""),
    ("opt-ncl", ["-ncl", "needle", "text", "-"], TEXT),
    ("opt-c-stdin-miss", ["-c", "zzz"], TEXT),
]
SPECS = [
    ("S1", ["", "text"], b"", 2, b"empty pattern"),
    ("S2", ["-q", "needle"], b"", 2, b"unsupported option"),
    ("S3", [], b"", 2, b"usage:"),
    ("S4", ["needle", "late-nul"], b"", 0, b"Binary file late-nul matches\n"),
    ("S5", ["needle"], LATE, 0, b"Binary file (standard input) matches\n"),
    ("opt-unknown", ["-X", "needle"], b"", 2, b"unsupported option"),
    ("opt-unknown-long", ["--unknown", "needle"], b"", 2, b"unsupported option"),
    ("opt-end", ["--"], b"", 2, b"usage:"),
    ("dir-r", ["-r", "needle", "text"], b"", 2, b"not yet supported"),
    ("dir-files", ["--files", "text"], b"", 2, b"not yet supported"),
]


def run(root, binary, argv, data, grant=None):
    env = {"LC_ALL": "C", "TZ": "UTC", "PATH": os.defpath}
    fds = ()
    try:
        if grant is not None:
            if grant not in FILES or grant not in argv:
                raise ValueError("fixture not selected")
            path = root / grant
            fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_CLOEXEC)
            fds = (fd,)
            st = os.fstat(fd)
            if (fd < 3 or not stat.S_ISREG(st.st_mode) or st.st_mode & 0o222
                    or not os.path.samestat(st, path.lstat()) or path.read_bytes() != FILES[grant]):
                raise ValueError("expected a private read-only regular fixture")
            fs = {"mode": "allow-list", "read": [grant], "write": []}
            env["SA_POLICY_JSON"] = json.dumps({"permissions": {"fs": fs}})
            env["SA_POLICY_READ_FDS"] = str(fd)
        p = subprocess.run([binary, *argv], env=env, cwd=root, input=data, pass_fds=fds,
                           capture_output=True, timeout=8)
    finally:
        for fd in fds:
            os.close(fd)
    if p.returncode not in (0, 1, 2):
        raise RuntimeError(f"unexpected status {p.returncode}")
    return p.returncode, p.stdout, p.stderr


def sala_diagnostic(err):
    # Only these transformations are allowed by the pinned Q comparisons.
    err = err.replace(b"sagrep:", b"grep:", 1)
    if err.startswith(b"Binary file ") and err.endswith(b" matches\n"):
        name = err[len(b"Binary file "):-len(b" matches\n")]
        return b"grep: " + name + b": binary file matches\n"
    return err


def verify(root, oracle, native):
    for name, data in FILES.items():
        path = root / name
        path.write_bytes(data)
        path.chmod(0o400)
    failures = []

    def check(key, ok, **evidence):
        print(key, "PASS" if ok else "FAIL", evidence)
        if not ok:
            failures.append(key)

    for key, argv, data, *spec in BASIC + QUERIES + OPTIONS + SPECS:
        names = [s for s in argv if s in FILES]
        if len(names) > 1:
            raise ValueError("only one read handle permitted here")
        grant = names[0] if names and not key.startswith("dir-") else None
        go = run(root, oracle, argv, data)
        actual = run(root, native, argv, data, grant)
        rc, out, err = actual
        if spec:
            status, msg = spec
            ok = actual == go and rc == status and not out and msg in err
            check(key, ok, native=actual, go=go, spec=spec)
        else:
            args = argv if key.startswith(("stdin-", "file-")) else ["-F", *argv]
            gnu = run(root, "grep", args, data)
            compared = (rc, out, sala_diagnostic(err)) if key.startswith("Q") else actual
            check(key, actual == go and compared == gnu, native=actual, go=go, gnu=gnu)
        if key.startswith("file-"):
            denied = run(root, native, argv, data)
            error = f"sagrep: {grant}: cannot read file\n".encode()
            check("no-grant-" + key, denied == (2, b"", error), native=denied)
    for key, argv, data, out in [
        ("policy", ["needle", "text"], b"", b""),
        ("policy-with-stdin", ["needle", "text", "-"], b"needle stdin\n",
         b"(standard input):needle stdin\n"),
    ]:
        denied = run(root, native, argv, data)
        check(key, denied == (2, out, b"sagrep: text: cannot read file\n"), native=denied)
    print(f"{len(failures)} mismatches:", *failures)
    return int(bool(failures))


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("go_oracle", type=Path)
    cli.add_argument("native", type=Path)
    args = cli.parse_args()
    with tempfile.TemporaryDirectory(prefix="sagrep-gsa-") as folder:
        raise SystemExit(verify(Path(folder), args.go_oracle.resolve(strict=True),
                                args.native.resolve(strict=True)))
