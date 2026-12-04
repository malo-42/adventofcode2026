package part1

import (
	. "aoc/internal/util"
)

const (
	inputPath = "inputs/04.txt"
	unknown = '?'
)

func isCompatible(barcode string, p int) bool {
	colors := make([]byte, p)
	for i := 0; i < len(barcode); i++ {
		c := barcode[i]
		if c == unknown {
			continue
		}
		r := i % p
		if colors[r] == 0 {
			colors[r] = c
		} else if colors[r] != c {
			return false
		}
	}
	return true
}

func minInstructions(barcode string) int {
	for p := 1; p < len(barcode); p++ {
		if isCompatible(barcode, p) {
			return p
		}
	}
	return len(barcode)
}

func solve(lines []string) int {
	res := 0
	for _, line := range lines {
		res += minInstructions(line)
	}
	return res
}

func Solve() (int, error) {
	lines := ReadLines(inputPath)
	return solve(lines), nil
}
