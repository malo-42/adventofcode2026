package main

import (
	"flag"
	"fmt"
	"os"

	day01p1 "aoc/internal/day01/part1"
	day01p2 "aoc/internal/day01/part2"
	day02p1 "aoc/internal/day02/part1"
	day02p2 "aoc/internal/day02/part2"
	day03p1 "aoc/internal/day03/part1"
	day03p2 "aoc/internal/day03/part2"
	day04p1 "aoc/internal/day04/part1"
	day04p2 "aoc/internal/day04/part2"
)

type solveFunc func() (int, error)

func main() {
	day := flag.Int("day", 1, "Numéro du jour")
	flag.Parse()

	var p1, p2 solveFunc
	switch *day {
	case 1:
		p1, p2 = day01p1.Solve, day01p2.Solve
	case 2:
		p1, p2 = day02p1.Solve, day02p2.Solve
	case 3:
		p1, p2 = day03p1.Solve, day03p2.Solve
	case 4:
		p1, p2 = day04p1.Solve, day04p2.Solve
	default:
		fmt.Fprintf(os.Stderr, "Jour %d non géré\n", *day)
		os.Exit(1)
	}

	star1, err := p1()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur Star1 (jour %d) : %v\n", *day, err)
		os.Exit(1)
	}

	star2, err := p2()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur Star2 (jour %d) : %v\n", *day, err)
		os.Exit(1)
	}

	fmt.Printf("Star1 : %d Star2: %d\n", star1, star2)
}
