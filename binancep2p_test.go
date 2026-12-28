package vefx

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBinanceP2P_Fixture(t *testing.T) {
	t.Parallel()
	body := mustReadFixture(t, "binancep2p_search.json")

	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	q, err := BinanceP2P(context.Background(), P2POptions{URL: srv.URL})
	if err != nil {
		t.Fatalf("BinanceP2P: %v", err)
	}

	// The request should default to USDT/VES on the "buy" side.
	if gotBody["asset"] != "USDT" || gotBody["fiat"] != "VES" || gotBody["tradeType"] != "BUY" {
		t.Errorf("request payload = %v, want USDT/VES/BUY defaults", gotBody)
	}

	// Fixture: three SELL ads priced 1099.000 / 1099.700 / 1099.989.
	if q.Ads != 3 {
		t.Errorf("Ads = %d, want 3", q.Ads)
	}
	if !almostEqual(q.Median, 1099.7) {
		t.Errorf("Median = %v, want 1099.7", q.Median)
	}
	if !almostEqual(q.Lowest, 1099.0) {
		t.Errorf("Lowest = %v, want 1099.0", q.Lowest)
	}
	if !almostEqual(q.Highest, 1099.989) {
		t.Errorf("Highest = %v, want 1099.989", q.Highest)
	}
	if q.Base != "USDT" || q.Quote != "VES" {
		t.Errorf("pair = %s/%s, want USDT/VES", q.Base, q.Quote)
	}
	if q.ObservedAt.IsZero() {
		t.Error("ObservedAt is zero")
	}
}

func TestBinanceP2P_NoAds(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"code":"000000","success":true,"total":0,"data":[]}`))
	}))
	t.Cleanup(srv.Close)

	if _, err := BinanceP2P(context.Background(), P2POptions{URL: srv.URL}); err == nil {
		t.Fatal("expected error for empty ad list, got nil")
	}
}

func TestMedian(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   []float64
		want float64
	}{
		{[]float64{}, 0},
		{[]float64{5}, 5},
		{[]float64{1, 2}, 1.5},
		{[]float64{1, 2, 3}, 2},
		{[]float64{1, 2, 3, 4}, 2.5},
	}
	for _, c := range cases {
		if got := median(c.in); got != c.want {
			t.Errorf("median(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
