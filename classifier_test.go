package enry

import (
	"reflect"
	"testing"
)

func TestSortLanguagesByScoreBreaksTiesByName(t *testing.T) {
	scored := []*scoredLanguage{
		{language: "Visual Basic 6.0", score: -5},
		{language: "Ada", score: -8},
		{language: "Apex", score: -5},
		{language: "Zig", score: -2},
	}
	want := []string{"Zig", "Apex", "Visual Basic 6.0", "Ada"}
	if got := sortLanguagesByScore(scored); !reflect.DeepEqual(got, want) {
		t.Fatalf("sorted languages = %v, want %v", got, want)
	}
}

func TestGetLanguageIsStableForTiedClassifierScores(t *testing.T) {
	for i := 0; i < 100; i++ {
		if got := GetLanguage("notes.cls", []byte("% notes")); got != "Apex" {
			t.Fatalf("GetLanguage(notes.cls) = %q, want Apex (iteration %d)", got, i)
		}
	}
}
