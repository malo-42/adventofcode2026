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

func solve(program string) int {
	var counts [6]int
	for _, c := range program {
		counts[strings.IndexRune(pattern, c)]++
	}
	pos, total := 0, 0
	for range len(program) {
		for d := lenPattern; d >= 1; d-- {
			c := (pos + d) % lenPattern
			if counts[c] > 0 {
				counts[c]--
				total += d
				pos = c
				break
			}
		}
	}
	return total
}

func main() {
	program := strings.TrimSpace(ReadText(inputPath))
	fmt.Println(solve(program))
}
