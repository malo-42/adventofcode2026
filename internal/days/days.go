package days

import (
	"fmt"
	"os"

	"aoc/internal/day01"
	"aoc/internal/day02"
	"aoc/internal/day03"
	"aoc/internal/day04"
	"aoc/internal/day05"
	"aoc/internal/day06"
)

type Solver func(input string) (int, error)

type Day struct {
	Part1, Part2 Solver
}

var registry = map[int]Day{
	1: {Part1: day01.Part1, Part2: day01.Part2},
	2: {Part1: day02.Part1, Part2: day02.Part2},
	3: {Part1: day03.Part1, Part2: day03.Part2},
	4: {Part1: day04.Part1, Part2: day04.Part2},
	5: {Part1: day05.Part1, Part2: day05.Part2},
	6: {Part1: day06.Part1, Part2: day06.Part2},
}

func Run(n int) (int, int, error) {
	d, ok := registry[n]
	if !ok {
		return 0, 0, fmt.Errorf("jour %d non géré", n)
	}

	data, err := os.ReadFile(fmt.Sprintf("inputs/%02d.txt", n))
	if err != nil {
		return 0, 0, err
	}
	input := string(data)

	star1, err := d.Part1(input)
	if err != nil {
		return 0, 0, fmt.Errorf("star1 : %w", err)
	}
	star2, err := d.Part2(input)
	if err != nil {
		return 0, 0, fmt.Errorf("star2 : %w", err)
	}
	return star1, star2, nil
}
