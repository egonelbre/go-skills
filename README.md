# Go Skills

LLM-facing convention files for Go projects. All rules assume Go 1.25+ and cover only items that override or disambiguate LLM defaults.

### [go-conventions.md](go-conventions.md)

The base rules for all Go code: naming, package structure, construction, error handling, resources, context, concurrency, logging, common traps, testing, security. Every rule lives here and only here.

### [encore-conventions.md](encore-conventions.md)

A delta on top of the base file for [Encore](https://encore.dev) apps: overrides where Encore's compiler constraints change a base rule, Encore-only additions, and the Encore API reference. It does not repeat base rules.

## Usage

- Plain Go project → load `go-conventions.md`.
- Encore project → load **both** files, base first. The Encore file is not self-contained; on conflicts, the Encore file wins.

For Claude Code, reference the files from the project's `CLAUDE.md`:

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
