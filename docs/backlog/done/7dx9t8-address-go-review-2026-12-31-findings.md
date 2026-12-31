---
title: Address Go review 2026-12-31 findings
priority: p3
section: tech-debt
topics:
    - go-review-2026-12-31
---
## Context
Portfolio Go review 2026-12-31: 806 non-generated Go LOC across 1 module(s). Use go.ralva.dev/* personal libraries. Keep go-architect conventions; keep this task scoped.

## Findings
- [ ] Module path `github.com/ralvarez-go/vefx` differs from personal family `go.ralva.dev/<name>`; decide legacy exception or rename in one window.
- [ ] Split/review functions >80 lines (1 total; top: `binancep2p.go:66` BinanceP2P (87L)).

## Resolution (2026-12-31)
- Module path `github.com/ralvarez-go/vefx` is kept as a documented legacy exception: it is published and consumed via that path (`README.md` `go get`), so renaming would be a breaking module-path change outside this scoped item.
- Split `BinanceP2P` (87L) into `fetchP2PSearch` + `p2pPrices` helpers; error text and behavior unchanged. `GOWORK=off go test ./...` and `go vet ./...` pass.
- Pre-existing unstaged `docs/backlog/project.md` change left untouched.
