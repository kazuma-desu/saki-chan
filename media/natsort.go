package media

import "strings"

// The raw-string tie-breaker keeps the order total, so manifests are deterministic....
func NaturalLess(a, b string) bool {
	if c := naturalCompare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
		return c < 0
	}

	return a < b
}

func naturalCompare(a, b string) int {
	for a != "" && b != "" {
		ra, rb := rune(a[0]), rune(b[0])

		if isDigit(ra) && isDigit(rb) {
			na, restA := digitRun(a)
			nb, restB := digitRun(b)

			if c := compareDigits(na, nb); c != 0 {
				return c
			}

			a, b = restA, restB
			continue
		}

		if ra != rb {
			if ra < rb {
				return -1
			}
			return 1
		}

		a, b = a[1:], b[1:]
	}

	switch {
	case a == "" && b == "":
		return 0
	case a == "":
		return -1
	default:
		return 1
	}
}

func digitRun(s string) (string, string) {
	i := 0
	for i < len(s) && isDigit(rune(s[i])) {
		i++
	}

	return s[:i], s[i:]
}

// Compared as strings so arbitrarily long digit runs cannot overflow...
func compareDigits(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")

	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}

	return strings.Compare(a, b)
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}
