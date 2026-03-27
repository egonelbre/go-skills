# Go + Encore Conventions

Rules and decisions for Go code on Encore. Only items that override or disambiguate LLM defaults.

## Guiding Principle

Package structure exists to manage cognitive load. Working memory holds ~4 items. Every package boundary, import, and indirection is a cost. Organize for the humans reading the code — not for architectural purity. When a rule below doesn't clearly apply, choose whichever option minimizes the mental effort to understand and change the code.

## Package Structure

- **Feature-based grouping over classification.** No `models/`, `controllers/`, `views/`. Each package owns a complete slice of functionality. Ask: "when I change feature X, which files do I touch?" Those belong together.
- **In Encore, each service is a package.** A package becomes a service the moment it defines an `//encore:api` endpoint. Package name = service name. Sub-packages are internal to the service — they cannot define endpoints.
- **Root package defines vocabulary only** — core types, interfaces, constants. No implementation. But only promote an interface to root when multiple packages abstract over multiple implementations. One interface, one implementation → keep them together. In Encore, you rarely need a root interface package — the `//encore:api` annotations handle service contracts.
- **Multiple implementations as sub-packages.** When one interface has several implementations, the parent names the concept and children name the variant: `store/inprocess/`, `store/remote/`, `store/storecache/`. Variants import the root interface, never each other.
- **Don't create interfaces prematurely.** Start concrete. Extract an interface when a second consumer or test mock demands it.
- **Define interfaces where consumed**, not where implemented.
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
- **Encore declarative globals are the exception.** Infrastructure (databases, caches, topics, cron) must be declared as package-level variables — Encore's compiler handles provisioning. Do not wrap in constructors.
- **Non-Encore dependencies** use explicit injection via `//encore:service` struct and `initService()`.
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
- **Always use `*Context` variants:** `QueryContext`, `ExecContext`, `http.NewRequestWithContext`.
- **`context.WithoutCancel`** (Go 1.21+) for background work that must outlive the request (audit logs, async tasks).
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

- **Never expose technical errors to users.** Generic messages; log details server-side.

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
// AtLeastOnce: handlers must be idempotent. ExactlyOnce available.
// Transactional outbox pattern via outbox.Bind for database + pub/sub consistency.

// Object Storage
var pics = objects.NewBucket("profile-pictures", objects.BucketConfig{Versioned: false})

// Cron Jobs (do not run locally, endpoints must be idempotent, no request params)
var _ = cron.NewJob("welcome-email", cron.JobConfig{
    Title: "Send welcome emails", Every: 2 * cron.Hour, Endpoint: SendWelcomeEmail,
})

// Configuration
var cfg = config.Load[*Config]()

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
