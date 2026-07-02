# Go + Encore Conventions

Rules and decisions for Go code on Encore. Only items that override or disambiguate LLM defaults.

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

## Package Structure

- **Feature-based grouping over classification.** No `models/`, `controllers/`, `views/`. Each package owns a complete slice of functionality. Ask: "when I change feature X, which files do I touch?" Those belong together.
- **In Encore, each service is a package.** A package becomes a service the moment it defines an `//encore:api` endpoint. Package name = service name. Sub-packages are internal to the service — they cannot define endpoints.
- **Encore apps typically have no root vocabulary package.** The `//encore:api` annotations define service contracts. Shared domain types (if any) can live in a plain package with no endpoints. For non-Encore Go projects: the root package defines vocabulary only — core types, interfaces, constants — but only when multiple packages abstract over multiple implementations.
- **Multiple implementations as sub-packages** (for non-service helper packages or internal organization within a service). The parent names the concept and children name the variant: `store/inprocess/`, `store/remote/`, `store/storecache/`. Variants import the root interface, never each other. In Encore, service sub-packages cannot define `//encore:api` endpoints. Decorators (caching, permissions, logging) are also sub-packages — they wrap the interface without knowing which implementation is inside.
- **When two packages need each other**, they're either one package or they need a shared interface in a third. Don't fight the cycle with tricks. Between services, break cycles with pub/sub instead of mutual API calls.
- **Don't create interfaces prematurely.** Start concrete. Extract an interface when a second consumer or test mock demands it.
- **Interface placement depends on context.** For non-service packages: define interfaces where consumed, not where implemented. For Encore services that need type-safe mocking: define a `ServiceName.Interface` in the service package for use with `et.MockService[T]` — but only when you are actually writing such a test, not speculatively.
- **Accept interfaces, return structs.** Never return interfaces from constructors.
- **Dependencies flow one direction:** cmd → features → framework → root types → utilities. No cycles. Cross-cutting packages (errors, logging, config) sit at the bottom — they must never import domain packages. In Encore, inter-service communication goes through API calls, not direct imports.
- **Name packages as singular nouns** describing contents: `user`, `blog`, `access`. Never `utils`, `helpers`, `common`, `base`, `manager`.
- **Helpers belong with the concept they serve.** A date formatter for invoices belongs in `invoice`. If a helper is genuinely cross-cutting, inline it at the call site first; extract only when at least two packages in different services need it.
- **Right-size:** describable in one sentence without "and." Below ~30K LOC total, fewer packages is better. Don't create a package for a single type. Three similar lines > premature abstraction.
- **System directories** group related Encore services with no runtime behavior: `payments/billing/`, `payments/invoice/`.

**Before creating a new package, check:**
1. Can I describe it in one sentence without "and"?
2. Does it have a clear, noun-based name?
3. Does it depend only on packages below it in the hierarchy?
4. Would the code be harder to understand if it stayed where it is?
5. Will at least two packages import it, or does it have multiple implementations?

## Construction

- **Functional options** for constructors with optional config. Return `error` from options when validation can fail.
- **Avoid `init()` for application logic.** Use explicit constructors. `init()` is acceptable only for driver/codec registration.
- **Encore infrastructure requires package-level `var` declarations.** This is a compiler constraint, not a general best practice. Infrastructure (databases, caches, topics, cron, subscriptions) must be declared as package-level variables — including `var _ = pubsub.NewSubscription(...)` and `var _ = cron.NewJob(...)`. Encore's compiler analyzes these declarations. Do not wrap them in constructors or move them into `initService()`.
- **Encore infrastructure globals are used directly at call sites** — do not inject them into the service struct or pass them as parameters. `tododb.Exec(ctx, ...)` is correct.
- **Non-Encore dependencies** use explicit injection via `//encore:service` struct and `initService()`. Dependencies visible in signatures, not globals.
- **Enums: always define a zero-value sentinel** (`Unknown`/`Invalid` at 0) so uninitialized values are visibly invalid. When stored in a database, use explicit numbers — `iota` values shift when reordering. Implement `String() string` and `MarshalJSON`/`UnmarshalJSON` on enums that appear in API responses or logs — without these, they serialize as integers.
- **Make illegal states unrepresentable** with types — validated `Email` struct over raw `string`.
- **Pointer receivers** when method mutates, struct is large, or has sync types. Be consistent across all methods of a type.
- **Nil vs empty slices matter for JSON.** `var s []T` (nil) serializes as `null`; `s := []T{}` (empty) serializes as `[]`. Choose deliberately in API response types.
- **Keep interfaces small (1–3 methods).** Compose larger ones from small pieces.
- **Compile regexps once** at package level with `regexp.MustCompile`, not per call.

