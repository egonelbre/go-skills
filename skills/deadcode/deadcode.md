# deadcode

Reports unreachable functions by building a call graph (Rapid Type
Analysis) from every `main` function in the named packages. Unlike
grep, it soundly tracks dynamic calls through func values, interface
methods, and reflection.

## Workflow

1. Run against the module's entry points:

   ```sh
   deadcode -test ./...
   ```

   Only `main` packages seed the analysis; `-test` adds test
   executables as roots — without it, functions used only by tests
   are reported dead.
2. Triage the report: each line is an unreachable function with its
   position. A public API function still dead under `-test` signals
   a coverage gap or genuinely unused API.
3. Before deleting, check the survivors' pull: a dead function's
   callees may only be alive through it, so delete leaf-first and
   rerun until the report is clean.
4. For a function you expected to be dead (or alive), ask for the
   path: `deadcode -whylive=pkg.Func ./...` prints a shortest call
   chain from a main function.

## Flags

- `-filter <regexp>` — restrict reported packages (default: the
  module of the first package; `-filter=` shows everything, including
  dependencies).
- `-generated` — include functions in generated files (excluded by
  default).
- `-json` / `-f <template>` — machine-readable or custom output.
- `-tags` — build tags for the analysis.

## Pitfalls

- Dead ≠ safe to delete: a dead method may still be needed to satisfy
  an interface, and `//go:linkname` targets are invisibly called —
  they show up as false positives. Judge each finding.
- The analysis holds for one GOOS/GOARCH/tags configuration; run once
  per platform of interest and intersect the results.
- Libraries without a `main` or tests have no roots — everything
  reports dead. Analyze from the binaries (or tests) that use the
  library.
