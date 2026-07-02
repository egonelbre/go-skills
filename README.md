# Go Skills

LLM-facing convention files for Go projects. Each file is a self-contained rule list — load exactly one, matching the project type. All rules assume Go 1.25+ and cover only items that override or disambiguate LLM defaults.

### [go-conventions.md](go-conventions.md)

Plain Go projects: naming, package structure, construction, error handling, resources, context, concurrency, common traps, testing, security.

### [go-encore-conventions.md](go-encore-conventions.md)

The same rules adapted for [Encore](https://encore.dev) apps — where Encore's compiler constraints override standard Go practice — plus the Encore API reference (app structure, APIs, auth, middleware, infrastructure, errors, testing, CLI).

## Maintenance

The two files intentionally overlap on most general-Go rules so that each stands alone. When editing a shared rule, update both files — drift between the copies is the main maintenance hazard in this repo.
