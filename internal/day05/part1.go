package day05

func Part1(input string) (int, error) {
	boutons := createBoutons(parse(input))
	vus := map[int]bool{0: true}
	niveau := []int{0}
	for i := 0; i < 3; i++ {
		var suivant []int
		for _, v := range niveau {
			for _, b := range boutons {
				nv := b.Press(v)
				if !vus[nv] {
					vus[nv] = true
					suivant = append(suivant, nv)
				}
			}
		}
		niveau = suivant
	}
	somme := 0
	for v := range vus {
		somme += v
	}
	return somme, nil
}
