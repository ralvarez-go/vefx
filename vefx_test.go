package vefx

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// mustReadFixture loads a file from testdata, failing the test if it is absent.
func mustReadFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %q: %v", name, err)
	}
	return b
}

// almostEqual reports whether two floats agree within a small tolerance.
func almostEqual(a, b float64) bool {
	return math.Abs(a-b) <= 1e-6
}

func TestSourceString(t *testing.T) {
	t.Parallel()
	cases := map[Source]string{
		SourceBCV:        "bcv",
		SourceBinanceP2P: "binance_p2p",
		Source(99):       "unknown",
	}
	for s, want := range cases {
		if got := s.String(); got != want {
			t.Errorf("Source(%d).String() = %q, want %q", int(s), got, want)
		}
	}
}

func TestBrecha(t *testing.T) {
	t.Parallel()
	official := Rate{Base: "USD", Quote: "VES", Value: 949.22, Source: SourceBCV}
	market := Rate{Base: "USD", Quote: "VES", Value: 1100, Source: SourceBinanceP2P}

	got, err := Brecha(official, market)
	if err != nil {
		t.Fatalf("Brecha: %v", err)
	}
	want := (1100 - 949.22) / 949.22
	if !almostEqual(got, want) {
		t.Errorf("Brecha = %v, want %v", got, want)
	}
}

func TestBrecha_Mismatch(t *testing.T) {
	t.Parallel()
	official := Rate{Base: "USD", Quote: "VES", Value: 949}
	market := Rate{Base: "EUR", Quote: "VES", Value: 1012}
	if _, err := Brecha(official, market); err == nil {
		t.Fatal("expected error for currency mismatch, got nil")
	}
}

func TestBrecha_NonPositive(t *testing.T) {
	t.Parallel()
	market := Rate{Base: "USD", Quote: "VES", Value: 1100}
	if _, err := Brecha(Rate{Base: "USD", Quote: "VES"}, market); err == nil {
		t.Fatal("expected error for zero official rate, got nil")
	}
	if _, err := Brecha(Rate{Base: "USD", Quote: "VES", Value: 949}, Rate{Base: "USD", Quote: "VES"}); err == nil {
		t.Fatal("expected error for zero market rate, got nil")
	}
}

func TestQuoteRate(t *testing.T) {
	t.Parallel()
	q := Quote{
		Base:       "USDT",
		Quote:      "VES",
		Median:     1100,
		ObservedAt: time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC),
	}
	r := q.Rate()
	if r.Base != "USDT" || r.Quote != "VES" || r.Value != 1100 {
		t.Errorf("Rate() = %+v", r)
	}
	if r.Source != SourceBinanceP2P {
		t.Errorf("Rate().Source = %v, want SourceBinanceP2P", r.Source)
	}
	if !r.ObservedAt.Equal(q.ObservedAt) {
		t.Errorf("Rate().ObservedAt = %v, want %v", r.ObservedAt, q.ObservedAt)
	}
}
