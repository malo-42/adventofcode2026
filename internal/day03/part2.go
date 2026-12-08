package day03

// Part2 compte les carrés de toute orientation.
func Part2(input string) (any, error) {
	return ParseGrid(input).AnySquares(), nil
}
