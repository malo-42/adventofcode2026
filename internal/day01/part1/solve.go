package part1

import (
	"cmp"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	. "aoc/internal/util"
)

type entry struct {
	key   string
	count int
}

const (
	inputPath = "inputs/01.txt"
	n         = 3
)

func dict_occurences(items []string) map[string]int {
	dict_ := make(map[string]int, len(items))
	for _, item := range items {
		dict_[item]++
	}
	return dict_
}

func get_ntop(dict_count map[string]int, n int) []string {
	if n <= 0 || len(dict_count) == 0 {
		return []string{}
	}
	entries := make([]entry, 0, len(dict_count))
	for k, v := range dict_count {
		entries = append(entries, entry{key: k, count: v})
	}
	slices.SortFunc(entries, func(a, b entry) int {
		if c := cmp.Compare(b.count, a.count); c != 0 {
			return c
		}
		return cmp.Compare(a.key, b.key)
	})
	limit := min(n, len(entries))
	res := make([]string, limit)
	for i := range limit {
		res[i] = entries[i].key
	}
	return res
}

func Solve() (int, error) {
	lines := ReadLines(inputPath)
	dict_ := dict_occurences(lines)
	ntop := get_ntop(dict_, n)

	if len(ntop) == 0 {
		fmt.Println(0)
		return 0, fmt.Errorf("Fichier vide")
	}

	res := 1
	for _, s := range ntop {
		val, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			log.Fatalf("key non convertible en int (%q): %v", s, err)
		}
		res *= val
	}
	return res, nil
}
