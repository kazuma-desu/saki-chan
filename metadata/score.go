package metadata

import (
	"math"
	"strings"
	"unicode"
)

// Confidence blends the best title similarity (bigram Dice over normalized
// titles, alt titles included) with a small year agreement adjustment...
func Confidence(title string, year int, c Candidate) float64 {
	best := 0.0
	for _, candidateTitle := range append([]string{c.Title}, c.AltTitles...) {
		best = math.Max(best, similarity(title, candidateTitle))
	}

	switch {
	case year == 0 || c.Year == 0:
	case year == c.Year:
		best += 0.05
	case abs(year-c.Year) > 1:
		best -= 0.1
	}

	return math.Round(math.Max(0, math.Min(1, best))*1000) / 1000
}

func similarity(a, b string) float64 {
	a, b = normalize(a), normalize(b)
	if a == "" || b == "" {
		return 0
	}
	if a == b {
		return 1
	}

	ba, bb := bigrams(a), bigrams(b)
	if len(ba) == 0 || len(bb) == 0 {
		return 0
	}
	overlap := 0
	for g, n := range ba {
		overlap += min(n, bb[g])
	}

	return 2 * float64(overlap) / float64(count(ba)+count(bb))
}

func normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}

	return b.String()
}

func bigrams(s string) map[string]int {
	runes := []rune(s)
	grams := map[string]int{}
	for i := 0; i+1 < len(runes); i++ {
		grams[string(runes[i:i+2])]++
	}

	return grams
}

func count(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
