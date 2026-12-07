package day01

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"aoc/internal/util"
)

const TopN = 3

type Order int

const (
	MostFrequent Order = iota
	LeastFrequent
)

type Counter map[string]int

func NewCounter(items []string) Counter {
	c := make(Counter, len(items))
	for _, item := range items {
		c[item]++
	}
	return c
}

func (c Counter) Ranked(n int, order Order) []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if c[a] != c[b] {
			if order == MostFrequent {
				return cmp.Compare(c[b], c[a])
			}
			return cmp.Compare(c[a], c[b])
		}
		return cmp.Compare(a, b)
	})
	return keys[:max(0, min(n, len(keys)))]
}

func Product(values []string) (int, error) {
	if len(values) == 0 {
		return 0, errors.New("fichier vide")
	}
	res := 1
	for _, v := range values {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, fmt.Errorf("valeur non convertible en int (%q) : %w", v, err)
		}
		res *= n
	}
	return res, nil
}

func solve(input string, order Order) (any, error) {
	counter := NewCounter(util.Lines(input))
	res, err := Product(counter.Ranked(TopN, order))
	if err != nil {
		return nil, err
	}
	return res, nil
}
