package day05

import (
	"strconv"
	"strings"
)

type Kind string

const (
	Append  Kind = "append"  // [A]
	Mul     Kind = "mul"     // [*A]
	Div     Kind = "div"     // [/A]
	Replace Kind = "replace" // [A->B]
	Oct     Kind = "oct"     // [oct]
	Bksp    Kind = "bksp"    // [bksp]
)

type Bouton struct {
	Kind Kind
	A, B string
}

func parse(input string) []string {
	return strings.Fields(input)
}

func createBoutons(s []string) []Bouton {
	boutons := make([]Bouton, 0, len(s))
	for _, b := range s {
		b = strings.TrimPrefix(strings.TrimSuffix(b, "]"), "[")
		switch {
		case b[0] == '*':
			boutons = append(boutons, Bouton{Kind: Mul, A: b[1:], B: ""})
		case b[0] == '/':
			boutons = append(boutons, Bouton{Kind: Div, A: b[1:], B: ""})
		case strings.Contains(b, "->"):
			ac, bc, _ := strings.Cut(b, "->")
			boutons = append(boutons, Bouton{Kind: Replace, A: ac, B: bc})
		case b == "oct":
			boutons = append(boutons, Bouton{Kind: Oct, A: "", B: ""})
		case b == "bksp":
			boutons = append(boutons, Bouton{Kind: Bksp, A: "", B: ""})
		default:
			boutons = append(boutons, Bouton{Kind: Append, A: b, B: ""})
		}
	}
	return boutons
}

func (b Bouton) Press(v int) int {
	switch b.Kind {
	case Append:
		if v == 0 {
			n, _ := strconv.Atoi(b.A)
			return n
		}
		n, _ := strconv.Atoi(strconv.Itoa(v) + b.A)
		return n
	case Mul:
		a, _ := strconv.Atoi(b.A)
		return a * v
	case Div:
		a, _ := strconv.Atoi(b.A)
		return v / a
	case Replace:
		s := strings.ReplaceAll(strconv.Itoa(v), b.A, b.B)
		n, _ := strconv.Atoi(s)
		return n
	case Oct:
		s := strconv.FormatInt(int64(v), 8)
		n, _ := strconv.Atoi(s)
		return n
	case Bksp:
		return v / 10
	}
	return 0
}
