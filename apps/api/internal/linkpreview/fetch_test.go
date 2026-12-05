package linkpreview

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testFetcher(srv *httptest.Server) *Fetcher {
	allowed := srv.Listener.Addr().String()
	return newFetcher("hello@pouch.example", func(address string) error {
		if address == allowed {
			return nil
		}
		return checkPublicAddress(address)
	})
}

func TestFetchReadsTheProductPage(t *testing.T) {
	var userAgent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userAgent = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, `<meta property="og:title" content="Wooden stacking rings"><meta property="og:image" content="https://cdn.example/rings.jpg">`)
	}))
	defer srv.Close()

	got, err := testFetcher(srv).Fetch(context.Background(), srv.URL+"/products/rings")

	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Wooden stacking rings" || got.ImageURL != "https://cdn.example/rings.jpg" {
		t.Errorf("preview = %+v", got)
	}
	if userAgent != "Pouch link preview (hello@pouch.example)" {
		t.Errorf("User-Agent = %q", userAgent)
	}
}

func TestUserAgent(t *testing.T) {
	if got := userAgent(""); got != "Pouch link preview" {
		t.Errorf("userAgent(\"\") = %q", got)
	}
	if got := userAgent("hello@pouch.example"); got != "Pouch link preview (hello@pouch.example)" {
		t.Errorf("userAgent(email) = %q", got)
	}
}

func TestFetchStoreErrors(t *testing.T) {
	tests := []struct {
		name           string
		status         int
		retryAfter     string
		wantRetryAfter time.Duration
	}{
		{"rate limited", http.StatusTooManyRequests, "120", 2 * time.Minute},
		{"rate limited without a wait", http.StatusTooManyRequests, "", 0},
		{"not found", http.StatusNotFound, "", 0},
		{"server error", http.StatusBadGateway, "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.retryAfter != "" {
					w.Header().Set("Retry-After", tt.retryAfter)
				}
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()

			_, err := testFetcher(srv).Fetch(context.Background(), srv.URL)

			var statusErr *StatusError
			if !errors.As(err, &statusErr) || statusErr.Code != tt.status || statusErr.RetryAfter != tt.wantRetryAfter {
				t.Errorf("err = %v, want status %d with retry after %s", err, tt.status, tt.wantRetryAfter)
			}
		})
	}
}

func TestFetchRefusesPagesThatAreNotHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = fmt.Fprint(w, "%PDF-1.7")
	}))
	defer srv.Close()

	_, err := testFetcher(srv).Fetch(context.Background(), srv.URL)

	if !errors.Is(err, ErrNotWebPage) {
		t.Errorf("err = %v, want %v", err, ErrNotWebPage)
	}
}

func TestFetchBlocksPrivateAddresses(t *testing.T) {
	tests := []struct {
		name     string
		redirect string
	}{
		{"redirect to the cloud metadata address", "http://169.254.169.254/latest/meta-data/"},
		{"redirect to a private network", "http://10.0.0.5/admin"},
		{"redirect to localhost on another port", "http://127.0.0.1:6543/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.RedirectHandler(tt.redirect, http.StatusFound))
			defer srv.Close()

			_, err := testFetcher(srv).Fetch(context.Background(), srv.URL)

			if !errors.Is(err, ErrBlockedAddress) {
				t.Errorf("err = %v, want %v", err, ErrBlockedAddress)
			}
		})
	}
}

func TestFetchBlocksLocalhostByDefault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("the fetcher reached a local server")
	}))
	defer srv.Close()

	_, err := NewFetcher("hello@pouch.example").Fetch(context.Background(), srv.URL)

	if !errors.Is(err, ErrBlockedAddress) {
		t.Errorf("err = %v, want %v", err, ErrBlockedAddress)
	}
}

func TestFetchStopsAfterFiveRedirects(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+r.URL.Path+"x", http.StatusFound)
	}))
	defer srv.Close()

	_, err := testFetcher(srv).Fetch(context.Background(), srv.URL+"/")

	if err == nil || !strings.Contains(err.Error(), "too many redirects") {
		t.Errorf("err = %v, want too many redirects", err)
	}
}

func TestFetchGivesUpWhenTheContextEnds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := testFetcher(srv).Fetch(ctx, srv.URL)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want %v", err, context.DeadlineExceeded)
	}
}

func TestCheckPublicAddress(t *testing.T) {
	tests := []struct {
		address string
		allowed bool
	}{
		{"93.184.216.34:443", true},
		{"93.184.216.34:80", true},
		{"[2606:2800:220:1:248:1893:25c8:1946]:443", true},
		{"93.184.216.34:8080", false},
		{"127.0.0.1:443", false},
		{"10.1.2.3:443", false},
		{"172.16.0.1:443", false},
		{"192.168.1.1:80", false},
		{"169.254.169.254:80", false},
		{"100.64.0.1:443", false},
		{"0.0.0.0:443", false},
		{"0.1.2.3:443", false},
		{"224.0.0.1:443", false},
		{"[::1]:443", false},
		{"[fc00::1]:443", false},
		{"[fe80::1]:443", false},
		{"[::ffff:127.0.0.1]:443", false},
		{"[64:ff9b::a00:1]:443", false},
		{"not an address", false},
	}

	for _, tt := range tests {
		t.Run(tt.address, func(t *testing.T) {
			err := checkPublicAddress(tt.address)
			if (err == nil) != tt.allowed {
				t.Errorf("checkPublicAddress(%q) = %v, want allowed %v", tt.address, err, tt.allowed)
			}
		})
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		header string
		want   time.Duration
	}{
		{"30", 30 * time.Second},
		{"Thu, 03 Dec 2026 12:05:00 GMT", 5 * time.Minute},
		{"Thu, 03 Dec 2026 11:00:00 GMT", 0},
		{"-5", 0},
		{"soon", 0},
		{"", 0},
	}

	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			if got := retryAfter(tt.header, now); got != tt.want {
				t.Errorf("retryAfter(%q) = %s, want %s", tt.header, got, tt.want)
			}
		})
	}
}
