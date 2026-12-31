package vefx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"time"
)

// DefaultBinanceP2PURL is the public Binance P2P advertisement search endpoint.
// It is an unofficial, Cloudflare-fronted endpoint: it may be rate-limited,
// geo-blocked, or changed without notice, and it is read-only (no order
// placement).
const DefaultBinanceP2PURL = "https://p2p.binance.com/bapi/c2c/v2/friendly/c2c/adv/search"

// p2pUserAgent mimics a browser because the endpoint sits behind Cloudflare and
// rejects requests that do not look like they came from the P2P site.
const p2pUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 vefx/0.1"

// maxP2PBody limits how much of the Binance response is read.
const maxP2PBody = 8 << 20 // 8 MiB

// Default asset, fiat and taker side used when [P2POptions] leaves them empty.
const (
	defaultP2PAsset     = "USDT"
	defaultP2PFiat      = "VES"
	defaultP2PTradeType = "BUY"
	defaultP2PRows      = 20
	maxP2PRows          = 100
)

// p2pHTTPClient is the default client for Binance P2P.
var p2pHTTPClient = &http.Client{
	Transport: http.DefaultTransport.(*http.Transport).Clone(),
	Timeout:   30 * time.Second,
}

// P2POptions controls a Binance P2P quote request. The zero value is valid and
// prices USDT/VES on the "buy" side.
type P2POptions struct {
	// HTTPClient overrides the HTTP client used. Optional.
	HTTPClient *http.Client
	// Asset is the crypto asset to price, e.g. "USDT". Defaults to "USDT".
	Asset string
	// Fiat is the fiat currency to price in, e.g. "VES". Defaults to "VES".
	Fiat string
	// TradeType selects the taker side: "BUY" finds advertisements where you
	// buy the asset (advertisers sell it); "SELL" finds advertisements where you
	// sell (advertisers buy). Binance labels the returned ads with the opposite
	// side. Defaults to "BUY".
	TradeType string
	// URL overrides the endpoint. Optional; defaults to [DefaultBinanceP2PURL].
	URL string
	// Rows is the number of advertisements to aggregate (1-100). Defaults to 20.
	Rows int
}

// BinanceP2P fetches the current market price for an asset/fiat pair from the
// Binance P2P public ads endpoint and aggregates the matching advertisements
// into a [Quote]. The endpoint is unofficial and read-only.
func BinanceP2P(ctx context.Context, opts P2POptions) (Quote, error) {
	asset := orDefault(opts.Asset, defaultP2PAsset)
	fiat := orDefault(opts.Fiat, defaultP2PFiat)
	tradeType := orDefault(opts.TradeType, defaultP2PTradeType)
	rows := opts.Rows
	if rows <= 0 {
		rows = defaultP2PRows
	}
	if rows > maxP2PRows {
		rows = maxP2PRows
	}
	client := opts.HTTPClient
	if client == nil {
		client = p2pHTTPClient
	}
	url := orDefault(opts.URL, DefaultBinanceP2PURL)

	out, err := fetchP2PSearch(ctx, client, url, p2pSearchRequest{
		asset:     asset,
		fiat:      fiat,
		tradeType: tradeType,
		rows:      rows,
	})
	if err != nil {
		return Quote{}, err
	}
	if len(out.Data) == 0 {
		if out.Code != "" && out.Code != "000000" {
			return Quote{}, fmt.Errorf("vefx: binance p2p: api code %q: %s", out.Code, out.Message)
		}
		return Quote{}, fmt.Errorf("vefx: binance p2p: %w (no ads for %s/%s)", ErrNoRates, asset, fiat)
	}

	prices := p2pPrices(out.Data)
	if len(prices) == 0 {
		return Quote{}, fmt.Errorf("vefx: binance p2p: %w (no parsable prices)", ErrNoRates)
	}
	sort.Float64s(prices)

	return Quote{
		Base:       asset,
		Quote:      fiat,
		TradeType:  tradeType,
		Median:     median(prices),
		Lowest:     prices[0],
		Highest:    prices[len(prices)-1],
		Ads:        len(prices),
		ObservedAt: time.Now(),
	}, nil
}

// p2pSearchRequest is the body of a Binance P2P advertisement search.
type p2pSearchRequest struct {
	asset     string
	fiat      string
	tradeType string
	rows      int
}

// fetchP2PSearch posts a search request and decodes the response.
func fetchP2PSearch(
	ctx context.Context, client *http.Client, url string, in p2pSearchRequest,
) (p2pSearchResponse, error) {
	payload, err := json.Marshal(map[string]any{
		"asset":         in.asset,
		"fiat":          in.fiat,
		"tradeType":     in.tradeType,
		"page":          1,
		"rows":          in.rows,
		"payTypes":      []string{},
		"publisherType": nil,
	})
	if err != nil {
		return p2pSearchResponse{}, fmt.Errorf("vefx: binance p2p: encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return p2pSearchResponse{}, fmt.Errorf("vefx: binance p2p: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", p2pUserAgent)
	req.Header.Set("Origin", "https://p2p.binance.com")
	req.Header.Set("Referer", "https://p2p.binance.com/")

	resp, err := client.Do(req)
	if err != nil {
		return p2pSearchResponse{}, fmt.Errorf("vefx: binance p2p: fetch: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return p2pSearchResponse{}, fmt.Errorf("vefx: binance p2p: unexpected status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxP2PBody))
	if err != nil {
		return p2pSearchResponse{}, fmt.Errorf("vefx: binance p2p: read body: %w", err)
	}

	var out p2pSearchResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return p2pSearchResponse{}, fmt.Errorf("vefx: binance p2p: decode response: %w", err)
	}
	return out, nil
}

// p2pPrices extracts the positive advertisement prices.
func p2pPrices(ads []p2pAd) []float64 {
	prices := make([]float64, 0, len(ads))
	for _, ad := range ads {
		price, err := strconv.ParseFloat(ad.Adv.Price, 64)
		if err != nil || price <= 0 {
			continue
		}
		prices = append(prices, price)
	}
	return prices
}

// p2pSearchResponse is the subset of the Binance bapi search response that is
// used.
type p2pSearchResponse struct {
	Code    string  `json:"code"`
	Message string  `json:"message"`
	Data    []p2pAd `json:"data"`
	Total   int     `json:"total"`
	Success bool    `json:"success"`
}

type p2pAd struct {
	Adv p2pAdv `json:"adv"`
}

type p2pAdv struct {
	Price     string `json:"price"`
	Asset     string `json:"asset"`
	FiatUnit  string `json:"fiatUnit"`
	TradeType string `json:"tradeType"`
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func median(sorted []float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}
