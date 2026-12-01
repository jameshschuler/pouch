package isbn

import "strings"

func Normalize(raw string) (string, bool) {
	s := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(raw))
	switch {
	case len(s) == 13 && (strings.HasPrefix(s, "978") || strings.HasPrefix(s, "979")) && valid13(s):
		return s, true
	case len(s) == 10 && valid10(s):
		return s, true
	}
	return "", false
}

func valid13(s string) bool {
	sum := 0
	for i, r := range s {
		if r < '0' || r > '9' {
			return false
		}
		weight := 1
		if i%2 == 1 {
			weight = 3
		}
		sum += int(r-'0') * weight
	}
	return sum%10 == 0
}

func valid10(s string) bool {
	sum := 0
	for i, r := range s {
		var digit int
		switch {
		case r >= '0' && r <= '9':
			digit = int(r - '0')
		case r == 'X' && i == 9:
			digit = 10
		default:
			return false
		}
		sum += digit * (10 - i)
	}
	return sum%11 == 0
}
