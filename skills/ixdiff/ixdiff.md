# ixdiff

A CLI that compares the assembly of two binaries: which functions
changed, by how much, and the instruction-level differences. Build the
same program twice (different compiler, build flags, or source) and
diff the binaries to see the real effect on generated code.

## When to use ixdiff

- Measure the effect of a compiler upgrade, build flag, or source
  change on code size and instruction counts.
- Verify an optimization actually changed the generated code — or that
  a "no-op" refactor really is one.
- Find which functions and packages a change touched at the machine
  level, then inspect the exact instruction diff.

For the effect on runtime rather than generated code, compare
benchmark runs with benchstat.

## Workflow

1. Build both binaries from the two variants you want to compare
   (keep everything else — GOOS/GOARCH, flags — identical except the
   change under test).
2. Summary: `ixdiff old new` — total size delta, opcode histogram,
   per-package delta, top functions by delta.
3. Narrow: `--filter <pkg>` to scope the summary,
   `--state changed|added|removed` to limit tables,
   `--top N --sort size|insts|name` to control ranking.
4. Inspect: `ixdiff --fn <name> old new` diffs one function
   (substring match, repeatable, suggests near misses).
   `--side-by-side` for a two-column view, `--all` to diff every
   ranked function.
5. Report the size delta and the top changed functions; back any
   claim about the optimization with a function diff. "Relocations"
   are functions whose bytes differ only because code or data moved —
   ixdiff excludes them from all statistics automatically.

Other flags: `--json` for machine-readable output, `--color
auto|always|never` for diff coloring (auto respects NO_COLOR).

## Reading the output

- Diff lines carry the address of each instruction, so they
  cross-reference with objdump or profiler output.
- Added and removed functions print their full listing.
- Normalization masks address-dependent noise (call targets are
  symbolized, branch labels are alignment-derived, address
  materialization is masked). What is *not* masked is what an
  optimization comparison looks for: real immediates, register
  allocation, instruction selection, and stack offsets.
- A frame-size change cascades into many stack-offset diffs; add
  `--mask-sp` to see what else changed. Reordered basic blocks
  similarly drown the diff; `--blocks` matches blocks before diffing.

## Limitations

- Supported: amd64, arm64, arm, 386, riscv64, loong64, s390x,
  ppc64/ppc64le, wasm. The mips family is unsupported.
- Non-Go binaries work only as well as their symbol tables; duplicate
  static symbols (cgo) keep the last definition.
