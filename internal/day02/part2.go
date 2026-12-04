package day02

func Part2(input string) (int, error) {
	program := parse(input)

	var counts [lenPattern]int
	for _, c := range program {
		i, err := colorIndex(c)
		if err != nil {
			return 0, err
		}
		counts[i]++
	}

	pos, total := 0, 0
	for range len(program) {
		for d := lenPattern; d >= 1; d-- {
			c := (pos + d) % lenPattern
			if counts[c] > 0 {
				counts[c]--
				total += d
				pos = c
				break
			}
		}
	}
	return total, nil
}
