# Encore Conventions

Encore-specific overrides and extensions to [go-conventions.md](../go-conventions/go-conventions.md).

**Load `go-conventions.md` first.** This file assumes all of its rules and states only what Encore changes or adds. Where the two conflict, this file wins.

## Package Structure

- **Each service is a package.** A package becomes a service the moment it defines an `//encore:api` endpoint. Package name = service name. Sub-packages are internal to the service — they cannot define endpoints.
- **No root vocabulary package** (overrides the base rule). The `//encore:api` annotations define service contracts. Shared domain types (if any) live in a plain package with no endpoints.
- **No `main.go` or `cmd/` directory** — Encore generates the entry point. The registry/blank-import pattern does not apply — there is no `main`.
- **Inter-service communication goes through API calls**, never direct imports of another service's internals. Break service-level cycles with pub/sub instead of mutual API calls.
- **System directories** group related services with no runtime behavior: `payments/billing/`, `payments/invoice/`.
- **Interface placement for mocking** (extends "define interfaces where consumed"): for Encore services that need type-safe mocking, define a `ServiceName.Interface` in the service package for use with `et.MockService[T]` — but only when actually writing such a test, not speculatively.
- **The `internal/` default does not apply to services** (overrides the base rule) — service packages must sit at the top level or inside a system directory, and a service's sub-packages are already invisible to other services. Use `internal/` only for shared non-service packages.

## Construction

- **Encore infrastructure requires package-level `var` declarations** (overrides "avoid mutable globals" and "explicit over implicit" — this is a compiler constraint). Databases, caches, topics, cron jobs, and subscriptions must be declared as package-level variables — including `var _ = pubsub.NewSubscription(...)` and `var _ = cron.NewJob(...)`. Encore's compiler analyzes these declarations. Do not wrap them in constructors or move them into `initService()`.
- **Infrastructure globals are used directly at call sites** — do not inject them into the service struct or pass them as parameters. `tododb.Exec(ctx, ...)` is correct.
- **Non-Encore dependencies** still use explicit injection, via the `//encore:service` struct and `initService()`.

## Error Handling

- **Never wrap `*errs.Error` with `fmt.Errorf`** — it destroys the structured error code and HTTP status mapping. Return `*errs.Error` values directly through the entire Encore call chain. The base "wrap at each layer" rule applies only to plain `error` values.

```go
// WRONG — destroys the NotFound → 404 mapping:
return fmt.Errorf("getting user: %w", &errs.Error{Code: errs.NotFound, Message: "not found"})

// CORRECT:
return &errs.Error{Code: errs.NotFound, Message: "user not found"}
```

- **Translate internal errors to `*errs.Error` at the endpoint boundary.** Internally, follow the base error rules (sentinels, custom types, `%w`).
- **Inter-service errors preserve their code.** When service A calls service B and B returns `errs.NotFound`, A receives a `*errs.Error` with the same code. Check with `errors.As`, not string matching. Do not re-wrap before returning from an endpoint.
- **Use `sqldb.ErrNoRows`, not `sql.ErrNoRows`,** for Encore databases.
- **`errs.Error.Message` is the user-facing message** (specializes "never expose technical errors") — keep it domain-level ("board not found"), never technical ("sql: no rows in result set"). Attach IDs via `Meta`, not the message.
- **Encore errors** use `encore.dev/beta/errs` with HTTP status code mapping:

```go
return &errs.Error{Code: errs.NotFound, Message: "not found"}

// Builder pattern with metadata
eb := errs.B().Meta("id", params.ID)
return eb.Code(errs.NotFound).Msg("not found").Err()
```

Codes: OK, Canceled, Unknown, InvalidArgument, NotFound, AlreadyExists, PermissionDenied, Unauthenticated, ResourceExhausted, FailedPrecondition, Aborted, OutOfRange, Unimplemented, Internal, Unavailable, DataLoss.

## Logging

- **Use `rlog` (`encore.dev/rlog`) for all logging** (overrides the base `slog` rule). It integrates with Encore's tracing and structured logging automatically. `log.Printf`, `fmt.Println`, and `slog` bypass Encore's trace correlation.

```go
rlog.Info("order processed", "order_id", orderID, "total", total)
rlog.Error("payment failed", "order_id", orderID, "err", err)
```

- Low-cardinality error messages: attach IDs/paths as `rlog` attributes at the log site, not in error strings.

## Concurrency

- **Encore handlers are already concurrent at the service level.** Do not add goroutines or mutexes preemptively — only with a concrete, measured need for parallelism.
- **Goroutines spawned in handlers die when the handler returns** — the request context is cancelled. For fire-and-forget background work, prefer publishing to a pub/sub topic. If you must use a goroutine, use `context.WithoutCancel`, but note it won't be traced by Encore.

## Context

- **Encore propagates context automatically** for inter-service calls — pass `ctx` through and tracing follows.
- **Do not use `context.WithoutCancel` for Encore inter-service calls** — it breaks distributed tracing.

## Testing

- **Run tests with `encore test ./...`** (supports all `go test` flags, built-in tracing at localhost:9400).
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

- **Never hardcode secrets** — in Encore, use the built-in secrets manager instead of environment variables:

```go
var secrets struct {
    GitHubAPIToken string
}
// CLI: encore secret set --type production GitHubAPIToken
// Local override: .secrets.local.cue
```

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

## Encore API Reference

_Verified against the Encore.go documentation, July 2026. When Encore releases API changes, re-verify this section — it is the content most likely to go stale._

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

Raw endpoints receive `*http.Request` with no automatic parameter binding — parse path params, query params, and body manually. Use utility functions to reduce boilerplate when parsing query params, headers, and form values from `*http.Request` (e.g., a helper that parses an int query param with a default, or reads and decodes a JSON body). Use raw endpoints to stream large responses instead of accumulating slices.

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
