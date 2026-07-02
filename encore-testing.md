# Encore: Testing

Run tests with: `encore test ./...`

Supports all standard `go test` flags. Built-in tracing at localhost:9400.

## Database Testing

- Automatic test database setup in separate cluster, optimized for speed
- Temporary databases: `et.NewTestDatabase()` creates isolated, fully migrated DB

## Mocking Endpoints

```go
func Test_Something(t *testing.T) {
    t.Parallel()
    et.MockEndpoint(products.GetPrice, func(ctx context.Context, p *products.PriceParams) (*products.PriceResponse, error) {
        return &products.PriceResponse{Price: 100}, nil
    })
}
```

Mock for all tests in package via `TestMain`.

## Mocking Services

```go
// Mock entire service
et.MockService("products", &products.Service{
    SomeField: "a testing value",
})

// Type-safe service mocking
et.MockService[products.Interface]("products", &myMockObject{})
```

## Service Instance Isolation

By default, service instances are shared between tests. Isolate with:

```go
et.EnableServiceInstanceIsolation()
```

## Config Overrides

```go
et.SetCfg(cfg.SendEmails, true)
```

## Pub/Sub Testing

```go
msgs := et.Topic(Signups).PublishedMessages()
if len(msgs) != 1 {
    t.Fatalf("published messages = %d, want 1", len(msgs))
}
```

## Auth Testing

```go
ctx := auth.WithContext(ctx, auth.UID("my-user-id"), &MyAuthData{})
```
