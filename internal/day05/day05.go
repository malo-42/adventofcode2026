package day05

import (
	"strconv"
	"strings"
)

type Op string

const (
	Append  Op = "append"
	Mul     Op = "mul"
	Div     Op = "div"
	Replace Op = "replace"
	Oct     Op = "oct"
	Bksp    Op = "bksp"
)

type Button struct {
	Op   Op
	A, B string
}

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

func ParseButtons(input string) []Button {
	tokens := strings.Fields(input)
	buttons := make([]Button, len(tokens))
	for i, tok := range tokens {
		buttons[i] = ParseButton(tok)
	}
	return buttons
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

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

const Unlimited = -1

func Explore(buttons []Button, maxPresses int, keep func(int) bool) map[int]bool {
	seen := map[int]bool{0: true}
	level := []int{0}
	for presses := 0; len(level) > 0 && presses != maxPresses; presses++ {
		var next []int
		for _, v := range level {
			for _, b := range buttons {
				nv := b.Press(v)
				if (keep != nil && !keep(nv)) || seen[nv] {
					continue
				}
				seen[nv] = true
				next = append(next, nv)
			}
		}
		level = next
	}
	return seen
}

func Sum(values map[int]bool) int {
	total := 0
	for v := range values {
		total += v
	}
	return total
}