## Error Handling

- **Never discard errors with `_`.** Always check or explicitly document why it's safe to ignore.
- **Single handling rule:** log or return, never both.
- **Wrap non-Encore errors at each layer:** `fmt.Errorf("getting user: %w", err)`. Use `%w` internally, `%v` at non-Encore public API boundaries. This rule applies only to plain `error` values — never to `*errs.Error`.
- **Never wrap `*errs.Error` with `fmt.Errorf`** — it destroys the structured error code and HTTP status mapping. Return `*errs.Error` values directly through the entire Encore call chain.

```go
// WRONG — destroys the NotFound → 404 mapping:
return fmt.Errorf("getting user: %w", &errs.Error{Code: errs.NotFound, Message: "not found"})

// CORRECT:
return &errs.Error{Code: errs.NotFound, Message: "user not found"}
```

- **Inter-service errors preserve their code.** When service A calls service B and B returns `errs.NotFound`, A receives a `*errs.Error` with the same code. Check with `errors.As`, not string matching. Do not re-wrap before returning from an endpoint.
- **Use `errors.Is`/`errors.As`**, never `==` or type assertion on wrapped errors. For Encore databases, use `sqldb.ErrNoRows` not `sql.ErrNoRows`.
- **For internal (non-endpoint) errors, pick the kind deliberately:** sentinel (`var ErrX = errors.New(...)`) when callers match a condition; custom type implementing `Unwrap() error` when callers extract structured data; plain `fmt.Errorf` otherwise. Translate to `*errs.Error` at the endpoint boundary.
- **`errors.Join`** to combine independent errors (e.g., accumulated validation failures). The result works with `errors.Is`/`errors.As`.
- **Low-cardinality error messages.** Don't interpolate IDs/paths into error strings — attach as `rlog` attributes at the log site.
- **Error strings lowercase**, no trailing punctuation.
- **Panic only for bugs** — violated invariants, `Must*` at init time. Never for expected failures.
- **Recover at goroutine boundaries** — `recover()` only works in the goroutine where deferred.
- **Never expose technical errors to users.** Encore's `errs.Error.Message` is the user-facing message — keep it domain-level ("board not found"), never technical ("sql: no rows in result set").
- **Encore errors** use `encore.dev/beta/errs` with HTTP status code mapping:

```go
return &errs.Error{Code: errs.NotFound, Message: "not found"}

// Builder pattern with metadata
eb := errs.B().Meta("id", params.ID)
return eb.Code(errs.NotFound).Msg("not found").Err()
```

Codes: OK, Canceled, Unknown, InvalidArgument, NotFound, AlreadyExists, PermissionDenied, Unauthenticated, ResourceExhausted, FailedPrecondition, Aborted, OutOfRange, Unimplemented, Internal, Unavailable, DataLoss.

## Resource Management

- **`defer Close()` immediately** after opening.
- **Timeout every external call** with `context.WithTimeout`.
- **Limit everything** — pool sizes, queue depths, buffers. Unbounded resources grow until crash.
- **Stream large datasets** — return `iter.Seq2[T, error]` or use a raw endpoint that writes directly to the response instead of accumulating slices. In iterators over rows, yield `rows.Err()` after the loop — otherwise early termination silently truncates.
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

## Concurrency

- **Never start a goroutine without a plan to stop it.** Every goroutine needs a shutdown signal (`context.Context` or `done chan struct{}`) and the caller must wait for it to finish (via `sync.WaitGroup` or similar).
- **Do not add goroutines or mutexes preemptively.** Encore handlers are already concurrent at the service level. Only add handler-level concurrency when there is a concrete, measured need for parallelism.
- **Goroutines spawned in Encore handlers die when the handler returns** — the request context is cancelled. For fire-and-forget background work, prefer publishing to a pub/sub topic. If you must use a goroutine, use `context.WithoutCancel`, but note it won't be traced by Encore.

