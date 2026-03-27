# Go Testing

How to write reliable, maintainable tests.

## Core Rules

1. Table-driven tests with named subtests via `t.Run`.
2. Tests must not depend on execution order — each must be independently runnable.
3. Test observable behavior, not implementation details.
4. Keep unit tests fast (< 1ms). Separate integration tests with build tags.
5. Run `go test -race ./...` in CI.

## Table-Driven Tests

The idiomatic Go pattern for testing multiple scenarios:

```go
func TestCalculatePrice(t *testing.T) {
    tests := []struct {
        name      string
        quantity  int
        unitPrice float64
        expected  float64
    }{
        {name: "single item", quantity: 1, unitPrice: 10.0, expected: 10.0},
        {name: "bulk discount", quantity: 100, unitPrice: 10.0, expected: 900.0},
        {name: "zero quantity", quantity: 0, unitPrice: 10.0, expected: 0.0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := CalculatePrice(tt.quantity, tt.unitPrice)
            if got != tt.expected {
                t.Errorf("got %.2f, want %.2f", got, tt.expected)
            }
        })
    }
}
```

## Test Organization

```go
// _test.go in same package — white-box, access unexported
package mypackage

// _test.go in test package — black-box, public API only
package mypackage_test
```

Use `t.Parallel()` for independent tests. Use `t.Helper()` in test helpers so failures report the caller's line.

## Mocking

Mock interfaces, not concrete types. Define interfaces where consumed:

```go
// In the consuming package
type UserStore interface {
    FindByID(ctx context.Context, id string) (*User, error)
}

// In tests — manual mock
type mockUserStore struct {
    findByID func(ctx context.Context, id string) (*User, error)
}

func (m *mockUserStore) FindByID(ctx context.Context, id string) (*User, error) {
    return m.findByID(ctx, id)
}
```

## HTTP Handler Testing

Use `httptest` — no real server needed:

```go
func TestCreateUserHandler(t *testing.T) {
    req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":"Alice"}`))
    req.Header.Set("Content-Type", "application/json")

    w := httptest.NewRecorder()
    handler := http.HandlerFunc(CreateUserHandler)
    handler.ServeHTTP(w, req)

    if w.Code != http.StatusCreated {
        t.Errorf("status = %d, want %d", w.Code, http.StatusCreated)
    }
}
```

## Integration Tests

Separate with build tags:

```go
//go:build integration

package mypackage

func TestDatabaseIntegration(t *testing.T) {
    db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()
    // ...
}
```

Run separately: `go test -tags=integration ./...`

## Fuzzing

Find edge cases automatically:

```go
func FuzzReverse(f *testing.F) {
    f.Add("hello")
    f.Fuzz(func(t *testing.T, input string) {
        reversed := Reverse(input)
        doubleReversed := Reverse(reversed)
        if input != doubleReversed {
            t.Errorf("Reverse(Reverse(%q)) = %q", input, doubleReversed)
        }
    })
}
```

## Benchmarks

```go
func BenchmarkProcess(b *testing.B) {
    b.ReportAllocs()
    for i := 0; i < b.N; i++ {
        Process(testData)
    }
}
```

## Examples as Documentation

Executable documentation verified by `go test`:

```go
func ExampleCalculatePrice() {
    price := CalculatePrice(100, 10.0)
    fmt.Printf("Price: %.2f\n", price)
    // Output: Price: 900.00
}
```

## Quick Reference

```bash
go test ./...                        # all tests
go test -run TestName ./...          # specific test
go test -run TestName/subtest ./...  # specific subtest
go test -race ./...                  # race detection
go test -cover ./...                 # coverage summary
go test -bench=. -benchmem ./...     # benchmarks
go test -fuzz=FuzzName ./...         # fuzzing
go test -tags=integration ./...      # integration tests
go test -count=1 ./...               # skip cache
```

## Encore Testing

Encore has its own test runner with built-in tracing: `encore test ./...`

Key differences:

- **Databases:** Automatic test database setup. `et.NewTestDatabase()` creates isolated, fully migrated DBs.
- **Mocking endpoints:** `et.MockEndpoint(products.GetPrice, mockFunc)` — mock other service APIs.
- **Mocking services:** `et.MockService("products", &mockImpl{})` — replace entire services.
- **Config overrides:** `et.SetCfg(cfg.SendEmails, true)`.
- **Pub/Sub assertions:** `et.Topic(Signups).PublishedMessages()`.
- **Auth in tests:** `auth.WithContext(ctx, auth.UID("user-id"), &authData{})`.
- **Service isolation:** `et.EnableServiceInstanceIsolation()` for per-test service instances.
