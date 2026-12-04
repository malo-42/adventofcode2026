package part2

import (
	. "aoc/internal/util"
)

const (
	inputPath = "inputs/04.txt"
	unknown = '?'
)

func knownPositions(barcode string) []int {
	var res []int
	for i := 0; i < len(barcode); i++ {
		if barcode[i] != unknown {
			res = append(res, i)
		}
	}
	return res
}

func isCompatible(barcode string, known []int, p int, colors []byte) bool {
	for r := 0; r < p; r++ {
		colors[r] = 0
	}
	for _, i := range known {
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
	known := knownPositions(barcode)
	colors := make([]byte, len(barcode))
	for p := 1; p < len(barcode); p++ {
		if isCompatible(barcode, known, p, colors) {
			return p
		}
	}
	return len(barcode)
}

func solve(barcode string) int {
	return minInstructions(barcode)
}

func Solve() (int, error) {
	barcode := ReadText(inputPath)
	return solve(barcode), nil
}
