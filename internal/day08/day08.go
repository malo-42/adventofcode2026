// Package day08 résout le jour 08 :
package day08

import (
	"strconv"
	"strings"
)

func Parse(lines []string) (string, int, int) {
	seed := strings.TrimLeft(lines[0], "Seed: ")
	start, _ := strconv.Atoi(strings.TrimLeft(lines[1], "Password start: "))
	length, _ := strconv.Atoi(strings.TrimLeft(lines[2], "Password length: "))
	return seed, start, length
}

func Password(seed string, start, length int) string {
	passwd := seed
	start--
	for i := 0; len(passwd) < start+length; i++ {
		pointsAt := Extract(passwd, i, i+1)
		passwd = passwd + Reverse(pointsAt)
	}
	return Extract(passwd, start, length)
}

func Concat(s1, s2 string, n int) string {
	runes := []rune(s1 + s2)
	return string(runes)
}

func Reverse(s string) string {
	var res string
	for _, b := range s {
		res = string(b) + res
	}
	return res
}

func Extract(s string, start, n int) string {
	end := start + n
	if end > len(s) {
		end = len(s)
	}
	return s[start:end]
}
