package weblink

import (
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	tests := []struct {
		raw    string
		want   string
		wantOK bool
	}{
		{"https://example.com/rings", "https://example.com/rings", true},
		{"HTTPS://Example.com/Rings", "https://Example.com/Rings", true},
		{"http://localhost:8080/toys", "http://localhost:8080/toys", true},
		{"http://example.com:99999/toys", "", false},
		{"http://example.com:0/toys", "", false},
		{"https://", "", false},
		{"javascript:alert(1)", "", false},
		{"ftp://example.com/file", "", false},
		{"example.com/rings", "", false},
		{"https://example.com/" + strings.Repeat("a", 2000), "", false},
		{
			"https://www.amazon.com/Logitech-Lightweight-Wireless-Gaming-Headset/dp/B08KY2WFGP/ref=pd_sbs_d_sccl_2_4/131-0902444-8051408?pd_rd_w=4MURz&content-id=amzn1.sym.0cb10f30&pf_rd_r=S9VXMW37M990FT5YM8ZK&psc=1",
			"https://www.amazon.com/dp/B08KY2WFGP", true,
		},
		{"https://www.amazon.co.uk/gp/product/0241003008?tag=someone-21#reviews", "https://www.amazon.co.uk/dp/0241003008", true},
		{"https://amazon.de/dp/B07FZ8S74R", "https://amazon.de/dp/B07FZ8S74R", true},
		{"https://www.amazon.com/s?k=stacking+rings&utm_source=x", "https://www.amazon.com/s?k=stacking+rings", true},
		{"https://amazon.example.com/dp/B08KY2WFGP?color=red", "https://amazon.example.com/dp/B08KY2WFGP?color=red", true},
		{"https://notamazon.com/dp/B08KY2WFGP?color=red", "https://notamazon.com/dp/B08KY2WFGP?color=red", true},
		{
			"https://oldnavy.gap.com/browse/product.do?pid=123&utm_source=ig&UTM_Medium=social&fbclid=abc&vid=1#size",
			"https://oldnavy.gap.com/browse/product.do?pid=123&vid=1#size", true,
		},
		{"https://shop.example.com/rings?gclid=1&srsltid=2", "https://shop.example.com/rings", true},
		{"https://shop.example.com/rings?variant=4&", "https://shop.example.com/rings?variant=4", true},
		{"https://shop.example.com/rings?reference=7", "https://shop.example.com/rings?reference=7", true},
		{"https://shop.example.com/rings?ref=gift-registry", "https://shop.example.com/rings?ref=gift-registry", true},
		{"https://www.amazon.com/dp/b08ky2wfgp/ref=xyz?pd_rd_w=1", "https://www.amazon.com/dp/B08KY2WFGP", true},
		{"https://m.amazon.com/dp/B08KY2WFGP/ref=xyz?pd_rd_w=1", "https://m.amazon.com/dp/B08KY2WFGP", true},
		{"https://smile.amazon.com/gp/product/B08KY2WFGP", "https://smile.amazon.com/dp/B08KY2WFGP", true},
		{"https://www.amazon.com./Foo/dp/B08KY2WFGP?pd_rd_w=1", "https://www.amazon.com./dp/B08KY2WFGP", true},
	}

	for _, tt := range tests {
		t.Run(tt.raw[:min(len(tt.raw), 40)], func(t *testing.T) {
			got, ok := Clean(tt.raw)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Clean(%q) = %q, %v, want %q, %v", tt.raw, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
