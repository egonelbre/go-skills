# Compiler diagnostics

The Go compiler reports its optimization decisions — escape analysis,
inlining, bounds-check elimination — through `-gcflags`. When the
question is "does this allocate?" or "does this inline?", the
compiler's answer beats reasoning from folklore.

## Escape analysis and inlining

```sh
go build -gcflags='-m' ./pkg 2>&1 | grep -v '^#'
```

- `escapes to heap` / `moved to heap: x` — the allocation is real.
- `x does not escape` — stays on the stack.
- `can inline F` / `inlining call to F` — inlined.
- `cannot inline F: ...` — the reason follows (function too complex,
  contains a defer, etc.).

`-m=2` adds the reasoning chain for each escape — use it when `-m`
says something escapes and the why isn't obvious.

Scope the flags to one package or the output drowns:
`-gcflags='example.com/mod/pkg=-m'` applies only to that package;
a bare `-gcflags='-m'` applies to the packages named on the command
line, not their dependencies.

## Bounds-check elimination

```sh
go build -gcflags='-d=ssa/check_bce/debug=1' ./pkg
```

Prints every remaining `Found IsInBounds` / `IsSliceInBounds` — the
bounds checks the compiler could not prove away. Hot loops keep them
when the index relation isn't visible; hoisting a `_ = s[n-1]` check
or reslicing often removes them.

## Generated assembly

```sh
go build -gcflags='-S' ./pkg 2> asm.txt        # at compile time
go tool objdump -s 'FuncName' ./binary          # from a built binary
```

## Verifying the effect

A diagnostic says what the compiler decided; whether it matters is a
measurement. Confirm with a benchmark comparison (benchstat) and, for
codegen changes, a binary diff (ixdiff).

## Pitfalls

- Diagnostics go to stderr; redirect with `2>&1` before grepping.
- Test files aren't covered by `go build` — use
  `go test -run='^$' -gcflags='-m' ./pkg` to check code in `_test.go`.
- Inlining budget interacts with `-m`: a function that inlines today
  can stop inlining after a small edit; re-check after changes rather
  than assuming.
