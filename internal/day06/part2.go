package day06

import (
	"fmt"

	"aoc/internal/util"
)

func Part2(input string) (any, error) {
	net := Build(util.Lines(input))
	local := net.LocalCoords()
	q1, q2, q3 := Point{47, 30}, Point{29, 59}, Point{56, 35}
	m, s, ok := FindTransform(local[1], local[2], local[3], q1, q2, q3)
	if !ok {
		return nil, fmt.Errorf("aucune orientation ne correspond")
	}
	return q1.Add(m.Apply(local[2026].Sub(local[1])).Mul(s)), nil
}
