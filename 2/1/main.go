package main

import (
	"fmt"
	"strings"

	. "aoc/util"
)

const (
	inputPath  = "2/input/input.txt"
	pattern    = "roygbv"
	lenPattern = len(pattern)
)

func distance(from int, to int) int {
	d := (to - from + lenPattern) % lenPattern
	if d == 0 {
		return lenPattern
	}
	return d
}

func solve(program string) int {
	pos, total := 0, 0
	for _, c := range program {
		next := strings.IndexRune(pattern, c)
		if next < 0 {
			panic(fmt.Sprintf("Couleur inconnue : %q", c))
		}
		total += distance(pos, next)
		pos = next
	}
	return total
}

func main() {
	program := strings.TrimSpace(ReadText(inputPath))
	fmt.Println(solve(program))
}
