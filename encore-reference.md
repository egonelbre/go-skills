# Encore Reference

Framework-specific knowledge for Encore.go that differs from standard Go patterns.

## App Structure

Monorepo: one `encore.app` file, services as top-level packages.

```
myapp/
  encore.app
  user/                -- service (has //encore:api)
    user.go
    migrations/
      1_create_table.up.sql
  billing/             -- service
    billing.go
```

- **A package becomes a service** the moment it defines an `//encore:api` endpoint. Package name = service name.
- **Sub-packages are internal** to the service. They cannot define API endpoints.
- **System directories** group related services with no runtime behavior:

```
payments/
  billing/           -- service
  invoice/           -- service
```

## API Definition

```go
//encore:api public method=GET path=/user/:id
func GetUser(ctx context.Context, id string) (*User, error) { ... }
```

Access controls: `public`, `private` (app-internal + cron), `auth` (requires authentication).

Valid signatures — all combinations of optional request/response:

```go
func Foo(ctx context.Context, p *Params) (*Response, error)
func Foo(ctx context.Context) (*Response, error)
func Foo(ctx context.Context, p *Params) error
func Foo(ctx context.Context) error
```

Request data locations: `header` tag for headers, `query` default for GET/HEAD/DELETE, `json` body for others. Path params via `:name` (anywhere in the path), wildcards via `*name` (must be the final segment).

Sensitive data: `encore:"sensitive"` field tag (auto-redacted in tracing) or `sensitive` on the annotation.

### Raw Endpoints

For webhooks, WebSockets — standard `http.Handler` signature:

```go
//encore:api public raw method=POST path=/webhook/:id
func Webhook(w http.ResponseWriter, req *http.Request) {
    id := encore.CurrentRequest().PathParams.Get("id")
}
```

### Request Validation

Implement `Validate() error` on request types — runs automatically after deserialization:

```go
func (r *MyRequest) Validate() error {
    if !isValidEmail(r.Email) {
        return &errs.Error{Code: errs.InvalidArgument, Message: "invalid email"}
    }
    return nil
}
```

## Authentication

```go
//encore:authhandler
func AuthHandler(ctx context.Context, token string) (auth.UID, *UserData, error) { ... }
```

Structured params for cookies/headers/query:

```go
type MyAuthParams struct {
    SessionCookie *http.Cookie `cookie:"session"`
    Authorization string       `header:"Authorization"`
}
```

Usage in handlers: `auth.UserID()`, `auth.Data()`.

## Middleware

```go
//encore:middleware global target=all
func MyMiddleware(req middleware.Request, next middleware.Next) middleware.Response { ... }
```

Targets: `target=all`, `target=tag:cache`. Global runs before service-specific, ordered by filename. Can be a service method for DI:

```go
//encore:middleware target=all
func (s *Service) MyMiddleware(req middleware.Request, next middleware.Next) middleware.Response { ... }
```

## Service Initialization

```go
//encore:service
type Service struct {
    client *sendgrid.Client
}

func initService() (*Service, error) {
    client, err := sendgrid.NewClient()
    return &Service{client: client}, err
}

//encore:api private
func (s *Service) Send(ctx context.Context, p *SendParams) error { ... }
```

Graceful shutdown: implement `Shutdown(force context.Context)` method.

## Inter-Service Calls

Call like regular functions — Encore handles RPC:

```go
import "encore.app/hello"

resp, err := hello.Ping(ctx, &hello.PingParams{Name: "World"})
```

## Infrastructure — Declarative Globals

All infrastructure is declared as package-level variables. Encore's compiler handles provisioning. Do not wrap in constructors.

### SQL Databases

```go
var tododb = sqldb.NewDatabase("todo", sqldb.DatabaseConfig{
    Migrations: "./migrations",
})

// Queries
_, err := tododb.Exec(ctx, `INSERT INTO items (id, title) VALUES ($1, $2)`, id, title)
err := tododb.QueryRow(ctx, `SELECT id, title FROM items LIMIT 1`).Scan(&item.ID, &item.Title)
// errors.Is(err, sqldb.ErrNoRows) for no results
```

