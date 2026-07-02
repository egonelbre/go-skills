# Go Resource Management

How to handle resource lifecycle, limits, and resilience.

## Defer Close Immediately

`defer Close()` must be called right after opening — not 50 lines later. Later code changes can add return paths that skip cleanup.

```go
f, err := os.Open(path)
if err != nil {
    return err
}
defer f.Close()

rows, err := db.QueryContext(ctx, query)
if err != nil {
    return err
}
defer rows.Close()
```

This applies to files, SQL rows, HTTP response bodies, gzip readers, and any closeable resource.

## Timeout Every External Call

```go
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()

resp, err := httpClient.Do(req.WithContext(ctx))
```

A slow upstream without a timeout hangs your goroutine indefinitely.

## Limit Everything

Pool sizes, queue depths, buffers — unbounded resources grow until they crash. Use channel-based pools for bounded allocation:

```go
type ConnPool struct {
    conns chan *Conn
}

func NewConnPool(maxSize int, factory func() (*Conn, error)) (*ConnPool, error) {
    pool := &ConnPool{conns: make(chan *Conn, maxSize)}
    for range maxSize {
        conn, err := factory()
        if err != nil {
            close(pool.conns)
            for c := range pool.conns {
                c.Close() // don't leak the connections already created
            }
            return nil, err
        }
        pool.conns <- conn
    }
    return pool, nil
}

func (p *ConnPool) Get(ctx context.Context) (*Conn, error) {
    select {
    case conn := <-p.conns:
        return conn, nil
    case <-ctx.Done():
        return nil, ctx.Err()
    }
}

func (p *ConnPool) Put(conn *Conn) {
    select {
    case p.conns <- conn:
    default:
        conn.Close() // pool full, discard
    }
}
```

## Retry with Context

Write a reusable retry helper rather than inlining retry logic at each call site. The retry mechanics (backoff, context checking, max attempts) are the same everywhere — duplicating them invites subtle bugs.

```go
func Retry(ctx context.Context, maxAttempts int, backoff func(int) time.Duration) iter.Seq[int] {
    return func(yield func(int) bool) {
        for attempt := range maxAttempts {
            if ctx.Err() != nil {
                return
            }
            if !yield(attempt) {
                return
            }
            if attempt < maxAttempts-1 {
                select {
                case <-time.After(backoff(attempt)):
                case <-ctx.Done():
                    return
                }
            }
        }
    }
}
```

Call sites use a regular `for` loop — the retry logic stays out of the business logic:

```go
var err error
for attempt := range Retry(ctx, 3, exponentialBackoff) {
    err = sendNotification(ctx, userID, message)
    if err == nil {
        break
    }
    slog.Warn("retrying", "attempt", attempt, "error", err)
}
// A cancelled context exits the loop early — possibly before the first
// attempt, leaving err == nil. Don't mistake that for success.
if err == nil && ctx.Err() != nil {
    err = ctx.Err()
}
```

## Cleanup (Go 1.24+)

Prefer `runtime.AddCleanup` over `runtime.SetFinalizer` — multiple cleanups per object, no resurrection risk, works with cycles:

```go
func NewResource() *Resource {
    r := &Resource{handle: acquireHandle()}
    runtime.AddCleanup(r, func(handle uintptr) {
        releaseHandle(handle)
    }, r.handle)
    return r
}
```

## Error Flow

Handle error cases first with early return — keep the happy path flat and at minimal indentation.

**When to panic vs return error:**
- **Return error:** network failures, file not found, invalid input — anything a caller can handle
- **Panic:** nil pointer in an impossible place, violated invariant, `Must*` constructors at init time
- **`.Close()` errors:** acceptable to not check — `defer f.Close()` is fine
