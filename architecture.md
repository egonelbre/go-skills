# Architecture

This repository contains guides for writing Go projects, with specific attention to the Encore framework.

The content is layered: the topic guides below are the source material, and the distilled convention files condense them into LLM-facing rule lists. When editing a rule, update both the guide and the convention file(s) that repeat it — drift between copies is the main maintenance hazard in this repo.

## Distilled Conventions

### [go-conventions.md](go-conventions.md)

Compact rule list for plain Go projects: naming, package structure, construction, error handling, resources, context, concurrency, testing, security. Distilled from the Go pattern guides below.

### [go-encore-conventions.md](go-encore-conventions.md)

The same rules adapted for Encore apps — where Encore's compiler constraints override standard Go practice — plus a condensed Encore API reference.

### [encore-reference.md](encore-reference.md)

Single-page Encore.go reference: app structure, APIs, authentication, middleware, infrastructure, errors, testing, CLI. Condenses the four encore-*.md topic files.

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

Resource lifecycle and resilience. Defer close, graceful shutdown, timeouts on external calls, bounded pools, retry with context, cleanup.

### [go-data-handling.md](go-data-handling.md)

String types and large datasets. `string` vs `[]byte` vs `[]rune`, iterators (Go 1.23+), streaming large transfers.

### [go-safety.md](go-safety.md)

Common bugs and defensive coding. Nil interface trap, slice aliasing, variable shadowing, defer gotchas, numeric safety, concurrent map access, JSON pitfalls.

### [go-testing.md](go-testing.md)

Writing reliable tests. Table-driven tests, mocking, HTTP handler testing, integration tests with build tags, fuzzing, benchmarks.

### [go-security.md](go-security.md)

Security patterns. SQL/command/XSS injection prevention, secrets management, cryptography basics, path traversal, security tooling.

## Encore Framework

### [encore-app-structure.md](encore-app-structure.md)

Application layout. Services as packages, sub-packages, system directories, inter-service calls.

### [encore-apis.md](encore-apis.md)

API definition. Endpoint annotations, access controls, function signatures, middleware, validation, authentication, errors.

### [encore-infrastructure.md](encore-infrastructure.md)

Infrastructure resources. SQL databases, caching, pub/sub, object storage, secrets, cron jobs, configuration.

### [encore-testing.md](encore-testing.md)

Testing Encore applications. Database testing, endpoint/service mocking, isolation, config overrides, pub/sub assertions.
