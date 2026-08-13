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
- **JSON field tags use `snake_case`:** `json:"user_id,omitzero"`. Use `omitzero` on optional fields — unlike `omitempty`, it correctly omits `time.Time{}` and zero structs. Use `-` to exclude fields from serialization.
- **No `Get` prefix on getters.** `Counts()` not `GetCounts()`. Use `Compute`, `Fetch`, or `List` to signal expensive operations.
- **Don't repeat the package name in exported symbols.** `widget.New()` not `widget.NewWidget()`. `db.Load()` not `db.LoadFromDatabase()`.
- **Constants: MixedCaps, never `ALL_CAPS`.** `MaxRetries`, not `MAX_RETRIES`. Name by role, not value.

## Package Structure

- **Feature-based grouping over classification.** No `models/`, `controllers/`, `views/`. Each package owns a complete slice of functionality. Ask: "when I change feature X, which files do I touch?" Those belong together.
- **Root package defines vocabulary only** — core types, interfaces, constants. No implementation. But only promote an interface to root when multiple packages abstract over multiple implementations. One interface, one implementation → keep them together.
- **Multiple implementations as sub-packages.** When one interface has several implementations, the parent names the concept and children name the variant: `store/inprocess/`, `store/remote/`, `store/storecache/`. Variants import the root interface, never each other. Decorators (caching, permissions, logging) are also sub-packages — they wrap the interface without knowing which implementation is inside.
- **When two packages need each other**, they're either one package or they need a shared interface in a third. Don't fight the cycle with tricks.
- **Registry pattern only for genuine pluggability:** a registry package defines `Register()`/`Lookup()` and nothing else; implementations call `Register()` in `init()`; `main` selects them via blank imports. Use sparingly — most projects don't need it.
- **Don't create interfaces prematurely.** Start concrete. Extract an interface when a second consumer or test mock demands it.
- **Define interfaces where consumed**, not where implemented.
- **Accept interfaces, return structs.** Never return interfaces from constructors.
- **Dependencies flow one direction:** cmd → features → framework → root types → utilities. No cycles. Cross-cutting packages (errors, logging, config) sit at the bottom — they must never import domain packages.
- **Name packages as singular nouns** describing contents: `user`, `blog`, `access`. Plural is fine when the plural is the domain term or the package operates on many of the thing (stdlib: `strings`, `slices`, `errors`). Never `utils`, `helpers`, `common`, `base`, `manager`.
- **Helpers belong with the concept they serve.** A date formatter for invoices belongs in `invoice`. If a helper is genuinely cross-cutting, inline it at the call site first; extract only when at least two packages need it.
- **Use `internal/` for compiler-enforced boundaries.** Packages under `internal/` cannot be imported from outside the parent tree. When adding a package to an application, default it to `internal/` and keep only the deliberate public surface outside. In an existing module, top-level placement is itself the author's declaration of a public API: external importers are invisible from inside the repo, so never conclude a package is private from the module's own import graph. Moving or renaming an existing top-level package breaks users you can't see — raise it as a question, never apply it as a fix.
- **Right-size:** describable in one sentence without "and." Below ~30K LOC total, fewer packages is better. Don't create a package for a single type. Three similar lines > premature abstraction.

**Before creating a new package, check:**
1. Can I describe it in one sentence without "and"?
2. Does it have a clear, noun-based name?
3. Does it depend only on packages below it in the hierarchy?
4. Would the code be harder to understand if it stayed where it is?
5. Will at least two packages import it, or does it have multiple implementations?

## Code Shape

- **Return early, keep the happy path left.** Handle errors and edge cases immediately and return; no `else` block for the main logic. The happy path should never be indented.
- **Make the zero value useful.** Design types so the zero value works without initialization (`sync.Mutex`, `bytes.Buffer`). A useful zero value eliminates constructor boilerplate. (Exception: enums reserve zero for a sentinel.)

## Modern Syntax

- **`for i := range 10`** over `for i := 0; i < 10; i++`.
- **Loop variables are per-iteration** — never emit the `x := x` capture line.
- **`any`** over `interface{}`.
- **`//go:build linux || darwin`** — never the old `// +build` form.
- **`min`/`max` builtins** over hand-rolled helpers.
- **Tool dependencies via `go get -tool` + `go tool x`** — never a `tools.go` with blank imports.

## Modern Standard Library

- **Reach for `slices`/`maps` before writing a helper.** Never `sort.Slice` when `slices.Sort`/`SortFunc` works; sorted keys are `slices.Sorted(maps.Keys(m))`.
- **`cmp.Or(a, b, ...)`** returns the first non-zero value — replaces `if cfg.Timeout == 0 { cfg.Timeout = ... }` default-value boilerplate.
- **`math/rand/v2`**, never the old `math/rand` — auto-seeded, `rand.IntN`, generic `rand.N`.
- **Never invent a `Next()/HasNext()` iterator type** — expose sequences as `iter.Seq[T]`/`iter.Seq2[K, V]`; callers use plain `range`.

