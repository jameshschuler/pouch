package linkpreview

import (
	"bytes"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func TestParse(t *testing.T) {
	tests := []struct {
		file string
		page string
		want Preview
	}{
		{
			"shopify.html",
			"https://kinderplanetcompany.com/products/wash-your-little-paws-cat-print",
			Preview{
				Title:    "Wash Your Little Paws Cat Print Bib",
				ImageURL: "https://kinderplanetcompany.com/cdn/shop/files/bib.jpg?v=1700000000&width=1920",
				SiteName: "Kinder Planet Company",
				Price:    &Price{Cents: 1800, Currency: "USD"},
			},
		},
		{
			"jsonld-graph.html",
			"https://littleoaktoys.example/products/rings",
			Preview{
				Title:    "Wooden Stacking Rings",
				ImageURL: "https://littleoaktoys.example/images/stacking-rings.jpg",
				Price:    &Price{Cents: 124950, Currency: "CAD"},
			},
		},
		{
			"opengraph-only.html",
			"https://www.example-store.com/excavator",
			Preview{
				Title:    "Excavator Functional Construction Vehicle",
				ImageURL: "https://images.example-store.com/excavator.png",
				Price:    &Price{Cents: 3999, Currency: "USD"},
			},
		},
		{
			"bare.html",
			"https://silks.example/rainbow",
			Preview{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			page, err := os.ReadFile("testdata/" + tt.file)
			if err != nil {
				t.Fatal(err)
			}

			got, err := Parse(mustURL(t, tt.page), bytes.NewReader(page))
			if err != nil {
				t.Fatal(err)
			}
			assertPreview(t, got, tt.want)
		})
	}
}

func TestParseEdges(t *testing.T) {
	page := "https://shop.example/item"
	tests := []struct {
		name string
		html string
		want Preview
	}{
		{"page title is not a product name", `<title>Amazon.com: Rings : Toys &amp; Games</title>`, Preview{}},
		{"insecure product image falls back to the next one", `<meta property="og:image:secure_url" content="https://cdn.example/rings.jpg"><script type="application/ld+json">{"@type":"Product","name":"Rings","image":"http://cdn.example/rings.jpg"}</script>`, Preview{Title: "Rings", ImageURL: "https://cdn.example/rings.jpg"}},
		{"insecure image is dropped", `<meta property="og:title" content="Rings"><meta property="og:image" content="http://cdn.example/rings.jpg">`, Preview{Title: "Rings"}},
		{"bad currency gives no price", `<meta property="og:title" content="Rings"><meta property="og:price:amount" content="12"><meta property="og:price:currency" content="dollars">`, Preview{Title: "Rings"}},
		{"negative price gives no price", `<meta property="og:title" content="Rings"><meta property="og:price:amount" content="-5"><meta property="og:price:currency" content="USD">`, Preview{Title: "Rings"}},
		{"price over the limit gives no price", `<meta property="og:title" content="Rings"><meta property="og:price:amount" content="2500000"><meta property="og:price:currency" content="USD">`, Preview{Title: "Rings"}},
		{"long site name is clipped", `<meta property="og:site_name" content="` + strings.Repeat("a", 300) + `">`, Preview{SiteName: strings.Repeat("a", 99) + "…"}},
		{"long image link is dropped", `<meta property="og:image" content="https://cdn.example/` + strings.Repeat("a", 3000) + `.jpg">`, Preview{}},
		{"first tag wins", `<meta property="og:title" content="First"><meta property="og:title" content="Second">`, Preview{Title: "First"}},
		{"empty page", ``, Preview{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(mustURL(t, page), strings.NewReader(tt.html))
			if err != nil {
				t.Fatal(err)
			}
			assertPreview(t, got, tt.want)
		})
	}
}

func TestDecimalAmount(t *testing.T) {
	tests := []struct {
		amount string
		want   string
	}{
		{"18.00", "18.00"},
		{"1,299.00", "1299.00"},
		{"1,299", "1299"},
		{"1,234,567", "1234567"},
		{"19,99", "19.99"},
		{"12,5", "12.5"},
		{"1.299,00", "1299.00"},
		{" 24 ", "24"},
	}
	for _, tt := range tests {
		if got := decimalAmount(tt.amount); got != tt.want {
			t.Errorf("decimalAmount(%q) = %q, want %q", tt.amount, got, tt.want)
		}
	}
}

func TestParseTidiesLongTitles(t *testing.T) {
	body := `<meta property="og:title" content="` + strings.Repeat("Soft  organic\n bib ", 60) + `">`

	got, err := Parse(mustURL(t, "https://shop.example/item"), strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(got.Title)); n != db.MaxItemTitleLength || !strings.HasSuffix(got.Title, "…") || strings.Contains(got.Title, "  ") {
		t.Errorf("title has %d runes, want %d with single spaces, ending in …", n, db.MaxItemTitleLength)
	}
}

func assertPreview(t *testing.T, got, want Preview) {
	t.Helper()
	gotPrice, wantPrice := got.Price, want.Price
	got.Price, want.Price = nil, nil
	if got != want {
		t.Errorf("preview = %+v, want %+v", got, want)
	}
	if (gotPrice == nil) != (wantPrice == nil) || (gotPrice != nil && *gotPrice != *wantPrice) {
		t.Errorf("price = %+v, want %+v", gotPrice, wantPrice)
	}
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
