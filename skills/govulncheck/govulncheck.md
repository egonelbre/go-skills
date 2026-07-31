# govulncheck

Scans Go code against the Go vulnerability database. Its edge over
plain dependency scanners is call analysis: in source mode it reports
a vulnerability only when a vulnerable *function* is reachable from
your code, so the findings are worth acting on.

## Workflow

1. Scan: `govulncheck ./...`
2. Read the split: findings under "affects your code" are reachable
   and need action; modules listed as merely imported (or only
   required) are informational.
3. For each reachable finding, show the call path with
   `govulncheck -show traces ./...`, then upgrade the module past the
   fixed version: `go get example.com/mod@vX.Y.Z && go mod tidy`.
4. Rescan until the run exits clean — govulncheck exits non-zero
   while reachable vulnerabilities remain.

## Modes and flags

- `govulncheck -mode=binary ./bin/app` — scan a built binary
  (symbol-level, no source needed).
- `-scan module|package|symbol` — coarser levels are faster but lose
  reachability; symbol is the default.
- `-test` — include test code in the analysis.
- `-format json|sarif|openvex` — machine-readable output for CI.
- `-C dir` — run in another directory.

## Pitfalls

- Reachability is static: reflection or `go:linkname` calls into a
  vulnerable function are invisible, so "not called" is strong
  evidence, not proof.
- The analysis covers one build configuration; platform-specific code
  may need a scan per GOOS/GOARCH (`GOOS=linux govulncheck ./...`).
- Standard library vulnerabilities are reported against the toolchain
  version — the fix is upgrading Go, not a module.
