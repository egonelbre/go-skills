# Architecture

This repository contains guides for writing Go projects, with specific attention to the Encore framework.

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
