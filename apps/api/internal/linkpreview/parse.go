package linkpreview

import (
	"encoding/json"
	"io"
	"math"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	maxSiteNameLength = 100
	maxImageURLLength = 2048
)

type Price struct {
	Cents    int64
	Currency string
}

type Preview struct {
	Title    string
	ImageURL string
	SiteName string
	Price    *Price
}

func Parse(page *url.URL, body io.Reader) (Preview, error) {
	doc, err := html.Parse(body)
	if err != nil {
		return Preview{}, err
	}
	var meta pageMeta
	meta.read(doc)

	product := meta.product()
	preview := Preview{
		Title:    clip(firstOf(product.Name, meta.tags["og:title"], meta.tags["twitter:title"]), db.MaxItemTitleLength),
		ImageURL: firstSecureURL(page, product.image(), meta.tags["og:image:secure_url"], meta.tags["og:image"], meta.tags["twitter:image"]),
		SiteName: clip(meta.tags["og:site_name"], maxSiteNameLength),
		Price:    product.price(),
	}
	if preview.Price == nil {
		preview.Price = newPrice(
			firstOf(meta.tags["product:price:amount"], meta.tags["og:price:amount"]),
			firstOf(meta.tags["product:price:currency"], meta.tags["og:price:currency"]),
		)
	}
	return preview, nil
}

type pageMeta struct {
	tags   map[string]string
	jsonLD []string
}

func (m *pageMeta) read(n *html.Node) {
	if m.tags == nil {
		m.tags = map[string]string{}
	}
	if n.Type == html.ElementNode {
		switch n.DataAtom {
		case atom.Meta:
			key := strings.ToLower(firstOf(attr(n, "property"), attr(n, "name")))
			if value := strings.TrimSpace(attr(n, "content")); key != "" && value != "" && m.tags[key] == "" {
				m.tags[key] = value
			}
		case atom.Script:
			if strings.EqualFold(strings.TrimSpace(attr(n, "type")), "application/ld+json") {
				m.jsonLD = append(m.jsonLD, text(n))
			}
		}
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		m.read(child)
	}
}

func (m *pageMeta) product() product {
	for _, raw := range m.jsonLD {
		var data any
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			continue
		}
		if p, ok := findProduct(data); ok {
			return p
		}
	}
	return product{}
}

type product struct {
	Name   string
	Image  any
	Offers any
}

func findProduct(data any) (product, bool) {
	switch v := data.(type) {
	case []any:
		for _, item := range v {
			if p, ok := findProduct(item); ok {
				return p, true
			}
		}
	case map[string]any:
		if isType(v["@type"], "Product") {
			return product{
				Name:   str(v["name"]),
				Image:  v["image"],
				Offers: v["offers"],
			}, true
		}
		return findProduct(v["@graph"])
	}
	return product{}, false
}

func (p product) image() string {
	return imageURL(p.Image)
}

func imageURL(image any) string {
	switch v := image.(type) {
	case string:
		return v
	case []any:
		for _, item := range v {
			if found := imageURL(item); found != "" {
				return found
			}
		}
	case map[string]any:
		return str(v["url"])
	}
	return ""
}

func (p product) price() *Price {
	offers := p.Offers
	if list, ok := offers.([]any); ok && len(list) > 0 {
		offers = list[0]
	}
	offer, ok := offers.(map[string]any)
	if !ok {
		return nil
	}
	amount := firstOf(str(offer["price"]), str(offer["lowPrice"]))
	return newPrice(amount, str(offer["priceCurrency"]))
}

func newPrice(amount, currency string) *Price {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if len(currency) != 3 {
		return nil
	}
	value, err := strconv.ParseFloat(decimalAmount(amount), 64)
	if err != nil || value < 0 || value*100 > db.MaxPriceCents {
		return nil
	}
	return &Price{Cents: int64(math.Round(value * 100)), Currency: currency}
}

// decimalAmount reads amounts written with either separator, like "1,299.00", "1.299,00" and "19,99".
// A lone comma followed by three digits is a thousands separator.
func decimalAmount(amount string) string {
	amount = strings.TrimSpace(amount)
	comma, dot := strings.LastIndex(amount, ","), strings.LastIndex(amount, ".")
	if comma > dot && (dot >= 0 || len(amount)-comma-1 != 3) {
		return strings.Replace(strings.ReplaceAll(amount, ".", ""), ",", ".", 1)
	}
	return strings.ReplaceAll(amount, ",", "")
}

func isType(value any, want string) bool {
	switch v := value.(type) {
	case string:
		return v == want
	case []any:
		for _, item := range v {
			if item == want {
				return true
			}
		}
	}
	return false
}

func str(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func firstSecureURL(page *url.URL, candidates ...string) string {
	for _, raw := range candidates {
		ref, err := url.Parse(raw)
		if raw == "" || err != nil {
			continue
		}
		resolved := page.ResolveReference(ref)
		if link := resolved.String(); resolved.Scheme == "https" && resolved.Host != "" && len(link) <= maxImageURLLength {
			return link
		}
	}
	return ""
}

func clip(s string, limit int) string {
	s = strings.Join(strings.Fields(html.UnescapeString(s)), " ")
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:limit-1])) + "…"
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func text(n *html.Node) string {
	var b strings.Builder
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.TextNode {
			b.WriteString(child.Data)
		}
	}
	return b.String()
}
