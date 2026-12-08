package day01

import (
	"slices"
	"testing"

	"github.com/malo-42/adventofcode2026/internal/aoctest"
)

// Occurrences : 3 -> 3 fois, 1 -> 2 fois, 2 et 4 -> 1 fois.
const sample = "1\n1\n2\n3\n3\n3\n4\n"

func TestRanked(t *testing.T) {
	c := NewCounter([]string{"b", "a", "a", "c"})
	if got, want := c.Ranked(2, MostFrequent), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("MostFrequent = %v, want %v", got, want)
	}
	if got, want := c.Ranked(10, LeastFrequent), []string{"b", "c", "a"}; !slices.Equal(got, want) {
		t.Errorf("LeastFrequent = %v, want %v", got, want)
	}
	if got := c.Ranked(-1, MostFrequent); len(got) != 0 {
		t.Errorf("Ranked(-1) = %v, want []", got)
	}
}

func TestProduct(t *testing.T) {
	if _, err := Product(nil); err == nil {
		t.Error("Product(nil) : erreur attendue")
	}
	if _, err := Product([]string{"x"}); err == nil {
		t.Error("Product(x) : erreur attendue")
	}
}

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1, aoctest.Case{Name: "sample", Input: sample, Want: 3 * 1 * 2})
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, Part2, aoctest.Case{Name: "sample", Input: sample, Want: 2 * 4 * 1})
}
