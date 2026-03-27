# Go Project Structure Guide

How to divide Go projects into packages and organize them for clarity.

## Core Principle: Organize for Human Cognition

Package structure exists to help people find, understand, and reason about code. Working memory holds roughly 4±1 items at a time. Every package boundary, every import, every indirection is a cognitive cost. The goal is to minimize the total mental effort required to work in the codebase — not to satisfy an abstract ideal of "clean architecture."

There is no universally correct structure. There are only trade-offs.

## 1. Define Interfaces and Types at the Root

The root package of a project should define the vocabulary: the core types, interfaces, and constants that every other package speaks in terms of.

**Upspin** does this well. The root package `upspin.io` defines `DirServer`, `StoreServer`, `KeyServer`, `Client`, `Packer`, `Config` — all the interfaces and domain types. No implementation lives here. Every other package imports the root and programs against these abstractions.

**Why this works:** It creates a single, stable point of reference. New contributors read one package and understand what the system *is*. Dependency flow is clean — everything points inward toward the root types, never outward toward implementations.

**But exercise restraint.** Only promote an interface to the root package when it genuinely has multiple implementations that different parts of the system must abstract over. Upspin needs `DirServer`, `StoreServer`, and `KeyServer` at the root because the entire system is built around swapping in-process, remote, and cached variants. Most projects are not like this. If an interface has only one implementation, it belongs next to that implementation — not in the root. Premature root-level interfaces add indirection without payoff and obscure what the system actually does.

**Guideline:**
- The root package defines *what things are*, not *how they work*.
- If your root package imports anything besides the standard library, reconsider.
- Only define an interface at the root when multiple packages need to abstract over multiple implementations. One interface, one implementation — keep them together.
- Name types after domain concepts, not technical patterns.

## 2. Group by What Changes Together

Code that is thought about together should live together. This is more fundamental than grouping by technical category.

Avoid the "classification trap" — organizing by MVC layers, by file type, or by framework role (`models/`, `controllers/`, `views/`). This splits every feature across multiple directories. Changing a single behavior requires touching many packages, each of which forces a context switch.

**Prefer feature-based grouping** when the project has distinct functional areas:

```
blog/        -- blog posts, feeds, rendering
dl/          -- downloads page, file metadata
pkgdoc/      -- package documentation
redirect/    -- URL redirects
```

The `x/website` project follows this pattern. Each internal package owns a complete slice of functionality — its handlers, its data, its templates. Packages are loosely coupled; changing `blog/` doesn't require understanding `dl/`.

**Guideline:**
- Ask "when I change feature X, which files do I touch?" Those files belong together.
- A package should represent a coherent idea, not a technical category.
- "Bubbles of ideas" — keep related concepts in the same mental space.

## 3. Separate Interface from Implementation with Sub-packages

When a single interface has multiple implementations, use sub-packages under the interface's package:

```
dir/
  dir.go              -- package dir (shared helpers, maybe nothing)
  inprocess/          -- in-memory implementation
  remote/             -- RPC client implementation
  server/             -- persistent server implementation
  dircache/           -- caching decorator
  unassigned/         -- stub that returns errors
```

Upspin uses this pattern for all three service types (`dir/`, `store/`, `key/`). Each sub-package implements the same interface from the root package but with different trade-offs.

**Guideline:**
- The parent directory names the *concept*; sub-directories name the *variant*.
- All variants import the root interface, never each other.
- Decorators (caching, permissions, logging) are also sub-packages — they wrap the interface without knowing which implementation is inside.

## 4. Use Registry and Init Patterns for Pluggability

When implementations must be selected at startup without the caller knowing all options, use a registry:

```go
// pack/pack.go
func Register(p upspin.Packer) { ... }
func Lookup(name upspin.Packing) upspin.Packer { ... }

// pack/ee/ee.go
func init() {
    pack.Register(&packer{})
}
```

The `cmd/` package imports the desired implementations with blank imports (`_ "upspin.io/pack/ee"`), triggering their `init()` registration.

Upspin uses this for packers, transports, and storage backends. It allows binaries to include only the implementations they need.

**Guideline:**
- Registry packages define `Register()` and `Lookup()` — nothing else.
- Implementation packages call `Register()` in `init()`.
- The binary's `main.go` controls which implementations are linked via blank imports.
- Use sparingly. Most projects don't need this level of pluggability.

## 5. Respect Dependency Direction

Dependencies should flow in one direction: from specific to general, from implementation to abstraction.

```
cmd/             → wires everything together
  ↓
feature packages → implement behavior
  ↓
core framework   → provides shared infrastructure (web framework, RPC)
  ↓
root types       → define interfaces and domain vocabulary
  ↓
utilities        → errors, log, path (stateless, generic)
```

**No cycles.** If package A imports B, B must not import A — directly or transitively. This is enforced by the Go compiler, but you should also enforce it *conceptually*: a utility package should not know about your domain; your domain should not know about your HTTP framework.

**Guideline:**
- Draw the import graph. If it's tangled, your packages are too coupled.
- If two packages need each other, they're either one package or they need a shared interface in a third.
- Foundation packages (errors, logging, paths) depend on nothing internal.

## 6. Right-Size Your Packages

A package should be a single "chunk" — a coherent unit that fits in working memory.

**Too small:** A package with one 20-line file adds navigation overhead without providing conceptual compression. The reader must jump to another file just to see a trivial helper.

