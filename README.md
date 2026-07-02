# Go Skills

Guides for writing Go projects, with specific attention to the Encore framework. All guides assume Go 1.25+.

The content is layered: the topic guides are the source material, and the two convention files condense them into compact, LLM-facing rule lists meant to be loaded standalone — pick the one matching the project type. The convention files intentionally repeat ~70% of their content so each is self-contained; when editing a rule, update the guide and both convention files that repeat it. Drift between copies is the main maintenance hazard in this repo.

## Distilled Conventions

### [go-conventions.md](go-conventions.md)

Compact rule list for plain Go projects: naming, package structure, construction, error handling, resources, context, concurrency, testing, security.

### [go-encore-conventions.md](go-encore-conventions.md)

The same rules adapted for Encore apps — where Encore's compiler constraints override standard Go practice — plus the canonical Encore API reference (app structure, APIs, auth, middleware, infrastructure, errors, testing, CLI).

## Project Structure

### [go-package-structure-guide.md](go-package-structure-guide.md)

How to divide Go projects into packages. Cognitive load, feature-based grouping, dependency direction, package sizing and naming. Includes Encore's service model.

## Go Patterns

### [go-construction-patterns.md](go-construction-patterns.md)

Initializing types and setting up dependencies. Functional options, avoiding `init()`, enums, compile-time checks, `go:embed`, interface design, struct embedding, pointer vs value receivers.

### [go-error-handling.md](go-error-handling.md)

Creating, wrapping, and inspecting errors. Sentinel errors, custom types, `%w` vs `%v`, `errors.Is`/`errors.As`, `errors.Join`, the single handling rule, panic/recover, low-cardinality messages.

### [go-context.md](go-context.md)

Using `context.Context` for cancellation, timeouts, and request-scoped values. Propagation rules, `WithTimeout`/`WithCancel`/`WithoutCancel`, context values with unexported keys.

### [go-resource-management.md](go-resource-management.md)

Resource lifecycle, resilience, and large datasets. Defer close, timeouts on external calls, bounded pools, iterators, streaming large transfers, `string` vs `[]byte` vs `[]rune`, retry with context, cleanup.

### [go-safety.md](go-safety.md)

Common bugs and defensive coding. Nil interface trap, slice aliasing, variable shadowing, defer gotchas, numeric safety, concurrent map access, JSON pitfalls.

### [go-testing.md](go-testing.md)

Writing reliable tests. Table-driven tests, mocking, HTTP handler testing, integration tests with build tags, fuzzing, benchmarks. Includes Encore's test tooling.

### [go-security.md](go-security.md)

Security patterns. SQL/command/XSS injection prevention, secrets management, cryptography basics, path traversal, security tooling.
