package day04

const unknown = '?'

func knownPositions(barcode string) []int {
	var res []int
	for i := 0; i < len(barcode); i++ {
		if barcode[i] != unknown {
			res = append(res, i)
		}
	}
	return res
}

func isCompatible(barcode string, known []int, p int, colors []byte) bool {
	clear(colors[:p])
	for _, i := range known {
		c, r := barcode[i], i%p
		if colors[r] == 0 {
			colors[r] = c
		} else if colors[r] != c {
			return false
		}
	}
	return true
}

func minInstructions(barcode string) int {
	known := knownPositions(barcode)
	colors := make([]byte, len(barcode))
	for p := 1; p < len(barcode); p++ {
		if isCompatible(barcode, known, p, colors) {
			return p
		}
	}
	return len(barcode)
}
