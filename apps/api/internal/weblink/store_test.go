package weblink

import "testing"

func TestStore(t *testing.T) {
	tests := []struct {
		link string
		want string
	}{
		{"https://www.amazon.com/dp/B07FZ8S74R", "Amazon"},
		{"https://www.amazon.de/dp/B07FZ8S74R", "Amazon"},
		{"https://m.amazon.com/dp/B07FZ8S74R", "Amazon"},
		{"https://amzn.to/3xYzAbc", "Amazon"},
		{"https://a.co/d/9kLmNop", "Amazon"},
		{"https://oldnavy.gap.com/browse/product.do?pid=123", "Old Navy"},
		{"https://www.gap.com/browse/product.do?pid=456", "Gap"},
		{"https://shop.lego.com/en-us/product/duplo-train", "LEGO"},
		{"https://WWW.Target.com/p/rings/-/A-123", "Target"},
		{"https://raskolapparel.com/products/dump-cover", "raskolapparel.com"},
		{"http://shop.example.co.uk/toys", "shop.example.co.uk"},
		{"https://notamazon.com/deals", "notamazon.com"},
		{"https://amazon.example.com/dp/B08KY2WFGP", "amazon.example.com"},
		{"https://links.a.co/rings", "links.a.co"},
		{"https://www.target.com./p/rings/-/A-123", "Target"},
		{"https://www.amazon.com./dp/B08KY2WFGP", "Amazon"},
	}

	for _, tt := range tests {
		t.Run(tt.link, func(t *testing.T) {
			if got := Store(tt.link); got != tt.want {
				t.Errorf("Store(%q) = %q, want %q", tt.link, got, tt.want)
			}
		})
	}
}
