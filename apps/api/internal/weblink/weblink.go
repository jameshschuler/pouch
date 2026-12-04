package weblink

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const maxLength = 2000

var trackingParams = map[string]bool{
	"_ga": true, "_gl": true, "dclid": true, "fbclid": true, "gbraid": true, "gclid": true,
	"igshid": true, "mc_cid": true, "mc_eid": true, "msclkid": true, "srsltid": true, "wbraid": true,
	"yclid": true,
}

var amazonHosts = map[string]bool{
	"amazon.ca": true, "amazon.co.jp": true, "amazon.co.uk": true, "amazon.com": true,
	"amazon.com.au": true, "amazon.com.br": true, "amazon.com.mx": true, "amazon.de": true,
	"amazon.es": true, "amazon.fr": true, "amazon.in": true, "amazon.it": true, "amazon.nl": true,
}

var amazonProduct = regexp.MustCompile(`(?i)/(?:dp|gp/product)/([a-z0-9]{10})(?:/|$)`)

func Clean(raw string) (string, bool) {
	if len(raw) > maxLength {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", false
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return "", false
		}
	}
	if asin := amazonASIN(u); asin != "" {
		return u.Scheme + "://" + u.Host + "/dp/" + asin, true
	}
	u.RawQuery = withoutTracking(u.RawQuery)
	return u.String(), true
}

func amazonASIN(u *url.URL) string {
	if !isAmazon(host(u)) {
		return ""
	}
	if match := amazonProduct.FindStringSubmatch(u.Path); match != nil {
		return strings.ToUpper(match[1])
	}
	return ""
}

func host(u *url.URL) string {
	return strings.TrimPrefix(strings.TrimSuffix(strings.ToLower(u.Hostname()), "."), "www.")
}

func isAmazon(host string) bool {
	for _, prefix := range []string{"m.", "smile."} {
		host = strings.TrimPrefix(host, prefix)
	}
	return amazonHosts[host]
}

func withoutTracking(rawQuery string) string {
	var kept []string
	for part := range strings.SplitSeq(rawQuery, "&") {
		key, _, _ := strings.Cut(part, "=")
		if part == "" || isTracking(key) {
			continue
		}
		kept = append(kept, part)
	}
	return strings.Join(kept, "&")
}

func isTracking(key string) bool {
	key, err := url.QueryUnescape(key)
	if err != nil {
		return false
	}
	key = strings.ToLower(key)
	return trackingParams[key] || strings.HasPrefix(key, "utm_")
}
