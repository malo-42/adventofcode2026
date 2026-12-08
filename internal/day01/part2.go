package day01

// Part2 renvoie le produit des TopN valeurs les moins fréquentes.
func Part2(input string) (any, error) {
	return solve(input, LeastFrequent)
}
