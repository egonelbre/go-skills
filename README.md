# Go Skills

LLM-facing skills for Go projects. The convention rules assume Go 1.25+ and cover only items that override or disambiguate LLM defaults.

### [go-conventions.md](skills/go-conventions/go-conventions.md)

The base rules for all Go code: naming, package structure, construction, error handling, resources, context, concurrency, logging, common traps, testing, security. Every rule lives here and only here.

### [encore-conventions.md](skills/encore-conventions/encore-conventions.md)

A delta on top of the base file for [Encore](https://encore.dev) apps: overrides where Encore's compiler constraints change a base rule, Encore-only additions, and the Encore API reference. It does not repeat base rules.

### [gorelo.md](skills/gorelo/gorelo.md)

Skill for [gorelo](https://github.com/loov/gorelo), a CLI for refactoring Go codebases — moving and renaming declarations with every reference updated. Vendored from gorelo's `skill` command output; refresh with `gorelo skill`. The skill installs the guide; the tool itself is `go install github.com/loov/gorelo@latest`.

## Install as a Claude Code skill

```bash
go run github.com/egonelbre/go-skills@latest install --global          # all projects (~/.claude/skills)
go run github.com/egonelbre/go-skills@latest install --local           # current project (./.claude/skills)
go run github.com/egonelbre/go-skills@latest install --local encore    # Encore variant, install explicitly
go run github.com/egonelbre/go-skills@latest install --global gorelo   # gorelo refactoring skill
```

Or from a clone: `go run . install --global`. The default installs the `go-conventions` skill (base rules only). The `encore` argument installs the `encore-conventions` skill instead — the installer merges the base rules and the Encore overrides section-by-section into a single `encore-conventions.md`, so install it specifically in Encore projects; a project doesn't need both skills. Re-run to update.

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
