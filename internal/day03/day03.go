// Package day03 résout le jour 3 : compter les carrés dont les quatre coins
// sont des arbres dans une grille.
package day03

import "github.com/malo-42/adventofcode2026/internal/parse"

const Tree = '#'

// Grid est la carte, ligne par ligne. Les lignes peuvent avoir des longueurs
// différentes : toute case hors de la grille est considérée vide.
type Grid []string

// ParseGrid lit la grille depuis l'input.
func ParseGrid(input string) Grid {
	return Grid(parse.Lines(input))
}

// IsTree indique si la case (row, col) existe et contient un arbre.
func (g Grid) IsTree(row, col int) bool {
	return row >= 0 && row < len(g) &&
		col >= 0 && col < len(g[row]) &&
		g[row][col] == Tree
}

// Trees appelle visit pour chaque arbre, ligne par ligne.
func (g Grid) Trees(visit func(row, col int)) {
	for row, line := range g {
		for col := range len(line) {
			if g.IsTree(row, col) {
				visit(row, col)
			}
		}
	}
}

// AlignedSquares compte les carrés alignés sur les axes. Chaque carré est
// compté une fois, depuis son coin haut-gauche.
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

// AnySquares compte les carrés de toute orientation. Depuis chaque arbre, un
// côté est décrit par le vecteur (da, db) avec da >= 1 et db >= 0, ce qui
// donne une seule représentation par carré ; les trois autres coins s'en
// déduisent par rotation d'un quart de tour.
func (g Grid) AnySquares() int {
	count := 0
	g.Trees(func(row, col int) {
		for da := 1; da < len(g); da++ {
			for db := range g {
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
