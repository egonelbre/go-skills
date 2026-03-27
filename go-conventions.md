# Go Conventions

Rules and decisions for Go code. Only items that override or disambiguate LLM defaults.

## Guiding Principle

Package structure exists to manage cognitive load. Working memory holds ~4 items. Every package boundary, import, and indirection is a cost. Organize for the humans reading the code — not for architectural purity. When a rule below doesn't clearly apply, choose whichever option minimizes the mental effort to understand and change the code.

## Package Structure

- **Feature-based grouping over classification.** No `models/`, `controllers/`, `views/`. Each package owns a complete slice of functionality. Ask: "when I change feature X, which files do I touch?" Those belong together.
- **Root package defines vocabulary only** — core types, interfaces, constants. No implementation. But only promote an interface to root when multiple packages abstract over multiple implementations. One interface, one implementation → keep them together.
- **Multiple implementations as sub-packages.** When one interface has several implementations, the parent names the concept and children name the variant: `store/inprocess/`, `store/remote/`, `store/storecache/`. Variants import the root interface, never each other.
- **Don't create interfaces prematurely.** Start concrete. Extract an interface when a second consumer or test mock demands it.
- **Define interfaces where consumed**, not where implemented.
- **Accept interfaces, return structs.** Never return interfaces from constructors.
- **Dependencies flow one direction:** cmd → features → framework → root types → utilities. No cycles. Cross-cutting packages (errors, logging, config) sit at the bottom — they must never import domain packages.
- **Name packages as singular nouns** describing contents: `user`, `blog`, `access`. Never `utils`, `helpers`, `common`, `base`, `manager`.
- **Right-size:** describable in one sentence without "and." Below ~30K LOC total, fewer packages is better. Don't create a package for a single type. Three similar lines > premature abstraction.

**Before creating a new package, check:**
1. Can I describe it in one sentence without "and"?
2. Does it have a clear, noun-based name?
3. Does it depend only on packages below it in the hierarchy?
4. Would the code be harder to understand if it stayed where it is?
5. Will at least two packages import it, or does it have multiple implementations?

## Construction

- **Functional options** for constructors with optional config. Return `error` from options when validation can fail.
- **Avoid `init()`.** Use explicit constructors. `init()` is acceptable only for driver/codec registration.
- **Enums start at 1** (or `Unknown` at 0). When stored in a database, use explicit numbers — `iota` values shift when reordering.
- **Explicit over implicit.** Dependencies visible in signatures, not globals.
- **Make illegal states unrepresentable** with types — validated `Email` struct over raw `string`.
- **Pointer receivers** when method mutates, struct is large, or has sync types. Be consistent across all methods of a type.

## Error Handling

- **Single handling rule:** log or return, never both.
- **Wrap at each layer:** `fmt.Errorf("getting user: %w", err)`. Use `%w` internally, `%v` at public API boundaries.
- **Use `errors.Is`/`errors.As`**, never `==` or type assertion on wrapped errors.
- **Low-cardinality error messages.** Don't interpolate IDs/paths into error strings — attach as `slog` attributes at the log site.
- **Error strings lowercase**, no trailing punctuation.
- **Panic only for bugs** — violated invariants, `Must*` at init time. Never for expected failures.
- **Recover at goroutine boundaries** — `recover()` only works in the goroutine where deferred.

## Resource Management

- **`defer Close()` immediately** after opening.
- **Timeout every external call** with `context.WithTimeout`.
- **Limit everything** — pool sizes, queue depths, buffers. Unbounded resources grow until crash.
- **Retry via reusable helper** returning `iter.Seq[int]`, not inline retry loops:

```go
func Retry(ctx context.Context, maxAttempts int, backoff func(int) time.Duration) iter.Seq[int] {
    return func(yield func(int) bool) {
        for attempt := range maxAttempts {
            if ctx.Err() != nil { return }
            if !yield(attempt) { return }
            if attempt < maxAttempts-1 {
                select {
                case <-time.After(backoff(attempt)):
                case <-ctx.Done(): return
                }
            }
        }
    }
}
```

## Context

- **Propagate the same context** through the entire call chain. Never create `context.Background()` mid-request.
- **Always use `*Context` variants:** `QueryContext`, `ExecContext`, `http.NewRequestWithContext`.
- **`context.WithoutCancel`** (Go 1.21+) for background work that must outlive the request (audit logs, async tasks).
- **Context values only for request-scoped metadata** (trace ID, user ID). Never for function parameters, config, or dependencies. Use unexported key types.

## Testing

- **Table-driven tests** with named subtests via `t.Run`.
- **Mock interfaces, not concrete types.** Define interfaces where consumed.
- **Integration tests behind build tags:** `//go:build integration`.
- **`go test -race ./...` in CI.**

## Security

- **Parameterized SQL queries only.** Never concatenate user input. Allowlist column names for ORDER BY.
- **`exec.Command` with separate args**, never `sh -c` with concatenated input.
- **`html/template`** for HTML output, never raw string formatting.
- **`crypto/rand`** for tokens/keys, never `math/rand`.
- **Never hardcode secrets.** Load from environment or secret manager.
- **Never expose technical errors to users.** Generic messages; log details server-side.
