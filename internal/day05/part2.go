package day05

const MaxDisplay = 9999

// Part2 somme toutes les valeurs atteignables sans jamais dépasser l'écran.
func Part2(input string) (any, error) {
	fits := func(v int) bool { return v <= MaxDisplay }
	return Explore(ParseButtons(input), Unlimited, fits).Sum(), nil
}
