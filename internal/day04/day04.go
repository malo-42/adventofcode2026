// Package day04 résout le jour 4 : retrouver la plus petite période d'un code
// barre partiellement effacé.
package day04

const Unknown = '?'

// Barcode est une suite de couleurs (un octet par couleur) dans laquelle
// Unknown marque une couleur illisible.
type Barcode string

// MinInstructions renvoie la plus petite période p telle qu'on puisse
// remplacer les Unknown pour que b[i] == b[i+p] partout. Au pire, la
// période est la longueur du code.
func (b Barcode) MinInstructions() int {
	known := b.knownPositions()
	colors := make([]byte, len(b))
	for p := 1; p < len(b); p++ {
		if b.hasPeriod(p, known, colors) {
			return p
		}
	}
	return len(b)
}

// knownPositions renvoie les indices des couleurs lisibles.
func (b Barcode) knownPositions() []int {
	var res []int
	for i := range len(b) {
		if b[i] != Unknown {
			res = append(res, i)
		}
	}
	return res
}

// hasPeriod vérifie que toutes les couleurs connues d'une même classe modulo
// p sont identiques. colors est un buffer réutilisé d'un appel à l'autre.
func (b Barcode) hasPeriod(p int, known []int, colors []byte) bool {
	clear(colors[:p])
	for _, i := range known {
		c, slot := b[i], i%p
		switch colors[slot] {
		case 0:
			colors[slot] = c
		case c:
		default:
			return false
		}
	}
	return true
}
