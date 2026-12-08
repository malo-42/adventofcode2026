package day03

// Part1 compte les carrés alignés sur les axes.
func Part1(input string) (any, error) {
	return ParseGrid(input).AlignedSquares(), nil
}
