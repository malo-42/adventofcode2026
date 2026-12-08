package day02

// Part1 renvoie le coût du programme joué dans l'ordre.
func Part1(input string) (any, error) {
	program, err := ParseProgram(input)
	if err != nil {
		return nil, err
	}
	return program.Cost(), nil
}
