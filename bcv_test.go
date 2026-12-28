package vefx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestParseBCV_Fixture(t *testing.T) {
	t.Parallel()
	body := mustReadFixture(t, "bcv_home.html")

	rates, err := parseBCV(body, time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("parseBCV: %v", err)
	}
	if len(rates) != 5 {
		t.Fatalf("got %d rates, want 5", len(rates))
	}

	byBase := make(map[string]Rate, len(rates))
	for _, r := range rates {
		byBase[r.Base] = r
	}

	cases := []struct {
		base string
		want float64
	}{
		{"USD", 949.2226},
		{"EUR", 1012.83000642},
		{"CNY", 141.61160674},
		{"TRY", 18.43604242},
		{"RUB", 11.45792463},
	}
	for _, c := range cases {
		r, ok := byBase[c.base]
		if !ok {
			t.Errorf("missing rate for %s", c.base)
			continue
		}
		if !almostEqual(r.Value, c.want) {
			t.Errorf("%s = %v, want %v", c.base, r.Value, c.want)
		}
		if r.Quote != "VES" {
			t.Errorf("%s quote = %q, want VES", c.base, r.Quote)
		}
		if r.Source != SourceBCV {
			t.Errorf("%s source = %v, want SourceBCV", c.base, r.Source)
		}
	}

	// Publication date from the dc:date span: 2026-12-28T00:00:00-04:00, which
	// is 2026-12-28T04:00:00Z.
	want := time.Date(2026, 12, 28, 4, 0, 0, 0, time.UTC)
	if !rates[0].ObservedAt.Equal(want) {
		t.Errorf("ObservedAt = %v, want %v", rates[0].ObservedAt, want)
	}
}

func TestParseBCV_NoBoxes(t *testing.T) {
	t.Parallel()
	if _, err := parseBCV([]byte("<html><body>nothing here</body></html>"), time.Now()); err == nil {
		t.Fatal("expected error for page without currency boxes, got nil")
	}
}

func TestParseBCVNumber(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want float64
	}{
		{"949,22260000", 949.2226},
		{"1.012,83000642", 1012.83000642},
		{"18,43604242", 18.43604242},
		{" 11,45792463 ", 11.45792463},
		{"500", 500},
		{"1.012", 1012},
	}
	for _, c := range cases {
		got, err := parseBCVNumber(c.in)
		if err != nil {
			t.Errorf("parseBCVNumber(%q): %v", c.in, err)
			continue
		}
		if !almostEqual(got, c.want) {
			t.Errorf("parseBCVNumber(%q) = %v, want %v", c.in, got, c.want)
		}
	}
	if _, err := parseBCVNumber(""); err == nil {
		t.Error("expected error for empty number, got nil")
	}
}

func TestBCVWithClient_ServesFixture(t *testing.T) {
	t.Parallel()
	body := mustReadFixture(t, "bcv_home.html")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	rates, err := BCVWithClient(context.Background(), srv.Client(), srv.URL)
	if err != nil {
		t.Fatalf("BCVWithClient: %v", err)
	}
	if len(rates) != 5 {
		t.Fatalf("got %d rates, want 5", len(rates))
	}
}

func TestBCVWithClient_BadStatus(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	if _, err := BCVWithClient(context.Background(), srv.Client(), srv.URL); err == nil {
		t.Fatal("expected error for 500 response, got nil")
	}
}
