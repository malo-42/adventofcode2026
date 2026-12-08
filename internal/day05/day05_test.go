package day05

import (
	"testing"

	"github.com/malo-42/adventofcode2026/internal/aoctest"
)

func TestPress(t *testing.T) {
	tests := []struct {
		token string
		from  int
		want  int
	}{
		{"[5]", 0, 5},
		{"[5]", 12, 125},
		{"[*3]", 4, 12},
		{"[/2]", 7, 3},
		{"[1->2]", 121, 222},
		{"[oct]", 8, 10},
		{"[bksp]", 123, 12},
		{"[bksp]", 7, 0},
	}
	for _, tt := range tests {
		if got := ParseButton(tt.token).Press(tt.from); got != tt.want {
			t.Errorf("%s.Press(%d) = %d, want %d", tt.token, tt.from, got, tt.want)
		}
	}
}

func TestParts(t *testing.T) {
	// Avec [1] seul : 0 -> 1 -> 11 -> 111 -> ... -> 1111 (le max sous 9999).
	aoctest.Run(t, Part1, aoctest.Case{Name: "un", Input: "[1]", Want: 1 + 11 + 111})
	aoctest.Run(t, Part2, aoctest.Case{Name: "un", Input: "[1]", Want: 1 + 11 + 111 + 1111})
}
