package day03

import (
	"testing"

	"github.com/malo-42/adventofcode2026/internal/aoctest"
)

// Un carré aligné 2x2, et un losange (carré tourné de 45°) autour du centre.
const (
	block   = "##\n##\n"
	diamond = ".#.\n#.#\n.#.\n"
)

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1,
		aoctest.Case{Name: "bloc", Input: block, Want: 1},
		aoctest.Case{Name: "losange", Input: diamond, Want: 0},
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, Part2,
		aoctest.Case{Name: "bloc", Input: block, Want: 1},
		aoctest.Case{Name: "losange", Input: diamond, Want: 1},
	)
}