## Context

- **Propagate the same context** through the entire call chain. Never create `context.Background()` mid-request. Encore propagates context automatically for inter-service calls.
- **Never store a `context.Context` in a struct.** Pass it as the first parameter, named `ctx`.
- **Never pass a nil context** — use `context.TODO()` where plumbing isn't done yet.
- **`defer cancel()` immediately** after every `context.WithTimeout`/`WithCancel`/`WithDeadline`. No exceptions.
- **Always use `*Context` variants:** `QueryContext`, `ExecContext`, `http.NewRequestWithContext`.
- **`context.WithoutCancel`** for non-Encore background work that must outlive the request (audit logs, async goroutines). Do not use for Encore inter-service calls — it breaks distributed tracing.
- **Context values only for request-scoped metadata** (trace ID, user ID). Never for function parameters, config, or dependencies. Use unexported key types. Encore handles trace propagation automatically.

## Logging

- **Use `rlog` (`encore.dev/rlog`)** for all logging in Encore services. It integrates with Encore's tracing and structured logging automatically.

```go
rlog.Info("order processed", "order_id", orderID, "total", total)
rlog.Error("payment failed", "order_id", orderID, "err", err)
```

- **Never use `log.Printf`, `fmt.Println`, or `slog` for logging.** These bypass Encore's trace correlation. Use `rlog`.
- **No `fmt.Sprintf` in log messages.** Use key-value attributes directly.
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
- **`break` inside `select` doesn't exit the enclosing loop** — use a labeled `break loop`.
- **`return` after `http.Error()`** in raw endpoints — writing an error response doesn't stop the handler.
- **`WaitGroup.Add` before launching the goroutine**, never inside it.
- **`strings.Trim` strips character sets, not substrings** — use `TrimPrefix`/`TrimSuffix`.

## Testing

- **Table-driven tests** with named subtests via `t.Run`.
- **Mock interfaces, not concrete types.** Define interfaces where consumed.
- **Test observable behavior, not implementation details.** Tests must not depend on execution order.
- **`t.Helper()` in test helpers** so failures report the caller's line; **`t.Parallel()`** for independent tests.
- **`go test -race ./...` in CI.**
- **Run Encore tests with `encore test ./...`** (supports all `go test` flags, built-in tracing at localhost:9400).
- **Encore mocking:**

```go
et.MockEndpoint(products.GetPrice, mockFunc)       // mock single endpoint
et.MockService("products", &products.Service{...})  // mock entire service
et.MockService[products.Interface]("products", &m{}) // type-safe mock
et.NewTestDatabase()                                 // isolated, fully migrated test DB
et.EnableServiceInstanceIsolation()                  // per-test instances (shared by default)
et.SetCfg(cfg.SendEmails, true)                      // config override
et.Topic(Signups).PublishedMessages()                // pub/sub assertions
auth.WithContext(ctx, auth.UID("uid"), &data{})      // auth in tests
```

- Mock an endpoint for all tests in a package by calling `et.MockEndpoint` in `TestMain`.
- Test databases run in a separate cluster optimized for speed — no manual setup.

## Security

- **Parameterized SQL queries only.** Never concatenate user input. Allowlist column names for ORDER BY.
- **`exec.Command` with separate args**, never `sh -c` with concatenated input.
- **`html/template`** for HTML output, never raw string formatting.
- **`crypto/rand`** for tokens/keys, never `math/rand`.
- **AES-GCM for encryption** (authenticated) — never ECB, never CBC alone.
- **bcrypt or argon2id for passwords** — never MD5/SHA1/plain SHA-256.
- **`crypto/subtle.ConstantTimeCompare`** for comparing secrets — `==` leaks timing.
- **Path traversal:** use `os.Root` for scoped filesystem access, or verify the joined path still has the base directory as a prefix — `filepath.Join` cleans but doesn't confine.
- **`govulncheck ./...` in CI** for known vulnerabilities in dependencies.
- **Never hardcode secrets.** In Encore, use the built-in secrets manager:

