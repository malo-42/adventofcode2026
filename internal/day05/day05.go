// Package day05 résout le jour 5 : une calculatrice à boutons bizarres, dont
// on explore toutes les valeurs atteignables.
package day05

import (
	"strconv"
	"strings"
)

// Op est l'opération réalisée par un bouton.
type Op string

const (
	Append  Op = "append"  // [7]     : ajoute des chiffres à droite
	Mul     Op = "mul"     // [*3]    : multiplie
	Div     Op = "div"     // [/2]    : divise (division entière)
	Replace Op = "replace" // [1->2]  : remplace des chiffres
	Oct     Op = "oct"     // [oct]   : réécrit la valeur en base 8
	Bksp    Op = "bksp"    // [bksp]  : efface le dernier chiffre
)

const Unlimited = -1

// Button est un bouton de la calculatrice. A et B sont ses opérandes, dont le
// sens dépend de Op (B ne sert qu'à Replace).
type Button struct {
	Op   Op
	A, B string
}

// ParseButton lit un bouton au format "[...]" (les crochets sont facultatifs).
func ParseButton(token string) Button {
	s := strings.TrimPrefix(strings.TrimSuffix(token, "]"), "[")
	switch {
	case strings.HasPrefix(s, "*"):
		return Button{Op: Mul, A: s[1:]}
	case strings.HasPrefix(s, "/"):
		return Button{Op: Div, A: s[1:]}
	case strings.Contains(s, "->"):
		a, b, _ := strings.Cut(s, "->")
		return Button{Op: Replace, A: a, B: b}
	case s == "oct":
		return Button{Op: Oct}
	case s == "bksp":
		return Button{Op: Bksp}
	default:
		return Button{Op: Append, A: s}
	}
}

// ParseButtons lit tous les boutons séparés par des espaces.
func ParseButtons(input string) []Button {
	tokens := strings.Fields(input)
	buttons := make([]Button, len(tokens))
	for i, tok := range tokens {
		buttons[i] = ParseButton(tok)
	}
	return buttons
}

// Press renvoie la valeur affichée après un appui sur b depuis la valeur v.
// Comme sur une vraie calculatrice, ce qui ne se lit pas comme un nombre
// vaut 0.
func (b Button) Press(v int) int {
	switch b.Op {
	case Append:
		if v == 0 {
			return atoi(b.A)
		}
		return atoi(strconv.Itoa(v) + b.A)
	case Mul:
		return v * atoi(b.A)
	case Div:
		return v / atoi(b.A)
	case Replace:
		return atoi(strings.ReplaceAll(strconv.Itoa(v), b.A, b.B))
	case Oct:
		return atoi(strconv.FormatInt(int64(v), 8))
	case Bksp:
		return v / 10
	}
	return 0
}

// atoi convertit s en entier, 0 si s n'est pas un nombre.
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// Set est un ensemble de valeurs.
type Set map[int]struct{}

// Sum renvoie la somme des valeurs de l'ensemble.
func (s Set) Sum() int {
	total := 0
	for v := range s {
		total += v
	}
	return total
}

// Explore fait un parcours en largeur depuis 0 et renvoie toutes les valeurs
// atteignables en au plus maxPresses appuis (Unlimited pour aucune limite).
// Si keep n'est pas nil, les valeurs qu'il rejette ne sont pas explorées.
func Explore(buttons []Button, maxPresses int, keep func(int) bool) Set {
	seen := Set{0: {}}
	level := []int{0}
	for presses := 0; len(level) > 0 && presses != maxPresses; presses++ {
		var next []int
		for _, v := range level {
			for _, b := range buttons {
				nv := b.Press(v)
				if _, done := seen[nv]; done || (keep != nil && !keep(nv)) {
					continue
				}
				seen[nv] = struct{}{}
				next = append(next, nv)
			}
		}
		level = next
	}
	return seen
}
