# benchstat

A CLI that computes statistical summaries and A/B comparisons of Go
benchmarks. It reports medians with confidence intervals and marks a
difference as noise (`~`) unless it is statistically significant — a
single benchmark run proves nothing.

## When to use benchstat

- Measure whether a code change made benchmarks faster or slower.
- Compare benchmark results across configurations (GOMAXPROCS,
  sub-benchmark variants, GOOS/GOARCH).
- Summarize a single benchmark run with proper statistics.

For the effect on generated code rather than runtime, compare the
binaries with ixdiff.

## Workflow

1. Benchmark both versions with enough samples (10 is the minimum for
   significance, keep the count fixed):

   ```sh
   go test -run='^$' -bench=. -count=10 ./pkg > old.txt
   # apply the change
   go test -run='^$' -bench=. -count=10 ./pkg > new.txt
   ```

2. Compare: `benchstat old.txt new.txt`
   (label columns with `benchstat old=old.txt new=new.txt`).
3. Read the verdict from the `vs base` column; treat `~` as "no
   change", whatever the raw medians suggest.
4. Report the significant deltas and the geomean; a conclusion drawn
   from a `~` row or a single run is not a result.

## Reading the output

```
         │   old.txt   │             new.txt               │
         │   sec/op    │   sec/op     vs base              │
Encode-8   1.718µ ± 1%   1.423µ ± 1%  -17.20% (p=0.000 n=10)
Decode-8   3.066µ ± 0%   3.070µ ± 2%        ~ (p=0.446 n=10)
geomean    2.295µ        2.090µ        -8.94%
```

- `1.718µ ± 1%` — median and 95% confidence interval.
- `vs base` — change relative to the first input file.
- `~` — the difference is likely noise (p ≥ 0.05 by default; tune
  with `-alpha`).
- `geomean` — overall proportional change across all benchmarks.
- Significant ≠ large: low-noise data flags tiny changes as
  significant. Judge the percentage, not just the p-value.
- With `-benchmem`, memory rows (`B/op`, `allocs/op`) get the same
  treatment; `ns/op` displays normalized as `sec/op`.

## Flags

- `-filter <query>` — restrict benchmarks: `key:value`,
  `key:/regexp/`, `key:(a OR b)`, `-x` for NOT, spaces mean AND;
  keys include `.name`, `.fullname`, `.unit`, `/subname`, file-level
  config like `goos`. Example: `-filter '.unit:sec/op /format:json'`.
- `-row`, `-col`, `-table <projection>` — reshape the report.
  Defaults: rows `.fullname`, columns `.file`, tables `.config`.
  Example: columns per sub-benchmark variant instead of per file:
  `benchstat -row .name -col /gomaxprocs results.txt`.
- `-ignore <keys>` — ignore variations in the listed keys when
  grouping.
- `-alpha α` — significance threshold (default 0.05).
- `-format csv` — machine-readable output.

## Pitfalls

- **Noise dominates careless runs.** Benchmark on an idle machine,
  not on battery; thermal throttling and background load produce
  phantom regressions.
- **Never rerun until significant.** At α=0.05, ~5% of comparisons
  go significant by chance; rerunning until one does is how false
  results are manufactured. Pick the count up front and keep it.
- **Comparisons need identical setups.** Same machine, same flags,
  same count; only the change under test differs.
