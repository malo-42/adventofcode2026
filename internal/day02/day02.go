// Package day02 résout le jour 2 : une roue de couleurs qui ne tourne que dans
// un sens, et le coût (en crans) pour afficher une séquence de couleurs.
package day02

import (
	"fmt"
	"strings"

	"github.com/malo-42/adventofcode2026/internal/parse"
)

const (
	Wheel     = "roygbv"
	WheelSize = len(Wheel)
)

// Color est la position d'une couleur sur la roue (0 = Wheel[0]).
type Color int

// ParseColor convertit une lettre de Wheel en Color.
func ParseColor(c rune) (Color, error) {
	i := strings.IndexRune(Wheel, c)
	if i < 0 {
		return 0, fmt.Errorf("couleur inconnue : %q", c)
	}
	return Color(i), nil
}

// StepsTo renvoie le nombre de crans pour aller de from à to. Rester sur la
// même couleur impose un tour complet (WheelSize crans).
func (from Color) StepsTo(to Color) int {
	d := (int(to) - int(from) + WheelSize) % WheelSize
	if d == 0 {
		return WheelSize
	}
	return d
}

// Program est une séquence de couleurs à afficher.
type Program []Color

// ParseProgram lit un programme sur une ou plusieurs lignes.
func ParseProgram(input string) (Program, error) {
	text := strings.TrimSpace(parse.Text(input))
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

// Cost renvoie le nombre de crans pour jouer le programme dans l'ordre,
// en partant de la première couleur de la roue.
func (p Program) Cost() int {
	var pos Color
	total := 0
	for _, next := range p {
		total += pos.StepsTo(next)
		pos = next
	}
	return total
}

// MaxCost renvoie le coût maximal si l'on peut réordonner librement les
// couleurs : à chaque étape on choisit, glouton, la couleur disponible la
// plus éloignée.
func (p Program) MaxCost() int {
	var remaining [WheelSize]int
	for _, c := range p {
		remaining[c]++
	}

	var pos Color
	total := 0
	for range p {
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
