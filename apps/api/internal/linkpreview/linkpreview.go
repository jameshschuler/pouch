package linkpreview

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jameshschuler/pouch/apps/api/internal/weblink"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

type Preview struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
}

var ErrBlockedAddress = errors.New("link points to a private address")

const (
	timeout           = 5 * time.Second
	maxRedirects      = 3
	maxBodyBytes      = 1 << 20
	maxTitleRunes     = 500
	maxDescRunes      = 1000
	maxResponseHeader = 64 << 10
	userAgent         = "Mozilla/5.0 (compatible; PouchBot/1.0; +https://github.com/jameshschuler/pouch)"
)

var carrierNAT = netip.MustParsePrefix("100.64.0.0/10")

type Fetcher struct {
	client *http.Client
}

func New() *Fetcher {
	dialer := &net.Dialer{Timeout: timeout, Control: blockPrivate}
	return newFetcher(&http.Transport{
		DialContext:            dialer.DialContext,
		TLSHandshakeTimeout:    timeout,
		ResponseHeaderTimeout:  timeout,
		MaxResponseHeaderBytes: maxResponseHeader,
	})
}

func newFetcher(transport http.RoundTripper) *Fetcher {
	return &Fetcher{client: &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return fmt.Errorf("redirect to %s link", req.URL.Scheme)
			}
			return nil
		},
	}}
}

func (f *Fetcher) Preview(ctx context.Context, link string) (Preview, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return Preview{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	res, err := f.client.Do(req)
	if err != nil {
		return Preview{}, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return Preview{}, fmt.Errorf("page returned %d", res.StatusCode)
	}
	mediaType, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if mediaType != "text/html" && mediaType != "application/xhtml+xml" {
		return Preview{}, fmt.Errorf("page is %q, not HTML", mediaType)
	}
	body, err := charset.NewReader(io.LimitReader(res.Body, maxBodyBytes), res.Header.Get("Content-Type"))
	if err != nil {
		return Preview{}, fmt.Errorf("decode page: %w", err)
	}
	return parse(body, res.Request.URL), nil
}

func blockPrivate(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return err
	}
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || carrierNAT.Contains(ip) {
		return ErrBlockedAddress
	}
	return nil
}

func parse(r io.Reader, page *url.URL) Preview {
	meta := make(map[string]string)
	var title string
	inTitle := false
	tokenizer := html.NewTokenizer(r)

	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return newPreview(meta, title, page)
		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := tokenizer.TagName()
			switch string(name) {
			case "meta":
				key, content := metaAttrs(tokenizer)
				if _, seen := meta[key]; key != "" && !seen {
					meta[key] = content
				}
			case "title":
				inTitle = true
			case "body":
				return newPreview(meta, title, page)
			}
		case html.TextToken:
			if inTitle && title == "" {
				title = string(tokenizer.Text())
			}
		case html.EndTagToken:
			if name, _ := tokenizer.TagName(); string(name) == "title" {
				inTitle = false
			}
		}
	}
}

func metaAttrs(tokenizer *html.Tokenizer) (key, content string) {
	for {
		name, value, more := tokenizer.TagAttr()
		switch string(name) {
		case "property", "name":
			if key == "" {
				key = strings.ToLower(string(value))
			}
		case "content":
			content = string(value)
		}
		if !more {
			return key, content
		}
	}
}

func newPreview(meta map[string]string, title string, page *url.URL) Preview {
	return Preview{
		Title:       clean(first(meta["og:title"], meta["twitter:title"], title), maxTitleRunes),
		Description: clean(first(meta["og:description"], meta["twitter:description"], meta["description"]), maxDescRunes),
		ImageURL:    imageURL(first(meta["og:image"], meta["og:image:url"], meta["twitter:image"]), page),
	}
}

func first(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func clean(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:maxRunes-1])) + "…"
}

func imageURL(raw string, page *url.URL) string {
	ref, err := url.Parse(strings.TrimSpace(raw))
	if raw == "" || err != nil {
		return ""
	}
	image, ok := weblink.Clean(page.ResolveReference(ref).String())
	if !ok {
		return ""
	}
	return image
}
