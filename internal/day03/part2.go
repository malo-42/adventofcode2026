package day03

func Part2(input string) (any, error) {
	return ParseGrid(input).AnySquares(), nil
}
