package isbn

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct {
		raw    string
		want   string
		wantOK bool
	}{
		{"9780064430173", "9780064430173", true},
		{"978-0-06-443017-3", "9780064430173", true},
		{" 978 0064430173 ", "9780064430173", true},
		{"0064430170", "0064430170", true},
		{"0-8044-2957-x", "080442957X", true},
		{"9790000000001", "9790000000001", true},
		{"9780064430174", "", false},
		{"0064430171", "", false},
		{"1234567890123", "", false},
		{"X064430170", "", false},
		{"97800644301", "", false},
		{"goodnight", "", false},
		{"", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, ok := Normalize(tt.raw)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Normalize(%q) = %q, %v, want %q, %v", tt.raw, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