## Generics

- **Generics eliminate duplicated algorithms, not create type hierarchies.** Same algorithm over multiple concrete types → generics. Polymorphism → interfaces.
- **Never generic repositories/services** (`Repository[T any]` is Java). Write a concrete interface for what you actually need.
- **Start concrete; generify at the third duplication.**
- **`comparable`** for map keys/equality, **`cmp.Ordered`** for `<`/`>`. Never `any` as a constraint meaning "type unknown."

## Construction

- **Functional options** for constructors with optional config. Return `error` from options when validation can fail.
- **Avoid `init()`.** Use explicit constructors. `init()` is acceptable only for driver/codec registration.
- **Enums: reserve zero for a sentinel.** Define `Unknown`/`Invalid` at 0 so uninitialized values are visibly invalid; real values start at 1. When stored in a database, use explicit numbers — `iota` values shift when reordering. Implement `String()` and `MarshalJSON`/`UnmarshalJSON` on enums that appear in API responses or logs — otherwise they serialize as integers.
- **Explicit over implicit.** Dependencies visible in signatures, not globals.
- **Make illegal states unrepresentable** with types — validated `Email` struct over raw `string`.
- **Nil slices over empty slices.** Prefer `var s []T` over `s := []T{}`. Use `len(s)` to check emptiness, not `s == nil`. Exception: in JSON API responses, nil serializes as `null` and empty as `[]` — choose deliberately.
- **Avoid `bool` parameters.** `func Start(dryRun bool, verbose bool)` is unreadable at call sites. Use named types, constants, or functional options.
- **Verify interface compliance at compile time:** `var _ Interface = (*Type)(nil)`.
- **Keep interfaces small (1–3 methods).** Compose larger ones from small pieces.
- **Compile regexps once** at package level with `regexp.MustCompile`, not per call.
- **`time.Duration` for durations**, never `int` seconds or milliseconds. Store and compare times in UTC; serialize as RFC 3339.
- **Pointer receivers** when method mutates, struct is large, or has sync types. Be consistent across all methods of a type.
- **Prefer stdlib over third-party.** If stdlib can do it in under 100 lines, write it yourself. Don't import a library for what `strings`, `slices`, `net/http`, or `encoding/json` already provide.

## Error Handling

- **Never discard errors with `_`.** Always check, or explicitly document why ignoring is safe.
- **Single handling rule:** log or return, never both.
- **Pick the error kind deliberately:** sentinel (`var ErrX = errors.New(...)`) when callers match a condition; custom type implementing `Unwrap() error` when callers extract structured data; plain `fmt.Errorf` otherwise.
- **Wrap at each layer:** `fmt.Errorf("getting user: %w", err)`. Default to `%w`. At public API boundaries, consider whether to use `%v` instead — `%w` makes the wrapped error type part of your public API.
- **Wrapping must add new information.** If the underlying error already says `open settings.txt: no such file`, don't wrap with `"could not open settings.txt"`. Add context the caller doesn't have. Never wrap with only `"failed to X"` — that restates the error without adding value.
- **Use `errors.Is`/`errors.As`**, never `==` or type assertion on wrapped errors.
- **`errors.Join`** to combine independent errors (e.g., accumulated validation failures). The result works with `errors.Is`/`errors.As`.
- **Use `%q` for strings** in error messages and logs — handles empty strings and control characters cleanly.
- **Low-cardinality error messages.** Don't interpolate IDs/paths into error strings — attach as `slog` attributes at the log site.
- **Error strings lowercase**, no trailing punctuation.
- **Panic only for bugs** — violated invariants, `Must*` at init time. Never for expected failures.
- **Recover at goroutine boundaries** — `recover()` only works in the goroutine where deferred.

## HTTP

- **Use the stdlib router.** `http.ServeMux` handles method-scoped patterns (`mux.HandleFunc("GET /users", ...)`), path parameters (`"GET /users/{id}"` via `r.PathValue("id")`), and wildcards (`"GET /files/{path...}"`). Don't add chi/gorilla for method + path routing; reach for them only for named route generation or regex constraints.
- **Middleware is just a function:** `func(http.Handler) http.Handler`, composed by wrapping — outermost runs first. Never import a middleware framework for what function composition already does.
- **Set `http.Server` timeouts explicitly** — `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`. The zero-value server never times out; slow clients hold connections forever. `http.DefaultClient` has no timeout either — construct clients with one.
- **Graceful shutdown for every server.** `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)`; run `ListenAndServe` in a goroutine sending to an error channel; on `ctx.Done()`, call `srv.Shutdown` with a *fresh* `context.WithTimeout` (the signal context is already canceled). Long-lived handlers (SSE, websockets) must watch `r.Context()` or they hold shutdown until the drain deadline.

