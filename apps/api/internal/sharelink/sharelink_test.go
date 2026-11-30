package sharelink

import (
	"strings"
	"testing"
)

func TestNewCodes(t *testing.T) {
	tests := []struct {
		name   string
		new    func() string
		length int
	}{
		{"slug", NewSlug, slugLength},
		{"edit token", NewEditToken, editTokenLength},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seen := make(map[string]bool)
			for range 1000 {
				code := tt.new()
				if len(code) != tt.length {
					t.Fatalf("len(%q) = %d, want %d", code, len(code), tt.length)
				}
				for _, r := range code {
					if !strings.ContainsRune(alphabet, r) {
						t.Fatalf("%q has %q, which isn't in the alphabet", code, r)
					}
				}
				if seen[code] {
					t.Fatalf("returned %q twice", code)
				}
				seen[code] = true
			}
		})
	}
}
