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

## Progress (2027-01-01)
- Confirmed **zero external consumers** of `github.com/ralvarez-go/vefx` across all local repos.
- Added `'vefx'` to `ralvarez-infra/go-vanity/src/modules.js` (`node --test`: **27/27 pass**).
- Updated `vefx/go.mod` (`module go.ralva.dev/vefx`, `go 1.27.4`) and `vefx/README.md` (`go test -race`: **13/13 pass**, `golangci-lint`: **0 issues**).
- Remaining: deploy `go-vanity` (`wrangler deploy`), push `vefx`, and cut the next tag so `go get go.ralva.dev/vefx` resolves live.

## Resolution (2027-01-01)
- `go-vanity` deployed live (version `277fd81d-4dd0-42fc-9002-b72c2cc3fb91`); `https://go.ralva.dev/vefx?go-get=1` serves `go.ralva.dev/vefx git https://github.com/ralvarez-go/vefx`.
- Released `go.ralva.dev/vefx` tag `v0.2.0`.
