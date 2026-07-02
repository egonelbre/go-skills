# Go Data Handling

How to choose between string types and handle large datasets.

## string vs []byte vs []rune

| Type     | Use when                                            |
| -------- | --------------------------------------------------- |
| `string` | Immutable text, display, map keys                   |
| `[]byte` | Writing to `io.Writer`, building strings, mutations |
| `[]rune` | `len()` must mean characters, not bytes             |

Avoid repeated conversions — each one allocates. Stay in one type until you need the other.

Use `strings.Builder` for concatenation in loops.

## Iterators for Large Data (Go 1.23+)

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
