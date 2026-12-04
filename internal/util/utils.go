package util

import "strings"

func Lines(input string) []string {
	lines := strings.Split(strings.ReplaceAll(input, "\r", ""), "\n")
	if last := len(lines) - 1; lines[last] == "" {
		lines = lines[:last]
	}
	return lines
}

func Text(input string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(input)
}
