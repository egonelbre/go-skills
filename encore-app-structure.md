# Encore: Application Structure

Encore uses a monorepo design where one application contains the entire backend.

## Directory Layout

```
/app-name
  encore.app              -- app configuration
  service1/
    migrations/
      1_create_table.up.sql
    service1.go
    service1_test.go
  service2/
    service2.go
```

## Services

A **service** is a Go package that defines at least one API endpoint. The package name becomes the service name.

```go
package greeting

//encore:api public
func Hello(ctx context.Context, p *HelloParams) (*HelloResponse, error) {
    return &HelloResponse{Message: "Hello, " + p.Name}, nil
}
```

Services can use a struct with `//encore:service` for initialization and dependency injection:

```go
//encore:service
type Service struct {
    client *sendgrid.Client
}

func initService() (*Service, error) {
    client, err := sendgrid.NewClient()
    return &Service{sendgridClient: client}, err
}

//encore:api private
func (s *Service) Send(ctx context.Context, p *SendParams) error {
    // Use s.client
}
```

Graceful shutdown via `Shutdown(force context.Context)` method.

## Sub-packages

Sub-packages within a service are **internal** to that service. They cannot define API endpoints. Use them for helpers and code organization.

## System Directories

For large apps, group related services into system directories. These are logical groupings with no special runtime behavior:

```
/app-name
  encore.app
  system1/
    service1/
    service2/
  system2/
    service3/
```

## Inter-Service Calls

Call APIs in other services like regular Go function calls:

```go
import "encore.app/hello"

//encore:api public
func MyAPI(ctx context.Context) error {
    resp, err := hello.Ping(ctx, &hello.PingParams{Name: "World"})
    // ...
}
```
