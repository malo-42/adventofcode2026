package days

import (
	"aoc/internal/day01"
	"aoc/internal/day02"
	"aoc/internal/day03"
	"aoc/internal/day04"
	"aoc/internal/day05"
	"aoc/internal/day06"
)

var registry = map[int]Day{
	1: {Part1: day01.Part1, Part2: day01.Part2},
	2: {Part1: day02.Part1, Part2: day02.Part2},
	3: {Part1: day03.Part1, Part2: day03.Part2},
	4: {Part1: day04.Part1, Part2: day04.Part2},
	5: {Part1: day05.Part1, Part2: day05.Part2},
	6: {Part1: day06.Part1, Part2: day06.Part2},
}
