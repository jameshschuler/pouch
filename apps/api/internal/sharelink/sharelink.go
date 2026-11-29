package sharelink

import "crypto/rand"

const (
	slugLength = 10
	alphabet   = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// Bytes at or above this are skipped so every letter is equally likely: 248 is the largest multiple of 62 below 256.
	unbiasedLimit = 256 - 256%len(alphabet)
)

func NewSlug() string {
	slug := make([]byte, 0, slugLength)
	buf := make([]byte, slugLength*2)
	for len(slug) < slugLength {
		_, _ = rand.Read(buf)
		for _, b := range buf {
			if int(b) >= unbiasedLimit {
				continue
			}
			slug = append(slug, alphabet[int(b)%len(alphabet)])
			if len(slug) == slugLength {
				break
			}
		}
	}
	return string(slug)
}
