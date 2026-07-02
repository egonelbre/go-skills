# Go Skills

LLM-facing convention files for Go projects. All rules assume Go 1.25+ and cover only items that override or disambiguate LLM defaults.

### [go-conventions.md](go-conventions.md)

The base rules for all Go code: naming, package structure, construction, error handling, resources, context, concurrency, common traps, testing, security. Every rule lives here and only here.

### [go-encore-conventions.md](go-encore-conventions.md)

A delta on top of the base file for [Encore](https://encore.dev) apps: overrides where Encore's compiler constraints change a base rule, Encore-only additions, and the Encore API reference. It does not repeat base rules.

## Loading

- Plain Go project → load `go-conventions.md`.
- Encore project → load **both** files, base first. The Encore file is not self-contained; on conflicts, the Encore file wins.
