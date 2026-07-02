# Go Conventions

Rules and decisions for Go code. Only items that override or disambiguate LLM defaults.

## Guiding Principle

Package structure exists to manage cognitive load. Working memory holds ~4 items. Every package boundary, import, and indirection is a cost. Organize for the humans reading the code — not for architectural purity. When a rule below doesn't clearly apply, choose whichever option minimizes the mental effort to understand and change the code.

## Naming

- **Acronym casing:** acronyms keep uniform case: `userID`, `parseURL`, `ServeHTTP`, `API`. Lowercase the whole acronym only when it starts an unexported name (`httpClient`, `urlPath`). Never `userId`, `Url`, `Http`.
- **Receiver names:** one or two letters derived from the type name (`s` for `Service`, `ch` for `Channel`). Never `self`, `this`, or the full type name.
- **Name length scales with scope.** `i` in a 3-line loop, `userCount` at package scope. Short-lived variables earn short names.
- **Sentinel errors:** `ErrXxx` — `var ErrNotFound = errors.New("not found")`. Never `ErrorNotFound` or `errNotFound` for exported sentinels.
- **Single-method interfaces** use method name + `-er`: `Reader`, `Stringer`, `Validator`.
- **Enum types and values:** type is singular (`Role`, not `Roles`). Values are prefixed with the type name: `RoleAdmin`, `RoleViewer`.
- **JSON field tags use `snake_case`:** `json:"user_id,omitempty"`. Use `omitempty` on optional fields. Use `-` to exclude fields from serialization.
- **No `Get` prefix on getters.** `Counts()` not `GetCounts()`. Use `Compute`, `Fetch`, or `List` to signal expensive operations.
- **Don't repeat the package name in exported symbols.** `widget.New()` not `widget.NewWidget()`. `db.Load()` not `db.LoadFromDatabase()`.
- **Constants: MixedCaps, never `ALL_CAPS`.** `MaxRetries`, not `MAX_RETRIES`. Name by role, not value.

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
- **Enums: reserve zero for a sentinel.** Define `Unknown`/`Invalid` at 0 so uninitialized values are visibly invalid; real values start at 1. When stored in a database, use explicit numbers — `iota` values shift when reordering.
- **Explicit over implicit.** Dependencies visible in signatures, not globals.
- **Make illegal states unrepresentable** with types — validated `Email` struct over raw `string`.
- **Nil slices over empty slices.** Prefer `var s []T` over `s := []T{}`. Use `len(s)` to check emptiness, not `s == nil`.
- **Avoid `bool` parameters.** `func Start(dryRun bool, verbose bool)` is unreadable at call sites. Use named types, constants, or functional options.
- **Verify interface compliance at compile time:** `var _ Interface = (*Type)(nil)`.
- **Pointer receivers** when method mutates, struct is large, or has sync types. Be consistent across all methods of a type.
- **Prefer stdlib over third-party.** If stdlib can do it in under 100 lines, write it yourself. Don't import a library for what `strings`, `slices`, `net/http`, or `encoding/json` already provide.

## Error Handling

- **Single handling rule:** log or return, never both.
- **Wrap at each layer:** `fmt.Errorf("getting user: %w", err)`. Default to `%w`. At public API boundaries, consider whether to use `%v` instead — `%w` makes the wrapped error type part of your public API.
- **Wrapping must add new information.** If the underlying error already says `open settings.txt: no such file`, don't wrap with `"could not open settings.txt"`. Add context the caller doesn't have. Never wrap with only `"failed to X"` — that restates the error without adding value.
- **Use `errors.Is`/`errors.As`**, never `==` or type assertion on wrapped errors.
- **Use `%q` for strings** in error messages and logs — handles empty strings and control characters cleanly.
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

Callers must check `ctx.Err()` after the loop — cancellation can exit the loop before the first attempt, leaving `err == nil`.

## Context

- **Propagate the same context** through the entire call chain. Never create `context.Background()` mid-request.
- **Always use `*Context` variants:** `QueryContext`, `ExecContext`, `http.NewRequestWithContext`.
- **`context.WithoutCancel`** (Go 1.21+) for background work that must outlive the request (audit logs, async tasks).
- **Context values only for request-scoped metadata** (trace ID, user ID). Never for function parameters, config, or dependencies. Use unexported key types.

## Concurrency

- **Default to no concurrency.** A synchronous call chain is easier to debug, test, and reason about. Add concurrency only when there is a measured need.
- **Build concurrency utilities; keep domain logic free of raw primitives.** Business logic should never directly use `go func()`, `make(chan)`, or `sync.WaitGroup`. Wrap these in purpose-built helpers. Preference order:
  1. No concurrency
  2. `golang.org/x/sync/errgroup`, `sync.Once`
  3. Custom concurrency primitives (limiter, fence, context-aware sleep)
  4. `sync.Mutex`
  5. `select`, `chan`, `go` — only inside primitive implementations
- **Start goroutines in the caller, not the callee.** Constructors and functions should not secretly spawn goroutines. The caller who writes `go` owns the lifecycle.
- **Signal channels use `chan struct{}`**, broadcast via `close(done)`. Never `chan bool`.
- **Every goroutine must have a known shutdown path.** A `go` statement without a corresponding wait mechanism is a bug: unclear close timing, panics on closed resources, undetectable hangs. Use `errgroup.Group` over raw `sync.WaitGroup` — it pairs Add/Done automatically, propagates the first error, and supports `SetLimit()`.
- **Use `g.Go(...)` over `Add`/`Done`.** `errgroup.Group.Go(func() error { ... })` — and `sync.WaitGroup.Go(func() { ... })` on Go 1.25+ — eliminate Add/Done mispairing bugs.
- **Prefer limiters over worker pools.** Instead of N goroutines pulling from a channel, spawn freely but cap max-concurrent via a semaphore/limiter. Better stack traces, lower idle cost.
- **Replace polling with notifications.** Sleep-check loops waste resources. Use a fence/barrier pattern: `sync.Once` + closed channel signals readiness without polling. Exception: external APIs you don't control.
- **Avoid `sync.RWMutex`** unless benchmarks prove it helps. Reader lock acquisition mutates internal state, causing cache contention that often makes it slower than plain `sync.Mutex`.
- **Place a mutex directly above the fields it guards** with a comment indicating the relationship.
- **Name goroutines with `pprof.Labels`** for meaningful profiling output and stack traces.

## Testing

- **Name tests like bug reports.** `TestOrderService_Cancel_RefundsPartialShipment`, not `TestCancel` or `TestSuccess`. The name should tell you what broke without reading the body.
- **Table-driven tests** with named subtests via `t.Run`. The loop body must be trivial (~10 lines, no branching). If you have `if tt.shouldX` conditionals, use separate subtests instead.
- **Use `cmp.Diff`/`cmp.Equal`** for comparing structs, not `reflect.DeepEqual`. Compare full structures, not field-by-field.
- **No assertion libraries.** No testify. Use `cmp` and standard `if` checks.
- **Use `t.Cleanup()` over `defer`** for test resource teardown — it runs even after `t.FailNow()` and is scoped to the test, not the function.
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
