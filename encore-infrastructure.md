# Encore: Infrastructure Resources

Encore provisions infrastructure declaratively from Go code.

## SQL Databases

Databases are logical resources. Native PostgreSQL support.

```go
var tododb = sqldb.NewDatabase("todo", sqldb.DatabaseConfig{
    Migrations: "./migrations",
})
```

Migration files live in the service directory: `service/migrations/1_create_table.up.sql`

```go
// Insert
_, err := tododb.Exec(ctx, `INSERT INTO todo_item (id, title) VALUES ($1, $2)`, id, title)

// Query
err := tododb.QueryRow(ctx, `SELECT id, title FROM todo_item LIMIT 1`).Scan(&item.ID, &item.Title)
// Use errors.Is(err, sqldb.ErrNoRows) for no results
```

Default: per-service databases for isolation. To share across services:

```go
var todoDB = sqldb.Named("todo")
```

CLI: `encore db shell <name>`, `encore db conn-uri <name>`, `encore db proxy`, `encore db reset`

## Caching

Redis-based distributed caching:

```go
var MyCacheCluster = cache.NewCluster("my-cache-cluster", cache.ClusterConfig{
    EvictionPolicy: cache.AllKeysLRU,
})

var RequestsPerUser = cache.NewIntKeyspace[auth.UID](MyCacheCluster, cache.KeyspaceConfig{
    KeyPattern:    "requests/:key",
    DefaultExpiry: cache.ExpireIn(10 * time.Second),
})
```

Supports strings, integers, floats, structs, sets, and ordered lists.

## Pub/Sub

Asynchronous event broadcasting:

```go
var Signups = pubsub.NewTopic[*SignupEvent]("signups", pubsub.TopicConfig{
    DeliveryGuarantee: pubsub.AtLeastOnce,
})

// Publish
messageID, err := Signups.Publish(ctx, &SignupEvent{UserID: id})

// Subscribe (in another service)
var _ = pubsub.NewSubscription(
    user.Signups, "send-welcome-email",
    pubsub.SubscriptionConfig[*SignupEvent]{
        Handler: SendWelcomeEmail,
    },
)
```

Delivery guarantees: `AtLeastOnce` (handlers must be idempotent), `ExactlyOnce`.

Transactional outbox pattern available via `outbox.Bind`.

## Object Storage

Cloud-agnostic API (S3, GCS, S3-compatible):

```go
var ProfilePictures = objects.NewBucket("profile-pictures", objects.BucketConfig{
    Versioned: false,
})
```

Operations: Upload, Download, List, Remove, Attrs, Exists.

## Secrets

```go
var secrets struct {
    GitHubAPIToken string
}
```

CLI: `encore secret set --type production <name>`, `encore secret set --type development <name>`

Local override via `.secrets.local.cue`.

## Cron Jobs

Declarative periodic tasks (do not run locally):

```go
var _ = cron.NewJob("welcome-email", cron.JobConfig{
    Title:    "Send welcome emails",
    Every:    2 * cron.Hour,
    Endpoint: SendWelcomeEmail,
})
```

Endpoints must be idempotent, with no request parameters.

## Configuration

Environment-specific config using CUE files:

```go
type Config struct {
    ReadOnly config.Bool
    Example  config.String
}

var cfg = config.Load[*Config]()
```

Meta values: `APIBaseURL`, `Environment.Name`, `Environment.Type`, `Environment.Cloud`.

## App Metadata

```go
meta := encore.Meta()           // AppID, APIBaseURL, Environment, Build, Deploy
req := encore.CurrentRequest()  // Service, Endpoint, Path, StartTime
```
