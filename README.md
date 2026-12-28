# vefx

Venezuelan exchange rates in Go, from public sources, with no dependencies.

`vefx` fetches two independent views of the bolívar market and computes the gap
between them:

| Function | Source | What it returns |
|---|---|---|
| [`BCV`](#bcv) | Banco Central de Venezuela homepage | Official reference rates (USD, EUR, CNY, TRY, RUB per VES) |
| [`BinanceP2P`](#binancep2p) | Binance P2P public ads | Market price aggregated from live advertisements |
| [`Brecha`](#brecha) | — | Premium of the market rate over the official rate |

## Install

```sh
go get github.com/ralvarez-go/vefx
```

## Usage

```go
package main

import (
    "context"
    "fmt"

    "github.com/ralvarez-go/vefx"
)

func main() {
    ctx := context.Background()

    official, err := vefx.BCV(ctx)
    if err != nil {
        panic(err)
    }

    market, err := vefx.BinanceP2P(ctx, vefx.P2POptions{})
    if err != nil {
        panic(err)
    }

    // BCV prices USD; P2P prices USDT. USDT tracks USD ~1:1, so remap the
    // base before comparing.
    var usdOfficial vefx.Rate
    for _, r := range official {
        if r.Base == "USD" {
            usdOfficial = r
            break
        }
    }
    usdMarket := market.Rate()
    usdMarket.Base = "USD"

    gap, err := vefx.Brecha(usdOfficial, usdMarket)
    if err != nil {
        panic(err)
    }
    fmt.Printf("brecha: %.1f%%\n", gap*100)
}
```

### BCV

`BCV(ctx)` scrapes the official rates from <https://www.bcv.org.ve/> and returns
one `Rate` per currency the site publishes, each denominated in VES. The
publication date comes from the page's `dc:date` field.

`www.bcv.org.ve` serves an incomplete TLS chain (its leaf is issued by a Sectigo
intermediate the server does not send), so strict clients fail with
`certificate signed by unknown authority`. `vefx` bundles that intermediate and
appends it to the system trust pool, so `BCV` works out of the box. If BCV
rotates to a different certificate authority, use `BCVWithClient` with a custom
`*http.Client`.

### BinanceP2P

`BinanceP2P(ctx, opts)` queries the public Binance P2P advertisement search and
aggregates the results into a `Quote` (median, lowest, highest, ad count).

The endpoint is **unofficial** and read-only: it is Cloudflare-fronted, may be
rate-limited or geo-blocked, and can change without notice. It is intended as a
market-sentiment signal, not a trading API.

Note the taker-side inversion: requesting `TradeType: "BUY"` (you buy the
asset) returns advertisements where advertisers **sell** it, and vice versa.
`Quote.TradeType` records the side you queried.

### Brecha

`Brecha(official, market)` returns `(market - official) / official` as a
fraction; multiply by 100 for a percentage. Both rates must describe the same
Base/Quote pair. Because BCV quotes USD and Binance P2P quotes USDT, remap the
base (see the example above) before comparing.

## Caveats

- Neither source is backed by a supported public API contract. Page layouts,
  endpoints and rate limits can change at any time.
- Binance P2P may be unavailable from some networks (geo-blocking).
- Rates move quickly; cache results according to your use case.

## License

MIT — see [LICENSE](LICENSE).
