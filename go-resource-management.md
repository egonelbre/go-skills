# Go Resource and Data Management

How to handle resource lifecycle, limits, resilience, and large datasets.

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

## Iterators for Large Data

Process large datasets without loading everything into memory:

```go
// Bad — loads all rows into memory
func AllUsers(ctx context.Context, db *sql.DB) ([]User, error) {
    rows, err := db.QueryContext(ctx, "SELECT * FROM users")
    // ... scan all into slice
}

// Good — iterator yields one at a time
func AllUsers(ctx context.Context, db *sql.DB) iter.Seq2[User, error] {
    return func(yield func(User, error) bool) {
        rows, err := db.QueryContext(ctx, "SELECT * FROM users")
        if err != nil {
            yield(User{}, err)
            return
        }
        defer rows.Close()

        for rows.Next() {
            var u User
            if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
                yield(User{}, err)
                return
            }
            if !yield(u, nil) {
                return
            }
        }
        if err := rows.Err(); err != nil {
            yield(User{}, err) // iteration ended early — surface it, don't truncate silently
        }
    }
}
```

## Streaming Large Transfers

When transferring large data between services (1M rows from DB to HTTP response), stream to prevent OOM:

```go
func (h *Handler) ExportUsers(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.Write([]byte("["))

    first := true
    for user, err := range h.repo.AllUsers(r.Context()) {
        if err != nil {
            slog.Error("streaming user", "error", err)
            return
        }
        if !first {
            w.Write([]byte(","))
        }
        json.NewEncoder(w).Encode(user)
        first = false
    }

    w.Write([]byte("]"))
}
```

## string vs []byte vs []rune

| Type     | Use when                                            |
| -------- | --------------------------------------------------- |
| `string` | Immutable text, display, map keys                   |
| `[]byte` | Writing to `io.Writer`, building strings, mutations |
| `[]rune` | `len()` must mean characters, not bytes             |

Avoid repeated conversions — each one allocates. Stay in one type until you need the other.

Use `strings.Builder` for concatenation in loops.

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

## Cleanup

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