```go
var secrets struct {
    GitHubAPIToken string
}
// CLI: encore secret set --type production GitHubAPIToken
// Local override: .secrets.local.cue
```

---

## What Encore Handles (Do Not Reimplement)

- **No `main.go` or `cmd/` directory.** Encore generates the entry point from `//encore:api` annotations.
- **No `database/sql` or raw driver imports** (`github.com/lib/pq`, `pgx`, etc.). All database access goes through `encore.dev/storage/sqldb`. No connection strings.
- **No `os.Getenv` for configuration.** Use `config.Load[*Config]()` with typed `config.Bool`, `config.String`, etc. Config values are resolved at runtime — do not read them at package init time.
- **No `http.Handler` middleware chains.** Standard Go middleware wrapping patterns do not work with Encore endpoints. Use `//encore:middleware` only.
- **No CORS handling in application code.** CORS is managed by Encore Cloud / `encore.app` configuration. Writing CORS middleware will conflict with the platform.
- **No health-check endpoints** (`/health`, `/ping`, `/ready`). Encore provides built-in health monitoring.
- **No manual request logging, tracing, or metrics middleware.** Encore instruments all endpoints automatically. Do not add middleware for these concerns.
- **Do not duplicate `Validate()` logic in handler bodies.** Encore calls `Validate()` before the handler runs. Re-checking the same conditions is dead code.
- **Prefer stdlib and Encore built-ins over third-party libraries** unless explicitly instructed otherwise.

---

## Encore API Reference

### API Definition

```go
//encore:api public method=GET path=/user/:id
func GetUser(ctx context.Context, id string) (*User, error) { ... }
```

Access: `public` (anyone on the internet), `private` (app-internal + cron jobs), `auth` (public but requires valid authentication). Path params `:name` (anywhere in the path), wildcards `*name` (must be the final segment).

Request locations: `header` tag, `query` (default GET/HEAD/DELETE), `json` body (default others).

Sensitive: `encore:"sensitive"` field tag or `sensitive` on annotation.

Valid signatures:

```go
func Foo(ctx context.Context, p *Params) (*Response, error)
func Foo(ctx context.Context) (*Response, error)
func Foo(ctx context.Context, p *Params) error
func Foo(ctx context.Context) error
```

### Raw Endpoints

```go
//encore:api public raw method=POST path=/webhook/:id
func Webhook(w http.ResponseWriter, req *http.Request) {
    id := encore.CurrentRequest().PathParams.Get("id")
}
```

Raw endpoints receive `*http.Request` with no automatic parameter binding — parse path params, query params, and body manually. Use utility functions to reduce boilerplate when parsing query params, headers, and form values from `*http.Request` (e.g., a helper that parses an int query param with a default, or reads and decodes a JSON body).

### Request Validation

Encore automatically calls `Validate() error` on request types after deserialization, before the handler runs. Do not call it manually in handlers.

```go
func (r *MyRequest) Validate() error {
    if !isValidEmail(r.Email) {
        return &errs.Error{Code: errs.InvalidArgument, Message: "invalid email"}
    }
    return nil
}
```

### Authentication

```go
//encore:authhandler
func AuthHandler(ctx context.Context, token string) (auth.UID, *UserData, error) { ... }
```

Structured params for cookies, headers, and query parameters:

```go
type MyAuthParams struct {
    SessionCookie *http.Cookie `cookie:"session"`
    ClientID      string       `query:"client_id"`
    Authorization string       `header:"Authorization"`
}
```

Usage in handlers: `auth.UserID()`, `auth.Data()`.

`auth.UserID()` returns `(auth.UID, bool)`. In a `public` endpoint with no authenticated user it returns `("", false)` — check the bool, don't compare the UID against the empty string. Rely on it only in `auth` endpoints.

### Middleware

```go
//encore:middleware global target=all
func TimeoutMiddleware(req middleware.Request, next middleware.Next) middleware.Response {
    ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
    defer cancel()
    return next(req.WithContext(ctx))
}
```

Targets: `target=all`, `target=tag:cache`. Global before service-specific, ordered by filename. Can be a service method (`func (s *Service) MyMiddleware(...)`) for dependency injection. Do not use middleware for validation, logging, tracing, or metrics — Encore handles those automatically (see What Encore Handles above).

