// Package vefx provides Venezuelan exchange rates from public sources.
//
// It exposes two data sources and the gap between them:
//
//   - [BCV]: the official reference rates published by the Banco Central de
//     Venezuela on www.bcv.org.ve, scraped from the homepage.
//   - [BinanceP2P]: the market price of a currency pair, aggregated from public
//     Binance P2P advertisements.
//
// The "brecha" (Spanish for "gap") is the premium of the market rate over the
// official rate, a measure of parallel-market pressure on the bolívar.
//
// Neither source is backed by a supported public API contract: BCV's page
// layout and Binance's bapi endpoint can change, be rate-limited, or be
// geo-blocked without notice. See the README for current caveats.
package vefx

import (
	"errors"
	"fmt"
	"time"
)

// Source identifies the origin of a rate.
type Source int

const (
	// SourceBCV marks a rate published by the Banco Central de Venezuela.
	SourceBCV Source = iota + 1
	// SourceBinanceP2P marks a rate aggregated from Binance P2P ads.
	SourceBinanceP2P
)

// String returns a stable, lowercase identifier for the source.
func (s Source) String() string {
	switch s {
	case SourceBCV:
		return "bcv"
	case SourceBinanceP2P:
		return "binance_p2p"
	default:
		return "unknown"
	}
}

// Rate is a single exchange-rate observation: Value units of the Quote currency
// per one unit of the Base currency.
type Rate struct {
	ObservedAt time.Time // Publication date (BCV) or fetch time (P2P).
	Base       string    // ISO 4217 base currency, e.g. "USD".
	Quote      string    // ISO 4217 quote currency, e.g. "VES".
	Value      float64   // Amount of Quote per 1 Base.
	Source     Source    // Where the rate came from.
}

// Quote is an aggregated market price derived from many P2P advertisements.
type Quote struct {
	ObservedAt time.Time // Time the quote was fetched.
	Base       string    // Crypto asset being priced, e.g. "USDT".
	Quote      string    // Fiat currency, e.g. "VES".
	TradeType  string    // Taker side that was queried ("BUY" or "SELL").
	Median     float64   // Median advertisement price.
	Lowest     float64   // Lowest advertisement price.
	Highest    float64   // Highest advertisement price.
	Ads        int       // Number of advertisements aggregated.
}

// Rate returns the representative (median) price as a [Rate], so a Quote can be
// compared against an official rate with [Brecha].
func (q Quote) Rate() Rate {
	return Rate{
		Base:       q.Base,
		Quote:      q.Quote,
		Value:      q.Median,
		Source:     SourceBinanceP2P,
		ObservedAt: q.ObservedAt,
	}
}

// ErrNoRates is returned when a source responds but yields no usable rates.
var ErrNoRates = errors.New("vefx: no rates returned")

// Brecha returns the premium (or discount) of the market rate relative to the
// official rate, as a fraction:
//
//	brecha = (market - official) / official
//
// Multiply by 100 to express it as a percentage. A market rate of 1100 against
// an official rate of 949.22 yields a brecha of about 0.159 (15.9%). Both rates
// must describe the same Base/Quote pair.
func Brecha(official, market Rate) (float64, error) {
	if official.Value <= 0 {
		return 0, fmt.Errorf("vefx: brecha: official rate must be positive, got %v", official.Value)
	}
	if market.Value <= 0 {
		return 0, fmt.Errorf("vefx: brecha: market rate must be positive, got %v", market.Value)
	}
	if official.Base != market.Base || official.Quote != market.Quote {
		return 0, fmt.Errorf("vefx: brecha: currency mismatch: %s/%s vs %s/%s",
			official.Base, official.Quote, market.Base, market.Quote)
	}
	return (market.Value - official.Value) / official.Value, nil
}
