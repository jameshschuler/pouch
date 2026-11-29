package sharelink

import (
	"strings"
	"testing"
)

func TestNewSlug(t *testing.T) {
	slug := NewSlug()

	if len(slug) != slugLength {
		t.Fatalf("len(%q) = %d, want %d", slug, len(slug), slugLength)
	}
	for _, r := range slug {
		if !strings.ContainsRune(alphabet, r) {
			t.Fatalf("slug %q has %q, which isn't in the alphabet", slug, r)
		}
	}
}

func TestNewSlugIsRandom(t *testing.T) {
	seen := make(map[string]bool)
	for range 1000 {
		slug := NewSlug()
		if seen[slug] {
			t.Fatalf("NewSlug returned %q twice", slug)
		}
		seen[slug] = true
	}
}
