# Go Context

How to use `context.Context` for cancellation, timeouts, and request-scoped values.

## Core Rules

1. Propagate the same context through the entire call chain.
2. `ctx` must be the first parameter, named `ctx context.Context`.
3. Never store context in a struct — pass explicitly.
4. Never pass `nil` context — use `context.TODO()` if unsure.
5. `cancel()` must always be deferred immediately.

## Creating Contexts

| Situation | Use |
|---|---|
| Entry point (main, test) | `context.Background()` |
| Function needs context but caller doesn't provide one yet | `context.TODO()` |
| Inside an HTTP handler | `r.Context()` |
| Need cancellation control | `context.WithCancel(parentCtx)` |
| Need a timeout | `context.WithTimeout(parentCtx, duration)` |

## Propagation

The most important rule — propagate, don't recreate:

```go
// Bad — breaks the chain
func (s *OrderService) Create(ctx context.Context, order Order) error {
    return s.db.ExecContext(context.Background(), "INSERT INTO orders ...", order.ID)
}

// Good — propagates the caller's context
func (s *OrderService) Create(ctx context.Context, order Order) error {
    return s.db.ExecContext(ctx, "INSERT INTO orders ...", order.ID)
}
```

Always use context-aware variants: `QueryContext`, `ExecContext`, `http.NewRequestWithContext`.

## Cancellation and Timeouts

```go
ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
defer cancel() // always defer — prevents resource leaks

return s.repo.FindByID(ctx, id)
```

Nested timeouts take the shorter deadline. A child with 10s under a parent with 2s still expires at 2s.

### Listening for Cancellation

Use `select` with `ctx.Done()` in concurrent code:

```go
func poll(ctx context.Context, interval time.Duration) error {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-ticker.C:
            if err := doWork(ctx); err != nil {
                return err
            }
        }
    }
}
```

For CPU-bound work, periodically check `ctx.Err()`:

```go
for i, item := range items {
    if ctx.Err() != nil {
        return fmt.Errorf("interrupted after %d/%d items: %w", i, len(items), ctx.Err())
    }
    process(item)
}
```

## Background Work That Outlives a Request

`context.WithoutCancel` (Go 1.21+) preserves context values but detaches cancellation — use for audit logs, async tasks that must complete:

```go
// h.tasks is an errgroup.Group owned by the server, waited on at shutdown —
// detaching cancellation doesn't exempt the goroutine from having a lifecycle.
auditCtx := context.WithoutCancel(ctx)
h.tasks.Go(func() error {
    return h.auditService.LogOrderCreated(auditCtx, order)
})
```

Without `WithoutCancel`, you'd lose trace IDs (using `context.Background()`) or get cancelled when the handler returns (using `ctx`).

## Context Values

Context values carry request-scoped metadata that crosses API boundaries. Good candidates: trace IDs, request IDs, authenticated user info.

Always use unexported types as keys to prevent collisions:

```go
type contextKey string

const traceIDKey contextKey = "trace_id"

func WithTraceID(ctx context.Context, traceID string) context.Context {
    return context.WithValue(ctx, traceIDKey, traceID)
}

func TraceIDFromContext(ctx context.Context) (string, bool) {
    traceID, ok := ctx.Value(traceIDKey).(string)
    return traceID, ok
}
```

### What Belongs in Context vs Function Parameters

| Data | Context value? | Why |
|---|---|---|
| trace_id, request_id | Yes | Request-scoped observability metadata |
| Authenticated user/tenant | Yes | Request-scoped, crosses API boundaries |
| Database connection | No | Infrastructure dependency — pass explicitly |
| Feature flags, config | No | Configuration — pass explicitly or inject |
| Function arguments | No | Business logic parameters — pass as args |

## Encore Context

In Encore, context is handled automatically for inter-service API calls — you don't need to manually propagate trace IDs or set up middleware for tracing. Pass `ctx` to Encore API calls and it flows through:

```go
resp, err := hello.Ping(ctx, &hello.PingParams{Name: "World"})
```

Encore's `//encore:api` handlers receive context automatically. Use it as normal for timeouts and cancellation within your service logic.