### Service Initialization

```go
//encore:service
type Service struct { client *sendgrid.Client }

func initService() (*Service, error) {
    client, err := sendgrid.NewClient()
    return &Service{client: client}, err
}
```

Shutdown: `func (s *Service) Shutdown(force context.Context)`. The `force` context has a short deadline — use it only as a hard-stop signal, not for new outgoing calls.

### Inter-Service Calls

```go
import "encore.app/hello"
resp, err := hello.Ping(ctx, &hello.PingParams{Name: "World"})
```

### Infrastructure — Declarative Globals

```go
// SQL Database
var tododb = sqldb.NewDatabase("todo", sqldb.DatabaseConfig{Migrations: "./migrations"})
// Migrations: service/migrations/1_description.up.sql (sequential, no gaps, no down migrations)
// Per-service databases by default. Share across services: sqldb.Named("other-db")

// In handler code:
_, err := tododb.Exec(ctx, `INSERT INTO items (id, title) VALUES ($1, $2)`, id, title)
err = tododb.QueryRow(ctx, `SELECT id, title FROM items LIMIT 1`).Scan(&item.ID, &item.Title)
// errors.Is(err, sqldb.ErrNoRows) for no results

// Caching (Redis-based; keyspaces for strings, ints, floats, structs, sets, ordered lists)
var cluster = cache.NewCluster("my-cache", cache.ClusterConfig{EvictionPolicy: cache.AllKeysLRU})
var counter = cache.NewIntKeyspace[auth.UID](cluster, cache.KeyspaceConfig{
    KeyPattern: "requests/:key", DefaultExpiry: cache.ExpireIn(10 * time.Second),
})

// Pub/Sub
var Signups = pubsub.NewTopic[*SignupEvent]("signups", pubsub.TopicConfig{
    DeliveryGuarantee: pubsub.AtLeastOnce,
})
// In handler code:
messageID, err := Signups.Publish(ctx, &SignupEvent{UserID: id})

// Subscribe (in the consuming service)
var _ = pubsub.NewSubscription(user.Signups, "send-welcome-email",
    pubsub.SubscriptionConfig[*SignupEvent]{
        Handler:      SendWelcomeEmail,
        MaxRetries:   10,
        MinRetryDelay: 1 * time.Second,
        MaxRetryDelay: 5 * time.Minute,
    },
)
```

**Pub/Sub rules:**
- `AtLeastOnce` handlers **must be idempotent** — messages can be redelivered. Before writing the handler, identify the idempotency key and guard against duplicate processing.
- Return `nil` for non-retryable errors (malformed messages, validation failures) — returning an error triggers retry and can block the subscription.
- `ExactlyOnce` available but has throughput limits.
- Transactional outbox pattern via `outbox.Bind` for database + pub/sub consistency.

```go
// Object Storage (cloud-agnostic: S3, GCS, S3-compatible)
var pics = objects.NewBucket("profile-pictures", objects.BucketConfig{Versioned: false})
// Operations: Upload, Download, List, Remove, Attrs, Exists

// Cron Jobs
var _ = cron.NewJob("welcome-email", cron.JobConfig{
    Title: "Send welcome emails", Every: 2 * cron.Hour, Endpoint: SendWelcomeEmail,
})
// Cron jobs do not run during `encore run` (local dev). Test cron logic by calling the endpoint directly.

// Configuration — use config.Bool, config.String etc., not plain Go types
// Config values are runtime-only — do not read at package init time.
var cfg = config.Load[*Config]()
type Config struct {
    ReadOnly config.Bool
    Example  config.String
}

// Secrets
var secrets struct { GitHubAPIToken string }

// Metadata
meta := encore.Meta()          // AppID, APIBaseURL, Environment, Build, Deploy
req := encore.CurrentRequest() // Service, Endpoint, Path, StartTime
```

### CLI Quick Reference

```bash
encore run                              # run app
encore test ./...                       # test
encore db shell <name>                  # psql shell
encore db conn-uri <name>               # connection string
encore db proxy                         # local proxy to databases
encore db reset                         # reset databases
encore secret set --type production X   # set secret
encore gen client --lang=typescript     # generate API client
```
