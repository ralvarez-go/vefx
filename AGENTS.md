# vefx — agent guide

Standalone public Go library for Venezuelan exchange rates: BCV official rates
(scraped), Binance P2P market price, and the brecha between them. No
dependencies beyond the standard library.

## Commands

- `go test ./...` — run the test suite (fixture-based, no live network).
- `go test -race ./...` — race detector.
- `go vet ./...` — vet.
- `golangci-lint run` — lint (config in `.golangci.yml`).
- `gofmt -l .` — must be empty.

## Layout

- `vefx.go` — package doc, `Source`, `Rate`, `Quote`, `Brecha`.
- `bcv.go` — BCV homepage scraper, embedded TLS intermediate, `BCV`/`BCVWithClient`.
- `binancep2p.go` — Binance P2P bapi client, `BinanceP2P`, `P2POptions`, `Quote`.
- `*_test.go` — fixture-driven tests.
- `testdata/` — captured BCV HTML and Binance P2P JSON fixtures.
- `bcv_intermediate.pem` — Sectigo intermediate embedded for TLS (see `bcv.go`).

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

## Boundaries

- **Always:** run `go test -race ./...` and `golangci-lint run` before declaring
  a change done.
- **Ask first:** changing the public API (`Rate`, `Quote`, `Brecha`,
  `P2POptions`), the module path, or the license.
- **Never:** commit secrets; this repo is public. Do not add private module
  paths (`go.ralva.dev/*`) or reference private repos in code or docs.
