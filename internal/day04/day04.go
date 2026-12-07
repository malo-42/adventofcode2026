package day04

const Unknown = '?'

type Barcode string

func (b Barcode) knownPositions() []int {
	var res []int
	for i := range len(b) {
		if b[i] != Unknown {
			res = append(res, i)
		}
	}
	return res
}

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
