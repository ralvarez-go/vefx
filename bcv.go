package vefx

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultBCVURL is the BCV homepage that publishes the official reference
// rates.
const DefaultBCVURL = "https://www.bcv.org.ve/"

// bcvUserAgent identifies this library to the BCV site.
const bcvUserAgent = "Mozilla/5.0 (compatible; vefx/0.1; +https://github.com/ralvarez-go/vefx)"

// maxBCVBody limits how much of the BCV response is read.
const maxBCVBody = 4 << 20 // 4 MiB

// bcvIntermediatePEM is the Sectigo Public Server Authentication CA OV R36
// intermediate certificate. www.bcv.org.ve terminates TLS with an incomplete
// chain: its leaf is issued by R36, but the server transmits an unrelated
// intermediate, so strict clients (Go, curl, Python) cannot build a chain to a
// trusted root and fail with "certificate signed by unknown authority".
// Bundling R36 lets verification succeed. If BCV rotates to a different CA this
// bundle must be refreshed, or [BCVWithClient] used with a custom trust pool.
//
//go:embed bcv_intermediate.pem
var bcvIntermediatePEM []byte

// bcvCurrency maps each BCV currency box id on the homepage to an ISO 4217
// code. The box ids (div#dolar, div#euro, ...) are stable page anchors.
var bcvCurrency = []struct{ id, iso string }{
	{"dolar", "USD"},
	{"euro", "EUR"},
	{"yuan", "CNY"},
	{"lira", "TRY"},
	{"rublo", "RUB"},
}

// bcvClient is the default HTTP client for BCV, carrying the bundled
// intermediate. It is a package variable so [BCVWithClient] can substitute it.
var bcvClient = newBCVClient()

func newBCVClient() *http.Client {
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	// Best effort: if the embedded intermediate fails to parse, the system pool
	// is still usable (just without the BCV workaround).
	pool.AppendCertsFromPEM(bcvIntermediatePEM)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: pool}
	return &http.Client{Transport: transport, Timeout: 30 * time.Second}
}

// BCV fetches the official reference rates published by the Banco Central de
// Venezuela from [DefaultBCVURL]. It returns one [Rate] per currency the site
// currently publishes (USD, EUR, CNY, TRY, RUB), each denominated in VES, with
// ObservedAt set to the publication date shown on the page.
func BCV(ctx context.Context) ([]Rate, error) {
	return BCVWithClient(ctx, bcvClient, DefaultBCVURL)
}

// BCVWithClient fetches the official rates using the given HTTP client and URL.
// It is the seam for testing and for callers that need a custom transport (for
// example a different trust pool). A nil client falls back to the package
// default.
func BCVWithClient(ctx context.Context, client *http.Client, url string) ([]Rate, error) {
	if client == nil {
		client = bcvClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("vefx: bcv: build request: %w", err)
	}
	req.Header.Set("User-Agent", bcvUserAgent)
	req.Header.Set("Accept", "text/html")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("vefx: bcv: fetch: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("vefx: bcv: unexpected status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBCVBody))
	if err != nil {
		return nil, fmt.Errorf("vefx: bcv: read body: %w", err)
	}
	return parseBCV(body, time.Now())
}

// parseBCV extracts the official rates from the BCV homepage HTML. now is used
// as the observation time when the page exposes no publication date.
func parseBCV(body []byte, now time.Time) ([]Rate, error) {
	html := string(body)
	observedAt := parseBCVDate(html)
	if observedAt.IsZero() {
		observedAt = now
	}

	rates := make([]Rate, 0, len(bcvCurrency))
	for _, c := range bcvCurrency {
		value, ok := extractBCVValue(html, c.id)
		if !ok {
			continue
		}
		rates = append(rates, Rate{
			Base:       c.iso,
			Quote:      "VES",
			Value:      value,
			Source:     SourceBCV,
			ObservedAt: observedAt,
		})
	}
	if len(rates) == 0 {
		return nil, fmt.Errorf("vefx: bcv: %w (no currency boxes found; page layout may have changed)", ErrNoRates)
	}
	return rates, nil
}

// extractBCVValue returns the numeric rate inside the BCV currency box with the
// given id (e.g. "dolar"). It reads the first <strong class="strong-tb"> value
// that appears after the box's opening tag.
func extractBCVValue(html, id string) (float64, bool) {
	marker := `id="` + id + `"`
	i := strings.Index(html, marker)
	if i < 0 {
		return 0, false
	}
	rest := html[i:]

	const open = `strong-tb">`
	j := strings.Index(rest, open)
	if j < 0 {
		return 0, false
	}
	rest = rest[j+len(open):]
	end := strings.IndexByte(rest, '<')
	if end < 0 {
		return 0, false
	}

	value, err := parseBCVNumber(strings.TrimSpace(rest[:end]))
	if err != nil {
		return 0, false
	}
	return value, true
}

// parseBCVDate reads the publication date from the "Fecha Valor" dc:date span.
// The span carries an ISO 8601 timestamp in its content attribute.
func parseBCVDate(html string) time.Time {
	const anchor = "Fecha Valor"
	i := strings.Index(html, anchor)
	if i < 0 {
		return time.Time{}
	}
	rest := html[i:]

	const content = `content="`
	j := strings.Index(rest, content)
	if j < 0 {
		return time.Time{}
	}
	rest = rest[j+len(content):]
	end := strings.IndexByte(rest, '"')
	if end < 0 {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, rest[:end])
	if err != nil {
		return time.Time{}
	}
	return t
}

// parseBCVNumber parses a BCV decimal. The site uses Spanish number formatting:
// "." groups thousands and "," is the decimal separator (e.g. "1.012,83" is
// 1012.83). A lone "," is treated as the decimal point; a value without one is
// treated as using "." only as a thousands separator.
func parseBCVNumber(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty number")
	}
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	} else {
		s = strings.ReplaceAll(s, ".", "")
	}
	return strconv.ParseFloat(s, 64)
}
