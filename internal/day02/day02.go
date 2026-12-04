package day02

import (
	"fmt"
	"strings"

	"aoc/internal/util"
)

const (
	pattern    = "roygbv"
	lenPattern = len(pattern)
)

func parse(input string) string {
	return strings.TrimSpace(util.Text(input))
}

func colorIndex(c rune) (int, error) {
	i := strings.IndexRune(pattern, c)
	if i < 0 {
		return 0, fmt.Errorf("couleur inconnue : %q", c)
	}
	return i, nil
}
