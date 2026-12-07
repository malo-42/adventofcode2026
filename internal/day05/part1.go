package day05

const MaxPresses = 3

func Part1(input string) (any, error) {
	buttons := ParseButtons(input)
	return Sum(Explore(buttons, MaxPresses, nil)), nil
}