**Too large:** A package with 50 files and 10,000 lines exceeds working memory. The reader can't hold the package's full behavior in mind.

**Right-sized:** A package that you can describe in one sentence without using "and." The `access` package parses and enforces access control files. The `path` package validates and manipulates Upspin path names.

**Guideline:**
- If you can't name it with a single noun or short noun phrase, it may be doing too much.
- Below ~30,000 LOC total, fewer packages is usually better than more.
- Don't create a package for a single type unless that type has multiple implementations.
- Three similar lines of code is better than a premature `util` package.

## 7. Name Packages After What They Provide

Package names should describe their contents, not their role in an architecture diagram.

**Good names:** `access`, `path`, `errors`, `blog`, `redirect`, `gitfs`
**Bad names:** `utils`, `helpers`, `common`, `base`, `core`, `service`, `manager`

The standard library is the model: `net/http`, `encoding/json`, `crypto/tls`. Each name tells you what *thing* lives inside.

**Guideline:**
- Use singular nouns: `user`, not `users`. The package *is* the namespace.
- Avoid stuttering: `user.User` is acceptable; `user.UserService` is not.
- If a package name duplicates its parent path, one of them is unnecessary.

## 8. Manage Cross-Cutting Concerns Explicitly

Logging, metrics, configuration, and error handling cut across all packages. Handle them with discipline:

- **Errors:** Define a project-wide error package with structured error types (Upspin's `errors` package with `errors.E()`, `errors.Op`, and error kinds).
- **Configuration:** Pass config as an explicit parameter (Upspin's `Config` interface), not as a global.
- **Logging:** A thin logging package imported everywhere is acceptable. Keep it minimal.
- **Metrics:** Same as logging — thin, imported widely, defined once.

**Guideline:**
- Cross-cutting packages sit at the bottom of the dependency tree.
- They must not import domain packages.
- Prefer explicit parameter passing over package-level globals.

## 9. Framework-Driven Structure: Encore

Some frameworks impose their own package conventions. When using such a framework, follow its canonical layout — deviating costs more than it saves (see "Thoughts on Code Organization" on canonical layouts). Encore is a notable example for Go.

**In Encore, each service is a package.** A Go package becomes a service the moment it defines an `//encore:api` endpoint. The package name *is* the service name. This means package boundaries are also deployment boundaries — Encore can run them in-process or as separate microservices.

```
myapp/
  encore.app
  user/              -- user service (has //encore:api endpoints)
    user.go
    migrations/
  billing/           -- billing service
    billing.go
    invoice.go
    migrations/
  email/             -- email service
    email.go
```

**How this changes the general guidelines:**

- **Feature-based grouping is mandatory**, not just recommended. Each service package owns its API endpoints, database migrations, pub/sub subscriptions, and business logic. This aligns naturally with guideline 2 (group by what changes together).
- **Sub-packages are strictly internal.** Within a service, sub-packages can hold helpers and organize code, but they cannot define API endpoints. They are invisible to other services.
- **Inter-service communication is explicit.** You call another service's API like a regular function (`user.GetProfile(ctx, ...)`), but Encore handles the RPC. This enforces clean dependency direction (guideline 5) at the framework level.
- **Infrastructure is declared per-service.** Databases, caches, pub/sub topics, and cron jobs are declared as package-level variables within the service that owns them. Each service gets its own database by default — sharing requires explicit opt-in via `sqldb.Named()`.
- **No root interface package needed.** Encore generates the service interfaces and RPC plumbing. You don't need a root package defining `UserService` or `BillingService` interfaces — the `//encore:api` annotations handle this. Shared domain types (if any) can live in a plain package with no endpoints.
- **System directories for scale.** When the number of services grows, group related services into system directories. These are purely organizational — no runtime behavior:

```
myapp/
  encore.app
  payments/          -- system directory
    billing/         -- service
    invoice/         -- service
  identity/          -- system directory
    user/            -- service
    auth/            -- service
```

**Guideline:**
- One service = one package. Keep the service focused on a single domain concept.
- Put helpers in sub-packages within the service, not in shared top-level packages.
- Share data between services through API calls and pub/sub, not by importing another service's internal types.
- Use system directories to group related services when the flat list gets unwieldy.
- Follow Encore's conventions for infrastructure declaration — databases, caches, and topics are package-level variables in the owning service.

## Summary of Trade-offs

| Decision | Fewer Packages | More Packages |
|---|---|---|
| Navigation cost | Lower — less jumping | Higher — more files to find |
| Cognitive scope | Wider — more to hold in mind | Narrower — smaller chunks |
| Coupling risk | Higher — temptation to reach across | Lower — compiler-enforced boundaries |
| Reuse potential | Lower — entangled code | Higher — isolated units |
| Refactoring cost | Lower for small changes | Lower for large changes |

The right balance depends on your team, your project's size, and how fast it's changing. Start with fewer packages. Split when you feel the pain of coupling, not before.

## Quick Checklist

Before creating a new package, ask:

1. Can I describe this package in one sentence without "and"?
2. Does it have a clear, noun-based name?
3. Does it depend only on packages below it in the dependency hierarchy?
4. Would the code be harder to understand if it stayed where it is?
5. Will at least two other packages import it, or does it have multiple implementations?

If you answered "no" to any of these, reconsider whether a new package is warranted.
