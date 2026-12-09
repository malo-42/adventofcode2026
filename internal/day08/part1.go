package day08

import (
	"fmt"
	"github.com/malo-42/adventofcode2026/internal/parse"
)

// Part1 résout la première partie du jour 08.
func Part1(input string) (any, error) {
	lines := parse.Lines(input)
	if len(lines) < 3 {
		return nil, fmt.Errorf("Input incorrect")
	}
	return Password(Parse(lines)), nil
}
