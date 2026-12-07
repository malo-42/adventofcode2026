package day02

func Part2(input string) (any, error) {
	program, err := ParseProgram(input)
	if err != nil {
		return nil, err
	}
	return program.MaxCost(), nil
}
