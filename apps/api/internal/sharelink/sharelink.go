package sharelink

import "crypto/rand"

const (
	slugLength      = 10
	editTokenLength = 8
	alphabet        = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// Bytes at or above this are skipped so every letter is equally likely: 248 is the largest multiple of 62 below 256.
	unbiasedLimit = 256 - 256%len(alphabet)
)

func NewSlug() string {
	return randomString(slugLength)
}

func NewEditToken() string {
	return randomString(editTokenLength)
}

func randomString(length int) string {
	s := make([]byte, 0, length)
	buf := make([]byte, length*2)
	for len(s) < length {
		_, _ = rand.Read(buf)
		for _, b := range buf {
			if int(b) >= unbiasedLimit {
				continue
			}
			s = append(s, alphabet[int(b)%len(alphabet)])
			if len(s) == length {
				break
			}
		}
	}
	return string(s)
}
