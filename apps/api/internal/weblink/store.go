package weblink

import (
	"net/url"
	"strings"
)

var shortLinkStores = map[string]string{
	"a.co":    "Amazon",
	"amzn.to": "Amazon",
}

var storeNames = map[string]string{
	"babylist.com":        "Babylist",
	"barnesandnoble.com":  "Barnes & Noble",
	"bestbuy.com":         "Best Buy",
	"bookshop.org":        "Bookshop.org",
	"carters.com":         "Carter's",
	"costco.com":          "Costco",
	"crateandbarrel.com":  "Crate & Barrel",
	"crateandkids.com":    "Crate & Kids",
	"ebay.com":            "eBay",
	"etsy.com":            "Etsy",
	"gap.com":             "Gap",
	"hm.com":              "H&M",
	"ikea.com":            "IKEA",
	"kohls.com":           "Kohl's",
	"lego.com":            "LEGO",
	"macys.com":           "Macy's",
	"nordstrom.com":       "Nordstrom",
	"oldnavy.gap.com":     "Old Navy",
	"potterybarnkids.com": "Pottery Barn Kids",
	"target.com":          "Target",
	"walmart.com":         "Walmart",
	"wayfair.com":         "Wayfair",
	"zara.com":            "Zara",
}

func Store(link, siteName string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	host := host(u)
	if name, ok := shortLinkStores[host]; ok {
		return name
	}
	if isAmazon(host) {
		return "Amazon"
	}
	labels := strings.Split(host, ".")
	for i := range len(labels) - 1 {
		if name, ok := storeNames[strings.Join(labels[i:], ".")]; ok {
			return name
		}
	}
	if siteName = strings.TrimSpace(siteName); siteName != "" {
		return siteName
	}
	return withoutDomainEnding(labels)
}

var secondLevelEndings = map[string]bool{"co": true, "com": true, "net": true, "org": true, "ac": true, "gov": true}

func withoutDomainEnding(labels []string) string {
	if len(labels) < 2 {
		return strings.Join(labels, ".")
	}
	name := labels[:len(labels)-1]
	if len(name) > 1 && len(labels[len(labels)-1]) == 2 && secondLevelEndings[name[len(name)-1]] {
		name = name[:len(name)-1]
	}
	return strings.Join(name, ".")
}
