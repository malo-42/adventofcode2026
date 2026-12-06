package day06

import (
	"aoc/internal/util"
)

func Part1(input string) (int, error) {
	lines := util.Lines(input)
	net := Build(lines)
	return net.Middle(), nil
}
