package day02

import (
	"fmt"
	"strings"

	"aoc/internal/util"
)

const Wheel = "roygbv"

const WheelSize = len(Wheel)

type Color int

func ParseColor(c rune) (Color, error) {
	i := strings.IndexRune(Wheel, c)
	if i < 0 {
		return 0, fmt.Errorf("couleur inconnue : %q", c)
	}
	return Color(i), nil
}

func (from Color) StepsTo(to Color) int {
	d := (int(to) - int(from) + WheelSize) % WheelSize
	if d == 0 {
		return WheelSize
	}
	return d
}

type Program []Color

func ParseProgram(input string) (Program, error) {
	text := strings.TrimSpace(util.Text(input))
	p := make(Program, 0, len(text))
	for _, c := range text {
		color, err := ParseColor(c)
		if err != nil {
			return nil, err
		}
		p = append(p, color)
	}
	return p, nil
}

func (p Program) Cost() int {
	var pos Color
	total := 0
	for _, next := range p {
		total += pos.StepsTo(next)
		pos = next
	}
	return total
}

func (p Program) MaxCost() int {
	var remaining [WheelSize]int
	for _, c := range p {
		remaining[c]++
	}

	var pos Color
	total := 0
	for range len(p) {
		for d := WheelSize; d >= 1; d-- {
			next := Color((int(pos) + d) % WheelSize)
			if remaining[next] > 0 {
				remaining[next]--
				total += d
				pos = next
				break
			}
		}
	}
	return total
}
