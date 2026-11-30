package weblink

import (
	"net/url"
	"strconv"
)

const maxLength = 2000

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
	return u.String(), true
}
