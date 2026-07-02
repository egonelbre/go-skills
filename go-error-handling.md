# Go Error Handling

How to create, wrap, inspect, and handle errors idiomatically.

## Core Rules

1. Returned errors must always be checked — never discard with `_`.
2. Errors must be either logged or returned, never both (single handling rule).
3. Error strings must be lowercase, without trailing punctuation.
4. Panic is for bugs, not expected errors.

## Error Creation

### Sentinel Errors

Use when callers need to match a specific condition:

```go
var ErrNotFound = errors.New("not found")
var ErrUnauthorized = errors.New("unauthorized")
```

### Custom Error Types

Use when callers need to extract structured data:

```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

// Implement Unwrap() to participate in error chains
type QueryError struct {
    Query string
    Err   error
}

func (e *QueryError) Error() string { return fmt.Sprintf("query %q: %v", e.Query, e.Err) }
func (e *QueryError) Unwrap() error { return e.Err }
```

### Decision Table

| Situation | Strategy |
|---|---|
| Caller needs to match a specific condition | Sentinel error (`var ErrX = errors.New(...)`) |
| Caller needs to extract structured data | Custom error type |
| Error is purely informational | `fmt.Errorf` |

## Error Wrapping

Wrap errors at each layer to build a readable chain:

```go
func (s *UserService) GetUser(id string) (*User, error) {
    user, err := s.repo.FindByID(id)
    if err != nil {
        return nil, fmt.Errorf("getting user: %w", err)
    }
    return user, nil
}
```

Keep the wrapping prefix static — the ID belongs in structured log attributes at the log site, not in the error string (see Low-Cardinality Error Messages below).

The chain reads naturally: `creating order: charging card: connection refused`

### `%w` vs `%v`

Use `%w` within your module to preserve the error chain. Use `%v` at public API boundaries to hide internal error types from callers:

```go
// Internal — preserve chain
return fmt.Errorf("querying database: %w", err)

// Public API boundary — break chain
return fmt.Errorf("item unavailable: %v", err)
```

## Error Inspection

Always use `errors.Is` and `errors.As` — never direct comparison or type assertion on wrapped errors:

```go
// errors.Is traverses the chain
if errors.Is(err, sql.ErrNoRows) {
    return nil, ErrNotFound
}

// errors.As extracts a typed error
var ve *ValidationError
if errors.As(err, &ve) {
    log.Printf("validation failed on field %s", ve.Field)
}
```

### Combining Independent Errors

`errors.Join` (Go 1.20+) combines multiple errors. Works with `errors.Is` and `errors.As`:

```go
func validateUser(u User) error {
    var errs []error
    if u.Name == "" {
        errs = append(errs, errors.New("name is required"))
    }
    if u.Email == "" {
        errs = append(errs, errors.New("email is required"))
    }
    return errors.Join(errs...)
}
```

## The Single Handling Rule

An error must be handled exactly once — either log it or return it. Doing both causes duplicate log entries:

```go
// Bad — logs AND returns
if err != nil {
    log.Printf("failed: %v", err)
    return fmt.Errorf("charging card: %w", err)
}

// Good — return with context, let the caller decide
if err != nil {
    return fmt.Errorf("charging card: %w", err)
}

// Good — handle at the top level (HTTP handler, main)
if err != nil {
    slog.Error("order failed", "error", err)
    http.Error(w, "internal error", http.StatusInternalServerError)
    return
}
```

## Low-Cardinality Error Messages

Keep error strings static. Don't interpolate variable data (IDs, paths) into error messages — attach them as structured log attributes instead. APM tools group errors by message; variable data creates ungroupable noise.

```go
// Bad — high cardinality
return fmt.Errorf("user %s not found in tenant %s", userID, tenantID)

// Good — static message, structured attributes at the log site
err := ErrNotFound
slog.Error("user not found", "error", err, "user_id", userID, "tenant_id", tenantID)
```

Static wrapping prefixes are fine — `fmt.Errorf("fetching user: %w", err)` never changes.

## Panic and Recover

### When to Panic

Only for truly unrecoverable states — programmer errors, impossible conditions, `Must*` constructors at init time:

```go
func MustCompileRegex(pattern string) *regexp.Regexp {
    re, err := regexp.Compile(pattern)
    if err != nil {
        panic(fmt.Sprintf("invalid regex %q: %v", pattern, err))
    }
    return re
}
```

Never panic for expected failures (network timeouts, missing files, invalid input).

### Recovering at Goroutine Boundaries

`recover()` only works in the goroutine where it's deferred. Each goroutine that can panic needs its own recovery:

```go
func safeHandler(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if rec := recover(); rec != nil {
                slog.Error("panic recovered", "panic", rec, "stack", string(debug.Stack()))
                http.Error(w, "internal error", http.StatusInternalServerError)
            }
        }()
        next.ServeHTTP(w, r)
    })
}
```

## Encore Errors

Encore provides structured errors via `encore.dev/beta/errs` with HTTP status code mapping:

```go
return &errs.Error{Code: errs.NotFound, Message: "sprocket not found"}

// Builder pattern
eb := errs.B().Meta("board_id", params.ID)
return eb.Code(errs.NotFound).Msg("board not found").Err()
```

Never expose technical errors to users — translate internal errors to user-friendly messages and log details server-side.
