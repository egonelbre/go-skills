# Go Safety

Common bugs, nil traps, and defensive coding patterns to prevent panics and silent data corruption.

## Nil Interface Trap

An interface stores (type, value). It is `nil` only when both are nil. Returning a typed nil pointer makes the interface non-nil:

```go
// Bad — returns non-nil error interface
func doWork() error {
    var err *MyError // typed nil
    return err       // interface{type: *MyError, value: nil} != nil
}

// Good — return nil explicitly
func doWork() error {
    if somethingFailed {
        return &MyError{msg: "failed"}
    }
    return nil
}
```

## Nil Map, Slice, and Channel

| Type | Read from nil | Write to nil | Len of nil | Range over nil |
|---|---|---|---|---|
| Map | Zero value | **panic** | 0 | 0 iterations |
| Slice | **panic** (index) | **panic** (index) | 0 | 0 iterations |
| Channel | Blocks forever | Blocks forever | 0 | Blocks forever |

Always initialize maps before writing. Use lazy init in methods:

```go
func (r *Registry) Add(name string, val int) {
    if r.items == nil {
        r.items = make(map[string]int)
    }
    r.items[name] = val
}
```

## Slice Aliasing — The Append Trap

`append` reuses the backing array if capacity allows. Both slices share memory:

```go
// Dangerous — a and b share backing array
a := make([]int, 3, 5)
b := append(a, 4)
b[0] = 99 // also modifies a[0]

// Safe — full slice expression forces new allocation
b := append(a[:len(a):len(a)], 4)
```

Return defensive copies from exported functions:

```go
type Config struct {
    hosts []string
}

func (c *Config) Hosts() []string {
    return slices.Clone(c.hosts)
}
```

## Variable Shadowing with `:=`

`:=` creates a new variable in the inner scope, silently breaking error handling:

```go
// Bug — inner err is a different variable
var err error
if condition {
    result, err := someFunc() // shadows outer err
    _ = result
}
return err // always nil

// Fix — assign to outer err
var err error
if condition {
    var result ResultType
    result, err = someFunc()
    _ = result
}
return err
```

## Defer Gotchas

### Defer in Loops

`defer` runs at function exit, not loop iteration. Resources accumulate:

```go
// Bad — all files stay open until function returns
for _, path := range paths {
    f, _ := os.Open(path)
    defer f.Close()
}

// Good — extract to function
for _, path := range paths {
    if err := processOne(path); err != nil {
        return err
    }
}
```

### Defer Arguments Evaluated Immediately

```go
x := 1
defer fmt.Println(x) // prints 1, not 2
x = 2
```

## Numeric Safety

Integer conversions truncate silently:

```go
var val int64 = 3_000_000_000
i32 := int32(val) // -1294967296 — silent wraparound

// Check before converting
if val > math.MaxInt32 || val < math.MinInt32 {
    return fmt.Errorf("value %d overflows int32", val)
}
```

Float comparison — use epsilon, not `==`:

```go
const epsilon = 1e-9
math.Abs((0.1+0.2)-0.3) < epsilon // true
```

Integer division by zero panics. Always guard:

```go
if count == 0 {
    return 0, errors.New("division by zero")
}
return total / count, nil
```

## Type Assertions

Always use comma-ok form:

```go
// Bad — panics on mismatch
s := val.(string)

// Good — safe
s, ok := val.(string)
if !ok {
    // handle
}
```

## Concurrent Map Access

Maps must not be accessed concurrently without synchronization. A concurrent read/write is a **fatal error** that cannot be caught with `recover()`:

```go
var mu sync.Mutex
m := make(map[string]int)
go func() { mu.Lock(); m["key"] = 1; mu.Unlock() }()
go func() { mu.Lock(); _ = m["key"]; mu.Unlock() }()
```

Detect with `go test -race ./...` — always run in CI.

## Copying sync Types

All `sync` types (`Mutex`, `WaitGroup`, `Once`, etc.) must never be copied. Use pointer receivers and pass by pointer:

```go
// Bad — copies mutex on every call
func (c Counter) Increment() { ... }

// Good — pointer receiver
func (c *Counter) Increment() { ... }
```

## JSON Pitfalls

- Numbers into `interface{}` become `float64`, not `int`. Use typed structs.
- Unexported fields are silently ignored by `encoding/json`. No error.
- `json:"-"` excludes a field; missing tags default to the field name.

## Common Mistakes Quick Reference

| Mistake | Fix |
|---|---|
| Returning typed nil in interface function | Return untyped `nil` |
| Writing to nil map | Initialize with `make()` or lazy-init |
| `append` without capacity limit | Use `s[:len(s):len(s)]` to force copy |
| `defer` in loop | Extract body to separate function |
| `int64` to `int32` without bounds check | Check against `math.MaxInt32` first |
| Bare type assertion | Use comma-ok form `v, ok := x.(T)` |
| Missing return after `http.Error()` | Add `return` after writing error response |
| `strings.Trim` instead of `TrimPrefix` | `Trim` strips character sets, not substrings |
| `time.Time` comparison with `==` | Use `.Equal()` — ignores monotonic clock |
| `WaitGroup.Add` inside goroutine | Call `Add` before launching the goroutine |
| `os.Exit`/`log.Fatal` skipping defers | Use `run()` pattern — return from helper, exit from main |
| `break` in select inside for loop | Use labeled `break loop` |
