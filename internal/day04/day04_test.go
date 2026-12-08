package day04

import (
	"testing"

	"github.com/malo-42/adventofcode2026/internal/aoctest"
)

func TestMinInstructions(t *testing.T) {
	tests := []struct {
		code Barcode
		want int
	}{
		{"aaaa", 1},
		{"abab", 2},
		{"a?a?", 1},
		{"ab?b", 2},
		{"abc", 3},
		{"abcab?", 3},
		{"", 0},
	}
	for _, tt := range tests {
		if got := tt.code.MinInstructions(); got != tt.want {
			t.Errorf("%q.MinInstructions() = %d, want %d", tt.code, got, tt.want)
		}
	}
}

func TestParts(t *testing.T) {
	const input = "abab\nabc\n"
	aoctest.Run(t, Part1, aoctest.Case{Name: "somme", Input: input, Want: 2 + 3})
	// "abababc" n'a aucune période plus courte que lui-même.
	aoctest.Run(t, Part2, aoctest.Case{Name: "concat", Input: input, Want: 7})
}
