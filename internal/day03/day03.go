package day03

import "aoc/internal/util"

const Tree = '#'

type Grid []string

func ParseGrid(input string) Grid {
	return Grid(util.Lines(input))
}

func (g Grid) IsTree(row, col int) bool {
	return row >= 0 && row < len(g) &&
		col >= 0 && col < len(g[row]) &&
		g[row][col] == Tree
}

func (g Grid) Trees(visit func(row, col int)) {
	for row, line := range g {
		for col := range len(line) {
			if g.IsTree(row, col) {
				visit(row, col)
			}
		}
	}
}

func (g Grid) AlignedSquares() int {
	count := 0
	g.Trees(func(row, col int) {
		for right := col + 1; right < len(g[row]); right++ {
			if !g.IsTree(row, right) {
				continue
			}
			bottom := row + (right - col)
			if g.IsTree(bottom, col) && g.IsTree(bottom, right) {
				count++
			}
		}
	})
	return count
}

func (g Grid) AnySquares() int {
	count := 0
	g.Trees(func(row, col int) {
		for da := 1; da < len(g); da++ {
			for db := 0; db < len(g); db++ {
				if g.IsTree(row+da, col+db) &&
					g.IsTree(row+db, col-da) &&
					g.IsTree(row+da+db, col+db-da) {
					count++
				}
			}
		}
	})
	return count
}
