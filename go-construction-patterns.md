# Go Construction Patterns

How to initialize types, manage configuration, and set up dependencies.

## Functional Options

The preferred pattern for constructors with optional configuration. Scales without breaking changes — add a new option function, callers that don't need it are unaffected.

```go
type Server struct {
    addr         string
    readTimeout  time.Duration
    writeTimeout time.Duration
    maxConns     int
}

type Option func(*Server)

func WithReadTimeout(d time.Duration) Option {
    return func(s *Server) { s.readTimeout = d }
}

func WithMaxConns(n int) Option {
    return func(s *Server) { s.maxConns = n }
}

func NewServer(addr string, opts ...Option) *Server {
    s := &Server{
        addr:         addr,
        readTimeout:  5 * time.Second,
        writeTimeout: 10 * time.Second,
        maxConns:     100,
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}
```

If option validation can fail, return an error from the option:

```go
type Option func(*Server) error

func WithMaxConns(n int) Option {
    return func(s *Server) error {
        if n <= 0 {
            return fmt.Errorf("maxConns must be positive, got %d", n)
        }
        s.maxConns = n
        return nil
    }
}
```

Use builder pattern only when you need complex validation between configuration steps.

## Avoid `init()` and Mutable Globals

`init()` runs implicitly, cannot return errors, and makes testing unpredictable. Multiple `init()` functions run in filename alphabetical order — fragile.

```go
// Bad — hidden global state
var db *sql.DB

func init() {
    var err error
    db, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
    if err != nil {
        log.Fatal(err)
    }
}

// Good — explicit initialization, injectable
func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{db: db}
}
```

### Exception: Encore Declarative Globals

Encore uses package-level variable declarations to provision infrastructure. These look like globals but are handled specially by the Encore compiler — they are not mutable state you manage yourself.

```go
var tododb = sqldb.NewDatabase("todo", sqldb.DatabaseConfig{
    Migrations: "./migrations",
})

var MyCacheCluster = cache.NewCluster("my-cache-cluster", cache.ClusterConfig{
    EvictionPolicy: cache.AllKeysLRU,
})

var Signups = pubsub.NewTopic[*SignupEvent]("signups", pubsub.TopicConfig{
    DeliveryGuarantee: pubsub.AtLeastOnce,
})

var _ = cron.NewJob("welcome-email", cron.JobConfig{
    Title:    "Send welcome emails",
    Every:    2 * cron.Hour,
    Endpoint: SendWelcomeEmail,
})
```

This is the canonical way to declare databases, caches, pub/sub topics, and cron jobs in Encore. Follow it — do not try to wrap these in constructors or pass them as dependencies. Encore's tooling expects these declarations at package scope.

For service-internal dependencies that are *not* Encore-managed resources, still prefer explicit injection via the `//encore:service` struct and `initService()`:

```go
//encore:service
type Service struct {
    client *sendgrid.Client
}

func initService() (*Service, error) {
    client, err := sendgrid.NewClient()
    return &Service{client: client}, err
}
```

## Enums: Reserve Zero for a Sentinel

Zero values should represent invalid/unset state — define `Unknown`/`Invalid` at 0 and start real values at 1. If a real value sits at 0, Go's zero value silently passes as that enum member.

```go
type Status int

const (
    StatusUnknown Status = iota // 0 = invalid/unset
    StatusActive                // 1
    StatusInactive              // 2
)
```

When enum values are stored in a database, use explicit numbers instead of `iota`. Reordering or inserting new constants silently changes `iota` values, corrupting existing data:

```go
const (
    StatusUnknown  Status = 0
    StatusActive   Status = 1
    StatusInactive Status = 2
    StatusArchived Status = 3
)
```

## Compile-Time Checks

Verify interface satisfaction at compile time:

```go
var _ io.Reader = (*MyReader)(nil)
```

Compile regexp once at package level:

```go
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
```

## Embed Static Assets

```go
//go:embed templates/*
var templateFS embed.FS

//go:embed version.txt
var version string
```

## Explicit Over Implicit

Go favors explicitness. Dependencies should be visible in function signatures, not hidden in globals.

```go
// Bad — implicit dependency
func HandleRequest(w http.ResponseWriter, r *http.Request) {
    user := globalDB.FindUser(r.Context(), userID)
}

// Good — explicit dependency
func (h *Handler) HandleRequest(w http.ResponseWriter, r *http.Request) {
    user := h.db.FindUser(r.Context(), userID)
}
```

## Make Illegal States Unrepresentable

Use types to enforce invariants:

```go
// Bad — email is a raw string
func SendEmail(to string, body string) error { ... }

// Good — validated type
type Email struct {
    address string // unexported: only created via constructor
}

func NewEmail(raw string) (Email, error) {
    if !isValidEmail(raw) {
        return Email{}, fmt.Errorf("invalid email: %s", raw)
    }
    return Email{address: raw}, nil
}
```

## Interface Design

### Keep Interfaces Small

Interfaces should have 1-3 methods. Compose larger ones from small pieces:

```go
type Reader interface { Read(p []byte) (n int, err error) }
type Writer interface { Write(p []byte) (n int, err error) }
type ReadWriter interface { Reader; Writer }
```

### Define Interfaces Where Consumed

The consumer defines the interface, not the implementor. This avoids importing a package just for its interface:

```go
// In the consuming package — defines only what it needs
type Sender interface {
    Send(to, body string) error
}

type NotificationService struct {
    sender Sender
}
```

### Accept Interfaces, Return Structs

Functions should accept interfaces for flexibility and return concrete types for clarity:

```go
func NewService(store UserStore) *Service { ... }

// Never return interfaces from constructors
```

### Don't Create Interfaces Prematurely

Wait for 2+ implementations or a testability requirement. Start concrete, extract an interface when a second consumer or test mock demands it.

## Struct Embedding

Embedding promotes the inner type's methods — composition, not inheritance:

```go
type Server struct {
    http.Handler // promotes ServeHTTP
    addr string
}
```

Use embedding when the outer type "is an enhanced version" of the inner. Use a named field when you only need it internally.

## Pointer vs Value Receivers

| Pointer `(s *Server)` | Value `(s Server)` |
|---|---|
| Method modifies the receiver | Receiver is small and immutable |
| Contains `sync.Mutex` or similar | Basic type (int, string) |
| Large struct | Read-only accessor |

Be consistent — if one method uses a pointer receiver, all should.
