package day05

const MaxDisplay = 9999

func Part2(input string) (any, error) {
	buttons := ParseButtons(input)
	fits := func(v int) bool { return v <= MaxDisplay }
	return Sum(Explore(buttons, Unlimited, fits)), nil
}
