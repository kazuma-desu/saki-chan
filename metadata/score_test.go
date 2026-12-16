package metadata

import "testing"

func TestConfidenceRanksExactAboveFuzzy(t *testing.T) {
	exact := Confidence("Hoshi no Tabi", 0, Candidate{Title: "Hoshi no Tabi"})
	alt := Confidence("Journey of Stars", 0, Candidate{Title: "Hoshi no Tabi", AltTitles: []string{"Journey of the Stars"}})
	unrelated := Confidence("Hoshi no Tabi", 0, Candidate{Title: "Completely Different"})

	if exact != 1 {
		t.Fatalf("exact = %v", exact)
	}
	if alt < 0.8 || alt >= exact {
		t.Fatalf("alt = %v", alt)
	}
	if unrelated > 0.3 {
		t.Fatalf("unrelated = %v", unrelated)
	}
}

func TestConfidenceUsesYear(t *testing.T) {
	same := Confidence("Garden", 2018, Candidate{Title: "Gardens", Year: 2018})
	far := Confidence("Garden", 2018, Candidate{Title: "Gardens", Year: 1990})

	if same <= far {
		t.Fatalf("same %v far %v", same, far)
	}
}
