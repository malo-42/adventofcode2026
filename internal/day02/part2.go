package day02

// Part2 renvoie le coût maximal du programme réordonné.
func Part2(input string) (any, error) {
	program, err := ParseProgram(input)
	if err != nil {
		return nil, err
	}
	return program.MaxCost(), nil
}
