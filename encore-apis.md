# Encore: API Definition

## Defining Endpoints

Create type-safe APIs from regular Go functions using `//encore:api` annotation.

### Access Controls

- `public` -- accessible to anyone on the internet
- `private` -- only accessible within the app and via cron jobs
- `auth` -- public but requires valid authentication

### Function Signatures

```go
func Foo(ctx context.Context, p *Params) (*Response, error)  // request + response
func Foo(ctx context.Context) (*Response, error)             // response only
func Foo(ctx context.Context, p *Params) error               // request only
func Foo(ctx context.Context) error                          // minimal
```

### Request/Response Data Locations

- **header:** Use `header` tag for HTTP headers
- **query:** Default for GET/HEAD/DELETE, uses snake_case, supports basic types/slices
- **body:** Default for other methods, uses `json` tag, supports complex types

### Path Parameters

Use `:name` for variables, `*name` for wildcards. Place at end of path.

```go
//encore:api public method=GET path=/user/:id
func GetUser(ctx context.Context, id string) (*User, error) { ... }
```

### Sensitive Data

- Field level: `encore:"sensitive"` tag, auto-redacted in tracing
- Endpoint level: Add `sensitive` to `//encore:api` annotation

### Raw Endpoints

For lower-level HTTP access (webhooks, WebSockets):

```go
//encore:api public raw method=POST path=/webhook/:id
func Webhook(w http.ResponseWriter, req *http.Request) {
    id := encore.CurrentRequest().PathParams.Get("id")
}
```

## Middleware

Reusable code running before/after API requests.

```go
//encore:middleware global target=all
func ValidationMiddleware(req middleware.Request, next middleware.Next) middleware.Response {
    payload := req.Data().Payload
    if validator, ok := payload.(interface{ Validate() error }); ok {
        if err := validator.Validate(); err != nil {
            return middleware.Response{Err: errs.WrapCode(err, errs.InvalidArgument, "validation failed")}
        }
    }
    return next(req)
}
```

Target options: `target=all`, `target=tag:cache`. Global middleware runs before service-specific, ordered lexicographically by filename.

## Request Validation

Automatic via `Validate()` method on request types:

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
func AuthHandler(ctx context.Context, token string) (auth.UID, *UserData, error) {
    // Validate token, return user ID and data
}
```

Structured auth params for cookies, headers, query parameters:

```go
type MyAuthParams struct {
    SessionCookie *http.Cookie `cookie:"session"`
    ClientID      string       `query:"client_id"`
    Authorization string       `header:"Authorization"`
}
```

Usage in handlers: `auth.UserID()`, `auth.Data()`.

## Errors

Structured errors via `encore.dev/beta/errs`:

```go
return &errs.Error{Code: errs.NotFound, Message: "sprocket not found"}

// Builder pattern
eb := errs.B().Meta("board_id", params.ID)
return eb.Code(errs.NotFound).Msg("board not found").Err()
```
