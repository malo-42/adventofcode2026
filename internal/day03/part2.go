package day03

import "aoc/internal/util"

func Part2(input string) (int, error) {
	lines := util.Lines(input)
	res := 0
	for i, line := range lines {
		for j := range len(line) {
			if !hasTree(lines, i, j) {
				continue
			}
			for da := 1; da < len(lines); da++ {
				for db := 0; db < len(lines); db++ {
					if hasTree(lines, i+da, j+db) &&
						hasTree(lines, i+db, j-da) &&
						hasTree(lines, i+da+db, j+db-da) {
						res++
					}
				}
			}
		}
	}
	return res, nil
}
