package day04

import "aoc/internal/util"

func Part1(input string) (int, error) {
	res := 0
	for _, line := range util.Lines(input) {
		res += minInstructions(line)
	}
	return res, nil
}
