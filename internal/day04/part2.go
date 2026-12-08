package day04

import "github.com/malo-42/adventofcode2026/internal/parse"

// Part2 renvoie la période minimale de l'input lu comme un seul code.
func Part2(input string) (any, error) {
	return Barcode(parse.Text(input)).MinInstructions(), nil
}
