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

## Install as a Claude Code plugin

```
/plugin marketplace add egonelbre/go-skills
/plugin install go-skills@go-skills
```

The plugin ships the self-contained skills: `go-conventions`, `gorelo`, `ixdiff`, and `benchstat`. The `encore` skill is merged from the base rules at install time, so it is only available via the installer below.

## Install as a Claude Code skill

```bash
go run github.com/egonelbre/go-skills@latest install --global                # default set (go + gorelo), all projects
go run github.com/egonelbre/go-skills@latest install --local                 # default set, current project
go run github.com/egonelbre/go-skills@latest install --local encore          # just the Encore conventions
go run github.com/egonelbre/go-skills@latest install --local encore gorelo   # pick explicitly
```

Or from a clone: `go run . install --global`. Skills: `go` (base conventions), `encore` (conventions merged with the Encore overrides — use instead of `go` in Encore projects; the installer merges them section-by-section into a single `encore-conventions.md`), `gorelo`, `ixdiff`, and `benchstat`. With no skills listed, the default set `go gorelo` is installed. Re-run to update.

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
