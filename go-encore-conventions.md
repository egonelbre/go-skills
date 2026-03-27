# Go + Encore Conventions

Rules and decisions for Go code on Encore. Only items that override or disambiguate LLM defaults.

## Guiding Principle

Package structure exists to manage cognitive load. Working memory holds ~4 items. Every package boundary, import, and indirection is a cost. Organize for the humans reading the code — not for architectural purity. When a rule below doesn't clearly apply, choose whichever option minimizes the mental effort to understand and change the code.

## Package Structure

- **Feature-based grouping over classification.** No `models/`, `controllers/`, `views/`. Each package owns a complete slice of functionality. Ask: "when I change feature X, which files do I touch?" Those belong together.
- **In Encore, each service is a package.** A package becomes a service the moment it defines an `//encore:api` endpoint. Package name = service name. Sub-packages are internal to the service — they cannot define endpoints.
- **Encore apps typically have no root vocabulary package.** The `//encore:api` annotations define service contracts. Shared domain types (if any) can live in a plain package with no endpoints. For non-Encore Go projects: the root package defines vocabulary only — core types, interfaces, constants — but only when multiple packages abstract over multiple implementations.
- **Multiple implementations as sub-packages** (for non-service helper packages or internal organization within a service). The parent names the concept and children name the variant: `store/inprocess/`, `store/remote/`, `store/storecache/`. Variants import the root interface, never each other. In Encore, service sub-packages cannot define `//encore:api` endpoints.
- **Don't create interfaces prematurely.** Start concrete. Extract an interface when a second consumer or test mock demands it.
- **Define interfaces where consumed**, not where implemented. Exception: Encore services may define their own interface (e.g., `products.Interface`) for type-safe mocking via `et.MockService`.
- **Accept interfaces, return structs.** Never return interfaces from constructors.
- **Dependencies flow one direction:** cmd → features → framework → root types → utilities. No cycles. Cross-cutting packages (errors, logging, config) sit at the bottom — they must never import domain packages. In Encore, inter-service communication goes through API calls, not direct imports.
- **Name packages as singular nouns** describing contents: `user`, `blog`, `access`. Never `utils`, `helpers`, `common`, `base`, `manager`.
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
- **Avoid `init()`.** Use explicit constructors. `init()` is acceptable only for driver/codec registration.
- **Encore declarative globals are the Encore-idiomatic replacement for `init()`.** Infrastructure (databases, caches, topics, cron, subscriptions) must be declared as package-level variables — including `var _ = pubsub.NewSubscription(...)` and `var _ = cron.NewJob(...)`. Encore's compiler analyzes these declarations. Do not wrap them in constructors or move them into `initService()`.
- **Encore infrastructure globals are used directly at call sites** — do not inject them into the service struct or pass them as parameters. `tododb.Exec(ctx, ...)` is correct.
- **Non-Encore dependencies** use explicit injection via `//encore:service` struct and `initService()`.
- **Enums: always define a zero-value sentinel** (`Unknown`/`Invalid` at 0) so uninitialized values are visibly invalid. When stored in a database, use explicit numbers — `iota` values shift when reordering.
- **Explicit over implicit.** Dependencies visible in signatures, not globals (except Encore infrastructure globals — see above).
- **Make illegal states unrepresentable** with types — validated `Email` struct over raw `string`.
- **Pointer receivers** when method mutates, struct is large, or has sync types. Be consistent across all methods of a type.

## Error Handling

- **Never discard errors with `_`.** Always check or explicitly document why it's safe to ignore.
- **Single handling rule:** log or return, never both.
- **Wrap at each layer:** `fmt.Errorf("getting user: %w", err)`. Use `%w` internally, `%v` at non-Encore public API boundaries.
- **In Encore endpoints, return `*errs.Error` directly** — do not wrap with `fmt.Errorf`, which destroys the structured error code and HTTP status mapping.
- **Use `errors.Is`/`errors.As`**, never `==` or type assertion on wrapped errors. For Encore databases, use `sqldb.ErrNoRows` not `sql.ErrNoRows`.
- **Low-cardinality error messages.** Don't interpolate IDs/paths into error strings — attach as `slog` attributes at the log site.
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

- **Propagate the same context** through the entire call chain. Never create `context.Background()` mid-request. Encore propagates context automatically for inter-service calls.
- **`defer cancel()` immediately** after every `context.WithTimeout`/`WithCancel`/`WithDeadline`. No exceptions.
- **Always use `*Context` variants:** `QueryContext`, `ExecContext`, `http.NewRequestWithContext`.
- **`context.WithoutCancel`** (Go 1.21+) for non-Encore background work that must outlive the request (audit logs, async goroutines). Do not use for Encore inter-service calls — it may disrupt tracing.
- **Context values only for request-scoped metadata** (trace ID, user ID). Never for function parameters, config, or dependencies. Use unexported key types. Encore handles trace propagation automatically.

