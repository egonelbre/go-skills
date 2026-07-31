---
name: deadcode
description: Find unreachable functions in Go programs with the deadcode CLI. Use when hunting dead code before a refactor or deletion sweep, or checking whether a function is still called and by what path.
---

# deadcode

Read [deadcode.md](deadcode.md) and let the call-graph analysis decide what is dead instead of grepping for callers.

If `deadcode` is not on `PATH`, install it first: `go install golang.org/x/tools/cmd/deadcode@latest`
