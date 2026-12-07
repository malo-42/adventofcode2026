package day03

func Part1(input string) (any, error) {
	return ParseGrid(input).AlignedSquares(), nil
}
