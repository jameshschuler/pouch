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
	"strconv"
	"syscall"
	"time"
)

const (
	maxRedirects = 5
	maxBodyBytes = 2 << 20
	fetchTimeout = 10 * time.Second
)

var (
	ErrBlockedAddress = errors.New("link points to a private or internal address")
	ErrNotWebPage     = errors.New("link is not a web page")
)

type StatusError struct {
	Code       int
	RetryAfter time.Duration
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("store answered %d", e.Code)
}

type Fetcher struct {
	client    *http.Client
	userAgent string
}

func NewFetcher(contactEmail string) *Fetcher {
	return newFetcher(contactEmail, checkPublicAddress)
}

func newFetcher(contactEmail string, checkAddress func(address string) error) *Fetcher {
	dialer := &net.Dialer{
		Timeout: fetchTimeout,
		Control: func(_, address string, _ syscall.RawConn) error {
			return checkAddress(address)
		},
	}
	return &Fetcher{
		client: &http.Client{
			Timeout: fetchTimeout,
			Transport: &http.Transport{
				DialContext:           dialer.DialContext,
				TLSHandshakeTimeout:   fetchTimeout,
				ResponseHeaderTimeout: fetchTimeout,
			},
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= maxRedirects {
					return errors.New("too many redirects")
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return ErrNotWebPage
				}
				return nil
			},
		},
		userAgent: userAgent(contactEmail),
	}
}

func userAgent(contactEmail string) string {
	if contactEmail == "" {
		return "Pouch link preview"
	}
	return fmt.Sprintf("Pouch link preview (%s)", contactEmail)
}

func (f *Fetcher) Fetch(ctx context.Context, link string) (Preview, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return Preview{}, err
	}
	req.Header.Set("User-Agent", f.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	res, err := f.client.Do(req)
	if err != nil {
		return Preview{}, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return Preview{}, &StatusError{Code: res.StatusCode, RetryAfter: retryAfter(res.Header.Get("Retry-After"), time.Now())}
	}
	mediaType, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if mediaType != "text/html" && mediaType != "application/xhtml+xml" {
		return Preview{}, ErrNotWebPage
	}
	return Parse(res.Request.URL, io.LimitReader(res.Body, maxBodyBytes))
}

func checkPublicAddress(address string) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return ErrBlockedAddress
	}
	if port := addrPort.Port(); port != 80 && port != 443 {
		return ErrBlockedAddress
	}
	if !isPublic(addrPort.Addr().Unmap()) {
		return ErrBlockedAddress
	}
	return nil
}

var reservedRanges = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
}

func isPublic(ip netip.Addr) bool {
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, prefix := range reservedRanges {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func retryAfter(header string, now time.Time) time.Duration {
	if seconds, err := strconv.Atoi(header); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(header); err == nil && at.After(now) {
		return at.Sub(now)
	}
	return 0
}
