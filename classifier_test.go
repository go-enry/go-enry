package enry

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestSortLanguagesByScoreBreaksTiesByName(t *testing.T) {
	want := []string{"Apex", "Visual Basic 6.0", "Zephir"}
	for i := 0; i < 100; i++ {
		scored := []*scoredLanguage{
			{language: "Visual Basic 6.0", score: 1},
			{language: "Zephir", score: 1},
			{language: "Apex", score: 1},
		}
		rand.Shuffle(len(scored), func(a, b int) { scored[a], scored[b] = scored[b], scored[a] })
		if got := sortLanguagesByScore(scored); !reflect.DeepEqual(got, want) {
			t.Fatalf("run %d: got %v, want %v", i, got, want)
		}
	}
}

func TestGetLanguageIsDeterministicOnScoreTies(t *testing.T) {
	content := []byte("% notes")
	first := GetLanguage("notes.cls", content)
	for i := 0; i < 200; i++ {
		if got := GetLanguage("notes.cls", content); got != first {
			t.Fatalf("run %d: got %q, previously %q", i, got, first)
		}
	}
}
