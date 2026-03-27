# Architecture

This repository contains guides for structuring Go projects, with specific attention to the Encore framework.

## Documents

### [go-package-structure-guide.md](go-package-structure-guide.md)

How to divide Go projects into packages. Covers core principles — cognitive load, feature-based grouping, dependency direction, package sizing and naming — drawn from analysis of real projects (upspin, x/website) and software design writing. Includes a section on how Encore's service model changes the general rules.

### [encore-app-structure.md](encore-app-structure.md)

How Encore applications are laid out. Services as packages, sub-packages as internal helpers, system directories for grouping, and inter-service calls.

### [encore-apis.md](encore-apis.md)

How to define APIs in Encore. Endpoint annotations, access controls, function signatures, request/response data locations, path parameters, raw endpoints, middleware, request validation, authentication, and structured errors.

### [encore-infrastructure.md](encore-infrastructure.md)

How Encore declares and manages infrastructure. SQL databases and migrations, caching (Redis), pub/sub, object storage, secrets, cron jobs, configuration, and app metadata.

### [encore-testing.md](encore-testing.md)

How to test Encore applications. Database testing, endpoint and service mocking, service instance isolation, config overrides, pub/sub message assertions, and auth context in tests.
