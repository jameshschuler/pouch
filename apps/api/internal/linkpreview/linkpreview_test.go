package linkpreview

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

var page = &url.URL{Scheme: "https", Host: "shop.example.com", Path: "/toys/rings"}

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		html string
		want Preview
	}{
		{
			"open graph tags",
			`<html><head><title>Rings | Shop</title>
			<meta property="og:title" content="Wooden stacking rings">
			<meta property="og:description" content="Seven rings in &amp; out.">
			<meta property="og:image" content="https://cdn.example.com/rings.jpg"></head><body></body></html>`,
			Preview{Title: "Wooden stacking rings", Description: "Seven rings in & out.", ImageURL: "https://cdn.example.com/rings.jpg"},
		},
		{
			"falls back to title and description",
			`<head><title>
				Wooden   rings
			</title><meta name="Description" content="Plain description"></head>`,
			Preview{Title: "Wooden rings", Description: "Plain description"},
		},
		{
			"twitter tags",
			`<head><meta name="twitter:title" content="Rings"><meta name="twitter:image" content="/img/rings.png"></head>`,
			Preview{Title: "Rings", ImageURL: "https://shop.example.com/img/rings.png"},
		},
		{
			"first tag wins",
			`<head><meta property="og:title" content="First"><meta property="og:title" content="Second"></head>`,
			Preview{Title: "First"},
		},
		{
			"drops a non-web image",
			`<head><meta property="og:image" content="javascript:alert(1)"></head>`,
			Preview{},
		},
		{
			"ignores tags in the body",
			`<head></head><body><meta property="og:title" content="Late"></body>`,
			Preview{},
		},
		{
			"drops an image link browsers can't open",
			`<head><meta property="og:image" content="https://cdn.example.com:99999/rings.jpg"></head>`,
			Preview{},
		},
		{"empty page", ``, Preview{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parse(strings.NewReader(tt.html), page); got != tt.want {
				t.Errorf("parse() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseShortensLongText(t *testing.T) {
	got := parse(strings.NewReader(`<title>`+strings.Repeat("a", 600)+`</title>`), page)

	if n := len([]rune(got.Title)); n != maxTitleRunes || !strings.HasSuffix(got.Title, "…") {
		t.Errorf("title has %d runes ending %q, want %d ending with …", n, got.Title[len(got.Title)-3:], maxTitleRunes)
	}
}

func TestBlockPrivate(t *testing.T) {
	tests := []struct {
		address string
		blocked bool
	}{
		{"127.0.0.1:80", true},
		{"10.1.2.3:443", true},
		{"172.16.0.1:443", true},
		{"192.168.1.10:80", true},
		{"169.254.169.254:80", true},
		{"100.64.0.1:80", true},
		{"0.0.0.0:80", true},
		{"[::1]:443", true},
		{"[fe80::1]:443", true},
		{"[fd00::1]:443", true},
		{"[::ffff:127.0.0.1]:80", true},
		{"93.184.216.34:443", false},
		{"[2606:4700::1111]:443", false},
	}

	for _, tt := range tests {
		t.Run(tt.address, func(t *testing.T) {
			err := blockPrivate("tcp", tt.address, nil)
			if blocked := errors.Is(err, ErrBlockedAddress); blocked != tt.blocked {
				t.Errorf("blocked = %v, want %v (err %v)", blocked, tt.blocked, err)
			}
		})
	}
}

func TestPreviewRefusesPrivateAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<title>Internal</title>`))
	}))
	t.Cleanup(srv.Close)

	_, err := New().Preview(context.Background(), srv.URL)

	if !errors.Is(err, ErrBlockedAddress) {
		t.Errorf("err = %v, want ErrBlockedAddress", err)
	}
}

func TestPreview(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rings", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != userAgent {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<head><meta property="og:title" content="Rings"><meta property="og:image" content="/rings.jpg"></head>`))
	})
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/rings", http.StatusFound)
	})
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/loop", http.StatusFound)
	})
	mux.HandleFunc("/json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	fetcher := newFetcher(http.DefaultTransport)

	t.Run("reads the page after redirects", func(t *testing.T) {
		got, err := fetcher.Preview(context.Background(), srv.URL+"/moved")
		if err != nil {
			t.Fatal(err)
		}
		want := Preview{Title: "Rings", ImageURL: srv.URL + "/rings.jpg"}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	mux.HandleFunc("/latin1", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=windows-1252")
		_, _ = w.Write([]byte("<title>Caf\xe9 cr\xe8me</title>"))
	})

	t.Run("decodes the page's character set", func(t *testing.T) {
		got, err := fetcher.Preview(context.Background(), srv.URL+"/latin1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Title != "Café crème" {
			t.Errorf("title = %q, want Café crème", got.Title)
		}
	})

	for _, path := range []string{"/missing", "/loop", "/json"} {
		t.Run("fails for "+path, func(t *testing.T) {
			if _, err := fetcher.Preview(context.Background(), srv.URL+path); err == nil {
				t.Error("err = nil, want an error")
			}
		})
	}
}
