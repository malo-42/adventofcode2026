package day08

import (
	"fmt"
	"github.com/malo-42/adventofcode2026/internal/parse"
)

const AddValue = 100000000000000

// Part2 résout la seconde partie du jour 08.
func Part2(input string) (any, error) {
	lines := parse.Lines(input)
	if len(lines) < 3 {
		return nil, fmt.Errorf("Input incorrect")
	}
	p, s, l := Parse(lines)
	return Password(p, s+AddValue, l), nil
}
