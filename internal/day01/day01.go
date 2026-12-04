package day01

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"aoc/internal/util"
)

const topN = 3

type entry struct {
	key   string
	count int
}

func countOccurrences(items []string) map[string]int {
	counts := make(map[string]int, len(items))
	for _, item := range items {
		counts[item]++
	}
	return counts
}

func ranked(counts map[string]int, n int, mostFrequent bool) []string {
	entries := make([]entry, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, entry{key: k, count: v})
	}
	slices.SortFunc(entries, func(a, b entry) int {
		if a.count != b.count {
			if mostFrequent {
				return cmp.Compare(b.count, a.count)
			}
			return cmp.Compare(a.count, b.count)
		}
		return cmp.Compare(a.key, b.key)
	})
	n = max(0, min(n, len(entries)))
	keys := make([]string, n)
	for i := range n {
		keys[i] = entries[i].key
	}
	return keys
}

func rankedProduct(input string, mostFrequent bool) (int, error) {
	keys := ranked(countOccurrences(util.Lines(input)), topN, mostFrequent)
	if len(keys) == 0 {
		return 0, fmt.Errorf("fichier vide")
	}

	res := 1
	for _, k := range keys {
		val, err := strconv.Atoi(strings.TrimSpace(k))
		if err != nil {
			return 0, fmt.Errorf("clé non convertible en int (%q) : %w", k, err)
		}
		res *= val
	}
	return res, nil
}
