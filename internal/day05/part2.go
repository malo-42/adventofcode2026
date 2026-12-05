package day05

func Part2(input string) (int, error) {
	boutons := createBoutons(parse(input))
	vus := map[int]bool{0: true}
	niveau := []int{0}
	for len(niveau) > 0 {
		var suivant []int
		for _, v := range niveau {
			for _, b := range boutons {
				nv := b.Press(v)
				if nv > 9999 {
					continue
				}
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
