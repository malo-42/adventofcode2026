package day08

import (
	"testing"

	"github.com/malo-42/adventofcode2026/internal/aoctest"
)

// example est l'exemple de l'énoncé. Tant qu'il est vide, les tests sont ignorés.
const example = ``

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1, aoctest.Case{Name: "exemple", Input: example, Want: nil})
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, Part2, aoctest.Case{Name: "exemple", Input: example, Want: nil})
}
