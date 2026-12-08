// Package day01 résout le jour 1 : compter les valeurs d'une liste, garder les
// TopN plus (ou moins) fréquentes et renvoyer leur produit.
package day01

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/malo-42/adventofcode2026/internal/parse"
)

const TopN = 3

// Order indique dans quel sens classer les valeurs par fréquence.
type Order int

const (
	MostFrequent Order = iota
	LeastFrequent
)

// Counter associe chaque valeur à son nombre d'occurrences.
type Counter map[string]int

// NewCounter compte les occurrences de chaque élément.
func NewCounter(items []string) Counter {
	c := make(Counter, len(items))
	for _, item := range items {
		c[item]++
	}
	return c
}

// Ranked renvoie les n premières valeurs classées par fréquence selon order.
// Les ex aequo sont départagés par ordre lexicographique, pour un résultat
// déterministe.
func (c Counter) Ranked(n int, order Order) []string {
	keys := slices.SortedFunc(maps.Keys(c), func(a, b string) int {
		byCount := cmp.Compare(c[a], c[b])
		if order == MostFrequent {
			byCount = -byCount
		}
		return cmp.Or(byCount, cmp.Compare(a, b))
	})
	return keys[:min(max(n, 0), len(keys))]
}

// Product convertit chaque valeur en entier et renvoie leur produit.
func Product(values []string) (int, error) {
	if len(values) == 0 {
		return 0, errors.New("aucune valeur à multiplier")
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

// solve est commun aux deux parties, qui ne diffèrent que par l'ordre de tri.
func solve(input string, order Order) (any, error) {
	return Product(NewCounter(parse.Lines(input)).Ranked(TopN, order))
}
