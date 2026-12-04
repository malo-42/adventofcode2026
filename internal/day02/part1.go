package day02

func distance(from, to int) int {
	d := (to - from + lenPattern) % lenPattern
	if d == 0 {
		return lenPattern
	}
	return d
}

func Part1(input string) (int, error) {
	pos, total := 0, 0
	for _, c := range parse(input) {
		next, err := colorIndex(c)
		if err != nil {
			return 0, err
		}
		total += distance(pos, next)
		pos = next
	}
	return total, nil
}
