---
title: Migrate module path from github.com/ralvarez-go/vefx to go.ralva.dev/vefx
priority: p2
section: tech-debt
topics:
    - modules
    - vanity
    - go-architect
---
Go layout audit 2027-01-01 (`go-architect` vanity-import convention): `vefx/go.mod` declares `github.com/ralvarez-go/vefx` and `go 1.27`, making it the only `ralvarez-go/*` library outside `go.ralva.dev/*`.

Done when `go-vanity` serves `go.ralva.dev/vefx`, `go.mod` uses the vanity path and current Go patch pin, and consumers are updated.
