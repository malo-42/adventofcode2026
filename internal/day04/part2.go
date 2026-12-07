package day04

import "aoc/internal/util"

func Part2(input string) (any, error) {
	return Barcode(util.Text(input)).MinInstructions(), nil
}
