package part2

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
			for da := 1; da < len(lines); da++ {
				for db := 0; db < len(lines); db++ {
					if !hasTree(lines, i+da, j+db) ||
						!hasTree(lines, i+db, j-da) ||
						!hasTree(lines, i+da+db, j+db-da) {
						continue
					}
					res++
				}
			}
		}
	}
	return res
}

func hasTree(lines []string, line, col int) bool {
	return isValid(lines, line, col) && isTree(lines[line][col])
}

func Solve() (int, error) {
	lines := ReadLines(inputPath)
	return solve(lines), nil
}
