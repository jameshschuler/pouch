package weblink

import "testing"

func TestStore(t *testing.T) {
	tests := []struct {
		link     string
		siteName string
		want     string
	}{
		{"https://www.amazon.com/dp/B07FZ8S74R", "", "Amazon"},
		{"https://www.amazon.de/dp/B07FZ8S74R", "", "Amazon"},
		{"https://m.amazon.com/dp/B07FZ8S74R", "", "Amazon"},
		{"https://amzn.to/3xYzAbc", "", "Amazon"},
		{"https://a.co/d/9kLmNop", "", "Amazon"},
		{"https://oldnavy.gap.com/browse/product.do?pid=123", "", "Old Navy"},
		{"https://www.gap.com/browse/product.do?pid=456", "", "Gap"},
		{"https://shop.lego.com/en-us/product/duplo-train", "", "LEGO"},
		{"https://WWW.Target.com/p/rings/-/A-123", "", "Target"},
		{"https://raskolapparel.com/products/dump-cover", "", "raskolapparel"},
		{"http://shop.example.co.uk/toys", "", "shop.example"},
		{"https://notamazon.com/deals", "", "notamazon"},
		{"https://amazon.example.com/dp/B08KY2WFGP", "", "amazon.example"},
		{"https://links.a.co/rings", "", "links.a"},
		{"https://kinderplanetcompany.com/products/bib", "Kinder Planet Company", "Kinder Planet Company"},
		{"https://kinderplanetcompany.com/products/bib", "  ", "kinderplanetcompany"},
		{"https://www.amazon.com/dp/B07FZ8S74R", "Amazon.com", "Amazon"},
		{"https://www.lovevery.com.au/products/play-gym", "", "lovevery"},
		{"https://shop.example.io/rings", "", "shop.example"},
		{"http://localhost:8080/toys", "", "localhost"},
		{"https://www.target.com./p/rings/-/A-123", "", "Target"},
		{"https://www.amazon.com./dp/B08KY2WFGP", "", "Amazon"},
	}

	for _, tt := range tests {
		t.Run(tt.link+" "+tt.siteName, func(t *testing.T) {
			if got := Store(tt.link, tt.siteName); got != tt.want {
				t.Errorf("Store(%q, %q) = %q, want %q", tt.link, tt.siteName, got, tt.want)
			}
		})
	}
}
