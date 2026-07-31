---
name: ixdiff
description: Compare the assembly of two binaries with the ixdiff CLI to see low-level optimization effects. Use when checking how a compiler version, build flag, or code change affected generated code — code size, instruction counts, or per-function assembly diffs.
---

# ixdiff

Read [ixdiff.md](ixdiff.md) and compare the binaries with ixdiff instead of raw objdump diffs.

If `ixdiff` is not on `PATH`, install it first: `go install github.com/loov/ixdiff@latest`