## Testing

- **Table-driven tests** with named subtests via `t.Run`.
- **Mock interfaces, not concrete types.** Define interfaces where consumed.
- **`go test -race ./...` in CI.**
- **Run Encore tests with `encore test ./...`** (supports all `go test` flags, built-in tracing at localhost:9400).
- **Encore mocking:**

```go
et.MockEndpoint(products.GetPrice, mockFunc)       // mock single endpoint
et.MockService("products", &products.Service{...})  // mock entire service
et.MockService[products.Interface]("products", &m{}) // type-safe mock
et.NewTestDatabase()                                 // isolated test DB
et.EnableServiceInstanceIsolation()                  // per-test instances
et.SetCfg(cfg.SendEmails, true)                      // config override
et.Topic(Signups).PublishedMessages()                // pub/sub assertions
auth.WithContext(ctx, auth.UID("uid"), &data{})      // auth in tests
```

## Security

- **Parameterized SQL queries only.** Never concatenate user input. Allowlist column names for ORDER BY.
- **`exec.Command` with separate args**, never `sh -c` with concatenated input.
- **`html/template`** for HTML output, never raw string formatting.
- **`crypto/rand`** for tokens/keys, never `math/rand`.
- **Never hardcode secrets.** In Encore, use the built-in secrets manager:

```go
var secrets struct {
    GitHubAPIToken string
}
// CLI: encore secret set --type production GitHubAPIToken
// Local override: .secrets.local.cue
```

---

## Encore API Reference

### API Definition

```go
//encore:api public method=GET path=/user/:id
func GetUser(ctx context.Context, id string) (*User, error) { ... }
```

Access: `public`, `private`, `auth`. Path params `:name`, wildcards `*name`.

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

Structured params: `cookie`, `header`, `query` tags. Usage: `auth.UserID()`, `auth.Data()`.

### Middleware

```go
//encore:middleware global target=all
func MyMiddleware(req middleware.Request, next middleware.Next) middleware.Response { ... }
```

Targets: `target=all`, `target=tag:cache`. Global before service-specific, ordered by filename.

### Service Initialization

```go
//encore:service
type Service struct { client *sendgrid.Client }

func initService() (*Service, error) {
    client, err := sendgrid.NewClient()
    return &Service{client: client}, err
}
```

Shutdown: `func (s *Service) Shutdown(force context.Context)`.

### Inter-Service Calls

```go
import "encore.app/hello"
resp, err := hello.Ping(ctx, &hello.PingParams{Name: "World"})
```

### Infrastructure — Declarative Globals

```go
// SQL Database
var tododb = sqldb.NewDatabase("todo", sqldb.DatabaseConfig{Migrations: "./migrations"})
// Migrations: service/migrations/1_description.up.sql
// Share across services: sqldb.Named("other-db")

// Caching
var cluster = cache.NewCluster("my-cache", cache.ClusterConfig{EvictionPolicy: cache.AllKeysLRU})
var counter = cache.NewIntKeyspace[auth.UID](cluster, cache.KeyspaceConfig{
    KeyPattern: "requests/:key", DefaultExpiry: cache.ExpireIn(10 * time.Second),
})

// Pub/Sub
var Signups = pubsub.NewTopic[*SignupEvent]("signups", pubsub.TopicConfig{
    DeliveryGuarantee: pubsub.AtLeastOnce,
})
var _ = pubsub.NewSubscription(user.Signups, "send-welcome-email",
    pubsub.SubscriptionConfig[*SignupEvent]{Handler: SendWelcomeEmail},
)
// AtLeastOnce: subscription handlers MUST be idempotent — messages can be redelivered.
// ExactlyOnce available but has throughput limits.
// Transactional outbox pattern via outbox.Bind for database + pub/sub consistency.

// Object Storage
var pics = objects.NewBucket("profile-pictures", objects.BucketConfig{Versioned: false})

// Cron Jobs
var _ = cron.NewJob("welcome-email", cron.JobConfig{
    Title: "Send welcome emails", Every: 2 * cron.Hour, Endpoint: SendWelcomeEmail,
})
// Cron rules: endpoints must be idempotent, must have no request params,
// signature: func(ctx) error or func(ctx) (*T, error). Do not run locally.

// Configuration — use config.Bool, config.String etc., not plain Go types
var cfg = config.Load[*Config]()
type Config struct {
    ReadOnly config.Bool
    Example  config.String
}

// Secrets
var secrets struct { GitHubAPIToken string }

// Metadata
meta := encore.Meta()          // AppID, Environment
req := encore.CurrentRequest() // Service, Endpoint, Path
```

### CLI Quick Reference

```bash
encore run                              # run app
encore test ./...                       # test
encore db shell <name>                  # psql shell
encore db reset                         # reset databases
encore secret set --type production X   # set secret
encore gen client --lang=typescript     # generate API client
```
