# Go Skills

LLM-facing skills for Go projects. The convention rules assume Go 1.25+ and cover only items that override or disambiguate LLM defaults.

### [go-conventions.md](skills/go-conventions/go-conventions.md)

The base rules for all Go code: naming, package structure, construction, error handling, resources, context, concurrency, logging, common traps, testing, security. Every rule lives here and only here.

### [encore-conventions.md](skills/encore-conventions/encore-conventions.md)

A delta on top of the base file for [Encore](https://encore.dev) apps: overrides where Encore's compiler constraints change a base rule, Encore-only additions, and the Encore API reference. It does not repeat base rules.

### [gorelo.md](skills/gorelo/gorelo.md)

Skill for [gorelo](https://github.com/loov/gorelo), a CLI for refactoring Go codebases — moving and renaming declarations with every reference updated. Vendored from gorelo's `skill` command output; refresh with `gorelo skill`. The skill installs the guide; the tool itself is `go install github.com/loov/gorelo@latest`.

### [ixdiff.md](skills/ixdiff/ixdiff.md)

Skill for [ixdiff](https://github.com/loov/ixdiff), a CLI that compares the assembly of two binaries — useful for seeing low-level optimization effects of compiler, build-flag, or source changes. The skill installs the guide; the tool itself is `go install github.com/loov/ixdiff@latest`.

### [benchstat.md](skills/benchstat/benchstat.md)

Skill for [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat), the standard tool for comparing Go benchmark results with proper statistics — medians, confidence intervals, and noise detection. The skill installs the guide; the tool itself is `go install golang.org/x/perf/cmd/benchstat@latest`.

### [pprof.md](skills/pprof/pprof.md)

Skill for `go tool pprof`: collecting CPU/memory/goroutine profiles from benchmarks and services, and analyzing them non-interactively (`-top`, `-list`, `-diff_base`).

### [goda.md](skills/goda/goda.md)

Skill for [goda](https://github.com/loov/goda), a dependency analysis toolkit — its package-expression language answers "why is X in my binary" and `weight`/`cut` break down binary size. The tool itself is `go install github.com/loov/goda@latest`.

### [compiler-diagnostics.md](skills/compiler-diagnostics/compiler-diagnostics.md)

Skill for reading the Go compiler's own diagnostics via `-gcflags`: escape analysis and inlining (`-m`), bounds-check elimination (`-d=ssa/check_bce`), and generated assembly (`-S`).

### [govulncheck.md](skills/govulncheck/govulncheck.md)

Skill for [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck), the Go vulnerability scanner — judging findings by call-graph reachability rather than module version alone. The tool itself is `go install golang.org/x/vuln/cmd/govulncheck@latest`.

### [deadcode.md](skills/deadcode/deadcode.md)

Skill for [deadcode](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode), which finds unreachable functions via call-graph analysis. The tool itself is `go install golang.org/x/tools/cmd/deadcode@latest`.

## Install in Codex

```bash
codex plugin marketplace add egonelbre/go-skills
codex plugin add go-skills@go-skills
```

## Install as a Claude Code plugin

Run these as two separate commands (pasting both lines at once won't work):

```
/plugin marketplace add egonelbre/go-skills
```

```
/plugin install go-skills@go-skills
```

Or non-interactively from a terminal:

```
claude plugin marketplace add egonelbre/go-skills
claude plugin install go-skills@go-skills
```

The plugin ships every self-contained skill (all of the above except `encore`). The `encore` skill is merged from the base rules at install time, so it is only available via the installer below.

## Install as a Claude Code skill

```bash
go run github.com/egonelbre/go-skills@latest install --global                # default set (go + gorelo), all projects
go run github.com/egonelbre/go-skills@latest install --local                 # default set, current project
go run github.com/egonelbre/go-skills@latest install --local encore          # just the Encore conventions
go run github.com/egonelbre/go-skills@latest install --local encore gorelo   # pick explicitly
```

Or from a clone: `go run . install --global`. Skills: `go` (base conventions), `encore` (conventions merged with the Encore overrides — use instead of `go` in Encore projects; the installer merges them section-by-section into a single `encore-conventions.md`), plus one per tool guide — run `go run . install` without arguments to see the list. With no skills listed, the default set `go gorelo` is installed. Re-run to update.

## Manual usage

- Plain Go project → load `go-conventions.md`.
- Encore project → load **both** files, base first. The Encore file is not self-contained; on conflicts, the Encore file wins.

Instead of the skill, you can reference the files from the project's `CLAUDE.md`:

```markdown
Follow the Go conventions in @path/to/go-conventions.md.
```

```markdown
Follow the Go conventions in @path/to/go-conventions.md
and the Encore overrides in @path/to/encore-conventions.md
(the Encore file wins on conflict).
```

## License

[Unlicense](LICENSE) — public domain.
