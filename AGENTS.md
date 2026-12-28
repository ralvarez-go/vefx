# vefx — agent guide

Standalone public Go library for Venezuelan exchange rates: BCV official rates
(scraped), Binance P2P market price, and the brecha between them. No
dependencies beyond the standard library. Published at
`github.com/ralvarez-go/vefx` under MIT.

## Commands

Toolchain is pinned in `mise.toml` (`mise install` once per clone; `mise trust`
if prompted). Tasks:

- `task check` — the full gate: `fmt:check` → `align:check` → `lint` → `test` → `scan`.
- `task test` / `task test:short` — fixture tests (`httptest` + `testdata/`, no
  live network). All tests are logic-tier; there is no e2e tier, so `task test`
  is the only tier to run.
- `task lint` / `task lint:fix` — golangci-lint (`.golangci.yml`, `modernize`
  enabled). `task modernize` runs `go fix ./...`.
- `task fmt` / `task fmt:check` — goimports + gofmt. `task align:fix` fixes
  struct field alignment.
- Scans: `task scan` (trivy fs: vuln + secrets; part of `check`);
  `task scan:deps` (osv-scanner) and `task scan:go` (govulncheck) need network
  and stay out of the offline gate — CI runs them on every push/PR and daily
  (`scan.yml`); also run them before cutting a release.
- `task build`, `task tidy`, `task deps:check`.
- `task tag -- vMAJOR.MINOR.PATCH` — validate, tag, push (then `gh release create`).
- `rsk sync` — restore skill symlinks from `.rsk/rsk.lock` on a fresh clone.

## Layout

- `vefx.go` — package doc, `Source`, `Rate`, `Quote`, `Brecha`.
- `bcv.go` — BCV homepage scraper, embedded TLS intermediate, `BCV`/`BCVWithClient`.
- `binancep2p.go` — Binance P2P bapi client, `BinanceP2P`, `P2POptions`, `Quote`.
- `*_test.go` — fixture-driven tests.
- `testdata/` — captured BCV HTML and Binance P2P JSON fixtures (sanitized).
- `bcv_intermediate.pem` — Sectigo intermediate embedded for TLS (see `bcv.go`).
- `.github/workflows/` — `ci.yml` (test + lint + scan) and `scan.yml` (daily).
- `.rsk/` — pinned agent-skill manifests (committed; no machine paths).

## Conventions

- Standard library only; do not add third-party dependencies without discussion.
- Exact decimals are not required here; rates are `float64` for a market-signal
  use case. Do not introduce `decimal` types.
- Keep parsers resilient to page/endpoint drift: return wrapped errors that
  mention the source (`vefx: bcv: ...`, `vefx: binance p2p: ...`).
- Tests must not hit the live network; use `testdata/` fixtures and
  `httptest` servers. Live smoke tests are manual.
- The BCV TLS workaround must stay `x509.CertPool`-based; never use
  `InsecureSkipVerify`.
- Test fixtures stay sanitized: no third-party PII (Binance advertiser
  `userNo`/`nickName`/contact fields) in `testdata/`.

## Boundaries

- **Always:** run `task check` before declaring a change done; run
  `task scan:deps` + `task scan:go` before cutting a release.
- **Ask first:** changing the public API (`Rate`, `Quote`, `Brecha`,
  `P2POptions`), the module path, or the license.
- **Never:** commit secrets; this repo is public. Do not add private module
  paths (`go.ralva.dev/*`) or reference private repos in code or docs. Never
  commit `.codegraph/` (regenerable index) or unsanitized fixtures.