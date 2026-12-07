package day04

import "aoc/internal/util"

func Part1(input string) (any, error) {
	total := 0
	for _, line := range util.Lines(input) {
		total += Barcode(line).MinInstructions()
	}
	return total, nil
}
