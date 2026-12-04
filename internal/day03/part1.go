package day03

import "aoc/internal/util"

func Part1(input string) (int, error) {
	lines := util.Lines(input)
	res := 0
	for i, line := range lines {
		for j := range len(line) {
			if !hasTree(lines, i, j) {
				continue
			}
			for k := j + 1; k < len(line); k++ {
				if !hasTree(lines, i, k) {
					continue
				}
				target := i + (k - j)
				if hasTree(lines, target, j) && hasTree(lines, target, k) {
					res++
				}
			}
		}
	}
	return res, nil
}