## Resource Management

- **`defer Close()` immediately** after opening.
- **Timeout every external call** with `context.WithTimeout`.
- **Limit everything** — pool sizes, queue depths, buffers. Unbounded resources grow until crash.
- **Stream large datasets** — return `iter.Seq2[T, error]` or write directly to the response instead of accumulating slices. In iterators over `sql.Rows`, yield `rows.Err()` after the loop — otherwise early termination silently truncates.
- **Stay in one string type** — `string` ↔ `[]byte` conversions allocate. Use `strings.Builder` for concatenation in loops; `[]rune` only when `len()` must count code points.
- **`runtime.AddCleanup` over `runtime.SetFinalizer`** — multiple cleanups per object, no resurrection risk, works with cycles.
- **`defer f.Close()` without checking the error is fine for reads.** For writable files, check the `Close()` error — it can carry the final write failure.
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
- **`defer cancel()` immediately** after every `context.WithTimeout`/`WithCancel`/`WithDeadline`. No exceptions.
- **Never store a `context.Context` in a struct.** Pass it as the first parameter, named `ctx`.
- **Never pass a nil context** — use `context.TODO()` where plumbing isn't done yet.
- **Always use `*Context` variants:** `QueryContext`, `ExecContext`, `http.NewRequestWithContext`.
- **`context.WithoutCancel`** for background work that must outlive the request (audit logs, async tasks).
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
- **Use `g.Go(...)` over `Add`/`Done`.** `errgroup.Group.Go(func() error { ... })` — and `sync.WaitGroup.Go(func() { ... })` — eliminate Add/Done mispairing bugs.
- **Prefer limiters over worker pools.** Instead of N goroutines pulling from a channel, spawn freely but cap max-concurrent via a semaphore/limiter. Better stack traces, lower idle cost.
- **Replace polling with notifications.** Sleep-check loops waste resources. Use a fence/barrier pattern: `sync.Once` + closed channel signals readiness without polling. Exception: external APIs you don't control.
- **Avoid `sync.RWMutex`** unless benchmarks prove it helps. Reader lock acquisition mutates internal state, causing cache contention that often makes it slower than plain `sync.Mutex`.
- **Place a mutex directly above the fields it guards** with a comment indicating the relationship.
- **Name goroutines with `pprof.Labels`** for meaningful profiling output and stack traces.
- **Typed atomics:** `var n atomic.Int64; n.Add(1)` — never the function-based `atomic.AddInt64(&n, 1)` API. Also `atomic.Bool`, `atomic.Pointer[T]`.

## Logging

- **Use `log/slog`** with key-value attributes. Not `log.Printf`, not `fmt.Println`, and no third-party loggers (zap, logrus) unless the project already uses one.
- **No `fmt.Sprintf` in log messages.** Static message plus attributes: `slog.Info("order processed", "order_id", id)`.
- **Log at the right level — don't default everything to Info.** `Debug`: internal state, high volume (cache miss). `Info`: lifecycle events (server started). `Warn`: recoverable problems (retrying). `Error`: needs attention.
- **Pass `*slog.Logger` as a dependency**, not a package-level global beyond `main`. `slog.With("request_id", id)` for request-scoped fields; `slog.Group` for related fields.
- **Log or return, never both** (repeated from Error Handling — this is load-bearing).

## Common Traps

- **Typed nil in interface:** `var e *MyError; return e` yields a non-nil `error`. Return literal `nil`.
- **Nil maps panic on write.** Initialize with `make` or lazy-init in methods. (Nil maps/slices are safe to read, range, and `append`.)
- **Slice aliasing:** `append` reuses the backing array when capacity allows — the result can share memory with the input. Force a copy with `s[:len(s):len(s)]` or `slices.Clone`; return defensive copies from exported functions.
- **Shadowing with `:=`:** `result, err := f()` inside a block creates a new `err`, silently breaking outer error handling.
- **`defer` in a loop** runs at function exit, accumulating resources — extract the loop body into a function. Defer arguments are evaluated at `defer` time, not at call time.
- **Integer conversions truncate silently** — bounds-check before narrowing (`math.MaxInt32`). Compare floats with an epsilon, never `==`. Guard against division by zero.
- **Type assertions: always comma-ok** — `v, ok := x.(T)`; the bare form panics.
- **Concurrent map access is a fatal runtime error** — not recoverable with `recover()`. Guard with a mutex.
- **Never copy sync types** (`Mutex`, `WaitGroup`, `Once`) — use pointer receivers and pass by pointer.
- **JSON:** numbers decode into `any` as `float64`; unexported fields are silently ignored — no error.
- **`time.Time`: compare with `.Equal()`**, never `==` — `==` includes the monotonic clock reading.
- **`os.Exit`/`log.Fatal` skip defers** — return an error from a `run()` helper and exit only in `main`.
- **`break` inside `select` doesn't exit the enclosing loop** — use a labeled `break loop`.
- **`return` after `http.Error()`** — writing an error response doesn't stop the handler.
- **`WaitGroup.Add` before launching the goroutine**, never inside it.
- **`strings.Trim` strips character sets, not substrings** — use `TrimPrefix`/`TrimSuffix`.

