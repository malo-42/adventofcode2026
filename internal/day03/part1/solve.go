package part1

import (
	. "aoc/internal/util"
)

const (
	inputPath = "inputs/03.txt"
	tree      = '#'
)

func isTree(b byte) bool {
	if b == tree {
		return true
	}
	return false
}

func isValid(lines []string, line, col int) bool {
	if line < 0 || line >= len(lines) {
		return false
	}
	if col < 0 || col >= len(lines[line]) {
		return false
	}
	return true
}

func solve(lines []string) int {
	res := 0
	for i, line := range lines {
		for j := 0; j < len(line); j++ {
			if !isTree(line[j]) {
				continue
			}
			for k := j + 1; k < len(line); k++ {
				if !isTree(line[k]) {
					continue
				}
				distance := k - j
				target := i + distance
				if !isValid(lines, target, j) || !isValid(lines, target, k) {
					continue
				}
				if isTree(lines[target][j]) && isTree(lines[target][k]) {
					res++
				}
			}
		}
	}
	return res
}

func Solve() (int, error) {
	lines := ReadLines(inputPath)
	return solve(lines), nil
}
