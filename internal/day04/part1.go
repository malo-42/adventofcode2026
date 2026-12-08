package day04

import "github.com/malo-42/adventofcode2026/internal/parse"

// Part1 additionne la période minimale de chaque ligne.
func Part1(input string) (any, error) {
	total := 0
	for _, line := range parse.Lines(input) {
		total += Barcode(line).MinInstructions()
	}
	return total, nil
}
