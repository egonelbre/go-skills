# pprof

`go tool pprof` analyzes CPU, memory, goroutine, and contention
profiles. benchstat says whether the code got slower; pprof says
where the time and memory go.

## Collecting a profile

From a benchmark — profile one benchmark (`-bench='^BenchmarkX$'`),
since the profile covers the whole test binary and unrelated
benchmarks pollute it:

```sh
go test -run='^$' -bench='^BenchmarkX$' -benchmem \
    -cpuprofile=cpu.out -memprofile=mem.out ./pkg
```

This also writes the test binary as `pkg.test`, which pprof finds
automatically for source listings.

From a running service with `net/http/pprof` imported
(`import _ "net/http/pprof"`):

```sh
go tool pprof -top 'http://localhost:6060/debug/pprof/profile?seconds=30'  # CPU
go tool pprof -top http://localhost:6060/debug/pprof/heap                  # memory
```

Other endpoints: `/allocs`, `/goroutine`, `/mutex`, `/block` (the
last two need `runtime.SetMutexProfileFraction` /
`runtime.SetBlockProfileRate` in the program). From code, use
`runtime/pprof` (`StartCPUProfile`, `WriteHeapProfile`).

## Analyzing — stay non-interactive

- `go tool pprof -top cpu.out` — hottest functions by self time.
- `go tool pprof -top -cum cpu.out` — by cumulative time; shows which
  call trees dominate.
- `go tool pprof -list 'FuncName' cpu.out` — annotated source of
  matching functions (regexp); this is where line-level cost lives.
- `go tool pprof -peek 'FuncName' cpu.out` — callers and callees.
- `go tool pprof -tree -nodecount=20 cpu.out` — call-graph rendering.
- `-focus=regexp` / `-ignore=regexp` — restrict samples to paths
  through (or not through) matching nodes.
- `go tool pprof -svg -output=cpu.svg cpu.out` — graph as a file.

## Memory profiles

Heap profiles carry four sample types; pick with `-sample_index`:

```sh
go tool pprof -sample_index=alloc_space -top mem.out   # total bytes allocated
go tool pprof -sample_index=alloc_objects -top mem.out # allocation count
go tool pprof -sample_index=inuse_space -top mem.out   # live bytes (leak hunting)
```

`alloc_*` answers "what churns the GC" (pairs with `-benchmem`
regressions); `inuse_*` answers "what holds memory".

## Comparing two profiles

```sh
go tool pprof -diff_base=old.out -top new.out
```

Negative entries shrank, positive grew. Collect both profiles from
the same benchmark and count, only the code differing.

The same move finds goroutine leaks: grab `/debug/pprof/goroutine`
twice and diff; a growing identical stack is the leak.

## Pitfalls

- CPU profiles sample at 100Hz: a benchmark that runs milliseconds
  yields too few samples — raise `-benchtime` until the profile has
  hundreds of samples.
- `-list` takes a regexp: dots in qualified names match anything, and
  an unanchored name may match several functions.
