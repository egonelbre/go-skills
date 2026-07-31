---
name: benchstat
description: Compare Go benchmark results with the benchstat CLI, which separates real changes from noise statistically. Use when running or comparing Go benchmarks, measuring a performance change, or deciding whether a benchmark difference is significant.
---

# benchstat

Read [benchstat.md](benchstat.md) and compare benchmark runs with benchstat instead of eyeballing single-run numbers.

If `benchstat` is not on `PATH`, install it first: `go install golang.org/x/perf/cmd/benchstat@latest`
