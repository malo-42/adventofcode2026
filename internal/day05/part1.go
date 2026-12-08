package day05

const MaxPresses = 3

// Part1 somme les valeurs atteignables en MaxPresses appuis au plus.
func Part1(input string) (any, error) {
	return Explore(ParseButtons(input), MaxPresses, nil).Sum(), nil
}
