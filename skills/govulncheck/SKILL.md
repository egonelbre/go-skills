---
name: govulncheck
description: Scan Go code for known vulnerabilities with govulncheck. Use when auditing dependencies for CVEs, checking whether a reported vulnerability actually affects the code, or scanning a built binary.
---

# govulncheck

Read [govulncheck.md](govulncheck.md) and judge vulnerabilities by reachability, not by module version alone.

If `govulncheck` is not on `PATH`, install it first: `go install golang.org/x/vuln/cmd/govulncheck@latest`
