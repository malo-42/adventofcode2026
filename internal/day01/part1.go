package day01

// Part1 renvoie le produit des TopN valeurs les plus fréquentes.
func Part1(input string) (any, error) {
	return solve(input, MostFrequent)
}
