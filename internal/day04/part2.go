package day04

import "aoc/internal/util"

func Part2(input string) (int, error) {
	return minInstructions(util.Text(input)), nil
}
