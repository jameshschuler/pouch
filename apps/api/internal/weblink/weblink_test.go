package weblink

import (
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	tests := []struct {
		raw    string
		want   string
		wantOK bool
	}{
		{"https://example.com/rings", "https://example.com/rings", true},
		{"HTTPS://Example.com/Rings", "https://Example.com/Rings", true},
		{"http://localhost:8080/toys", "http://localhost:8080/toys", true},
		{"http://example.com:99999/toys", "", false},
		{"http://example.com:0/toys", "", false},
		{"https://", "", false},
		{"javascript:alert(1)", "", false},
		{"ftp://example.com/file", "", false},
		{"example.com/rings", "", false},
		{"https://example.com/" + strings.Repeat("a", 2000), "", false},
	}

	for _, tt := range tests {
		t.Run(tt.raw[:min(len(tt.raw), 40)], func(t *testing.T) {
			got, ok := Clean(tt.raw)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Clean(%q) = %q, %v, want %q, %v", tt.raw, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
