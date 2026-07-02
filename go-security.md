# Go Security

Key security patterns for Go applications.

## Security Thinking

Before writing or reviewing code, ask:

1. **What are the trust boundaries?** Where does untrusted data enter?
2. **What can an attacker control?** Which inputs flow into sensitive operations?
3. **What is the blast radius?** If this defense fails, what's the worst outcome?

## Injection Prevention

### SQL Injection

Always use parameterized queries. Never concatenate user input into SQL:

```go
// Bad
query := fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", input)

// Good
db.QueryRow("SELECT * FROM users WHERE name = $1", input)
```

For dynamic `IN` clauses, generate numbered placeholders:

```go
placeholders := make([]string, len(ids))
args := make([]any, len(ids))
for i, id := range ids {
    placeholders[i] = fmt.Sprintf("$%d", i+1)
    args[i] = id
}
query := fmt.Sprintf("SELECT * FROM users WHERE id IN (%s)", strings.Join(placeholders, ","))
```

For dynamic column names (ORDER BY, etc.), allowlist identifiers — placeholders only work for values:

```go
allowed := map[string]string{"name": "name", "created": "created_at"}
col, ok := allowed[sortCol]
if !ok {
    col = "created_at"
}
```

### Command Injection

Pass args separately, never via shell:

```go
// Bad
exec.Command("sh", "-c", "rm -f /tmp/"+filename)

// Good
exec.Command("rm", "-f", filepath.Join("/tmp", filename))
```

### XSS

Use `html/template` for automatic escaping. Never write raw user input to HTTP responses:

```go
// Bad
w.Write([]byte(fmt.Sprintf("<div>%s</div>", data)))

// Good
t := template.Must(template.New("safe").Parse("<div>{{.}}</div>"))
t.Execute(w, data)
```

### Path Traversal

`filepath.Join` cleans paths but doesn't prevent escaping the base directory:

```go
func safePath(base, userInput string) (string, error) {
    path := filepath.Join(base, userInput)
    if !strings.HasPrefix(filepath.Clean(path), filepath.Clean(base)+string(os.PathSeparator)) {
        return "", fmt.Errorf("path traversal attempt: %s", userInput)
    }
    return path, nil
}
```

Prefer `os.Root` for scoped filesystem access when the API fits.

## Secrets Management

Never hardcode secrets. Load from environment or secret managers:

```go
func LoadConfig() (*Config, error) {
    cfg := &Config{
        JWTSecret:    os.Getenv("JWT_SECRET"),
        DatabaseURL:  os.Getenv("DATABASE_URL"),
    }
    if cfg.JWTSecret == "" {
        return nil, errors.New("JWT_SECRET is required")
    }
    return cfg, nil
}
```

Ensure `.gitignore` excludes: `.env`, `*.key`, `*.pem`, `credentials/`.

### Encore Secrets

Encore has built-in secrets management. Declare and use them directly:

```go
var secrets struct {
    GitHubAPIToken string
}

func callGitHub(ctx context.Context) {
    req.Header.Add("Authorization", "token " + secrets.GitHubAPIToken)
}
```

Set via CLI: `encore secret set --type production GitHubAPIToken`. Local overrides in `.secrets.local.cue`.

## Cryptography

- Use `crypto/rand` for tokens and keys — `math/rand` is predictable.
- Use AES-GCM for encryption (provides authentication). Never AES-ECB or AES-CBC alone.
- Use bcrypt or argon2id for password hashing — never MD5/SHA1.
- Compare secrets with `crypto/subtle.ConstantTimeCompare` — `==` leaks timing info.

## Common Mistakes

| Severity | Mistake | Fix |
|---|---|---|
| Critical | SQL string concatenation | Parameterized queries |
| Critical | `exec.Command("bash", "-c", ...)` with user input | Pass args separately |
| Critical | Hardcoded secrets | Environment variables or secret manager |
| High | `math/rand` for tokens | `crypto/rand` |
| High | Trusting client headers (`X-Is-Admin`) | Server-side verification |
| High | Missing return after auth check | Always `return` after error response |
| Medium | Comparing secrets with `==` | `crypto/subtle.ConstantTimeCompare` |
| Medium | Returning stack traces to users | Generic error messages; log details server-side |

## Tooling

```bash
go test -race ./...              # detect race conditions
go test -fuzz=Fuzz ./...         # fuzz testing
govulncheck ./...                # check known vulnerabilities in dependencies
```
