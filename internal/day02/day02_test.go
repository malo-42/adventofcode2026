package day02

import (
	"testing"

	"github.com/malo-42/adventofcode2026/internal/aoctest"
)

func TestStepsTo(t *testing.T) {
	tests := []struct {
		from, to Color
		want     int
	}{
		{0, 1, 1},
		{0, 5, 5},
		{5, 0, 1},
		{3, 3, WheelSize},
	}
	for _, tt := range tests {
		if got := tt.from.StepsTo(tt.to); got != tt.want {
			t.Errorf("%d.StepsTo(%d) = %d, want %d", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestParseProgram(t *testing.T) {
	if _, err := ParseProgram("rox"); err == nil {
		t.Error("ParseProgram(rox) : erreur attendue")
	}
}

func TestPart1(t *testing.T) {
	// r coûte un tour complet (6), puis chaque couleur suivante 1 cran.
	aoctest.Run(t, Part1, aoctest.Case{Name: "roue", Input: "roy\ngbv\n", Want: 11})
}

func TestPart2(t *testing.T) {
	// Glouton : r (6), puis v, b, g, y, o à 5 crans chacun.
	aoctest.Run(t, Part2, aoctest.Case{Name: "roue", Input: "roygbv\n", Want: 31})
}
