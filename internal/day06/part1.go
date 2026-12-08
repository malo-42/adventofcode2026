package day06

import "github.com/malo-42/adventofcode2026/internal/parse"

// Part1 renvoie l'identifiant de la lumière centrale.
func Part1(input string) (any, error) {
	net, err := Build(parse.Lines(input))
	if err != nil {
		return nil, err
	}
	return net.Middle()
}