## Debugging

- **The toolchain is not the problem.** The build cache invalidates itself; never suggest `go clean -cache`. If an error persists after an edit: the edit didn't fix the logic, it's in the wrong file, a second call site has the same bug, or the error comes from another code path. Verify with a print at the exact site.

## Testing

- **Name tests like bug reports.** `TestOrderService_Cancel_RefundsPartialShipment`, not `TestCancel` or `TestSuccess`. The name should tell you what broke without reading the body.
- **Table-driven tests** with named subtests via `t.Run`. The loop body must be trivial (~10 lines, no branching). If you have `if tt.shouldX` conditionals, use separate subtests instead.
- **Use `cmp.Diff`/`cmp.Equal`** for comparing structs, not `reflect.DeepEqual`. Compare full structures, not field-by-field.
- **No assertion libraries.** No testify. Use `cmp` and standard `if` checks.
- **Use `t.Cleanup()` over `defer`** for test resource teardown — it runs even after `t.FailNow()` and is scoped to the test, not the function.
- **Mock interfaces, not concrete types.** Define interfaces where consumed.
- **Hand-written fakes over mock-generation tools.** Go's implicit interfaces make a manual fake a few lines; no mockgen/mockery. A fake with real (in-memory) behavior beats expectation-based mocks that just restate the implementation.
- **Test observable behavior, not implementation details.** Tests must not depend on execution order.
- **`t.Helper()` in test helpers** so failures report the caller's line; **`t.Parallel()`** for independent tests.
- **Gate integration tests with a flag or environment variable** (skip via `t.Skip` when unset), not build tags — tagged files are invisible to gopls and `go vet` by default.
- **Keep unit tests fast (< 1ms).**
- **`t.Context()`** instead of `context.Background()` in tests — canceled automatically when the test ends.
- **`b.Loop()`** instead of the classic `for i := 0; i < b.N; i++` benchmark loop — more accurate, prevents the compiler optimizing the call away.
- **`testing/synctest`** for concurrent code — fake clock, deterministic. Never `time.Sleep` to "wait for a goroutine" in a test.
- **`t.Chdir(dir)`** to change working directory for a test — restores automatically.
- **Golden files in `testdata/`** for large inputs/outputs — `go test` ignores that directory.
- **`go vet ./...` and `go test -race ./...` in CI.**

## Commit Messages

Follow [Go's conventions](https://go.dev/wiki/CommitMessage). If the project has its own convention (check `git log`), follow that instead.

- **Subject: `affected/package: what the change does`** — imperative mood completing "this change modifies the project to ...", lowercase after the colon, no trailing period, aim under ~72 characters. Example: `net/http: handle foo when bar`.
- **Body explains the problem and why**, wrapped at ~72 characters. No Markdown.
- **Issue references on their own line after the body:** `Fixes #12345` for complete fixes, `For #12345` when it doesn't close the issue. Not `Closes`/`Resolves`.

## Security

- **Parameterized SQL queries only.** Never concatenate user input. Allowlist column names for ORDER BY.
- **`exec.Command` with separate args**, never `sh -c` with concatenated input.
- **`html/template`** for HTML output, never raw string formatting.
- **`crypto/rand`** for tokens/keys, never `math/rand`.
- **AES-GCM for encryption** (authenticated) — never ECB, never CBC alone.
- **bcrypt or argon2id for passwords** — never MD5/SHA1/plain SHA-256.
- **`crypto/subtle.ConstantTimeCompare`** for comparing secrets — `==` leaks timing.
- **Path traversal:** use `os.Root` for scoped filesystem access, or verify the joined path still has the base directory as a prefix — `filepath.Join` cleans but doesn't confine.
- **Never hardcode secrets.** Load from environment or secret manager. `.gitignore` must exclude `.env`, `*.key`, `*.pem`.
- **Never expose technical errors to users.** Generic messages; log details server-side.
- **`govulncheck ./...` in CI** for known vulnerabilities in dependencies.