Migrations: `service/migrations/1_description.up.sql`. Per-service databases by default. Share with `sqldb.Named("other-service-db")`.

### Caching

```go
var cluster = cache.NewCluster("my-cache", cache.ClusterConfig{
    EvictionPolicy: cache.AllKeysLRU,
})

var counter = cache.NewIntKeyspace[auth.UID](cluster, cache.KeyspaceConfig{
    KeyPattern:    "requests/:key",
    DefaultExpiry: cache.ExpireIn(10 * time.Second),
})
```

### Pub/Sub

```go
var Signups = pubsub.NewTopic[*SignupEvent]("signups", pubsub.TopicConfig{
    DeliveryGuarantee: pubsub.AtLeastOnce,
})

// Publish
messageID, err := Signups.Publish(ctx, &SignupEvent{UserID: id})

// Subscribe (in another service)
var _ = pubsub.NewSubscription(user.Signups, "send-welcome-email",
    pubsub.SubscriptionConfig[*SignupEvent]{Handler: SendWelcomeEmail},
)
```

`AtLeastOnce`: handlers must be idempotent. `ExactlyOnce` available. Outbox pattern via `outbox.Bind`.

### Object Storage

```go
var pics = objects.NewBucket("profile-pictures", objects.BucketConfig{Versioned: false})
```

Operations: Upload, Download, List, Remove, Attrs, Exists.

### Secrets

```go
var secrets struct {
    GitHubAPIToken string
}
// Use: secrets.GitHubAPIToken
```

CLI: `encore secret set --type production <name>`. Local override: `.secrets.local.cue`.

### Cron Jobs

```go
var _ = cron.NewJob("welcome-email", cron.JobConfig{
    Title:    "Send welcome emails",
    Every:    2 * cron.Hour,
    Endpoint: SendWelcomeEmail,
})
```

Endpoints must be idempotent, no request params. Do not run locally.

### Configuration

```go
var cfg = config.Load[*Config]()

type Config struct {
    ReadOnly config.Bool
    Example  config.String
}
```

Meta: `encore.Meta()` (AppID, Environment), `encore.CurrentRequest()` (Service, Endpoint, Path).

## Errors

```go
return &errs.Error{Code: errs.NotFound, Message: "not found"}

// Builder
eb := errs.B().Meta("id", params.ID)
return eb.Code(errs.NotFound).Msg("not found").Err()
```

Codes: OK, Canceled, Unknown, InvalidArgument, NotFound, AlreadyExists, PermissionDenied, Unauthenticated, ResourceExhausted, FailedPrecondition, Aborted, OutOfRange, Unimplemented, Internal, Unavailable, DataLoss.

## Testing

Run: `encore test ./...` (supports all `go test` flags). Built-in tracing at localhost:9400.

```go
// Mock endpoint
et.MockEndpoint(products.GetPrice, func(ctx context.Context, p *products.PriceParams) (*products.PriceResponse, error) {
    return &products.PriceResponse{Price: 100}, nil
})

// Mock entire service
et.MockService("products", &products.Service{SomeField: "test"})

// Type-safe service mock
et.MockService[products.Interface]("products", &myMock{})

// Temporary database
db := et.NewTestDatabase()

// Service isolation
et.EnableServiceInstanceIsolation()

// Config override
et.SetCfg(cfg.SendEmails, true)

// Pub/Sub assertions
msgs := et.Topic(Signups).PublishedMessages()

// Auth context
ctx := auth.WithContext(ctx, auth.UID("user-id"), &MyAuthData{})
```

## CLI Quick Reference

```bash
encore run                              # run app
encore test ./...                       # test
encore db shell <name>                  # psql shell
encore db reset                         # reset databases
encore secret set --type production X   # set secret
encore gen client --lang=typescript     # generate API client
```
