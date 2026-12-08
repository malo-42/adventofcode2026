package day06

import (
	"errors"
	"fmt"

	"github.com/malo-42/adventofcode2026/internal/parse"
)

// Données de l'énoncé : position réelle de trois lumières repères, et la
// lumière dont on cherche la position.
var anchors = [3]struct {
	ID  int
	Pos Point
}{
	{1, Point{47, 30}},
	{2, Point{29, 59}},
	{3, Point{56, 35}},
}

const target = 2026

// Part2 renvoie la position réelle de la lumière target. On calcule des
// coordonnées locales, on cherche la transformation qui place les repères au
// bon endroit, puis on l'applique à target.
func Part2(input string) (any, error) {
	net, err := Build(parse.Lines(input))
	if err != nil {
		return nil, err
	}
	local, err := net.LocalCoords()
	if err != nil {
		return nil, err
	}

	var src, dst [3]Point
	for i, a := range anchors {
		p, ok := local[a.ID]
		if !ok {
			return nil, fmt.Errorf("lumière repère %d absente du réseau", a.ID)
		}
		src[i], dst[i] = p, a.Pos
	}
	t, ok := FindTransform(src, dst)
	if !ok {
		return nil, errors.New("aucune orientation ne correspond aux repères")
	}

	p, ok := local[target]
	if !ok {
		return nil, fmt.Errorf("lumière %d absente du réseau", target)
	}
	return dst[0].Add(t.Apply(p.Sub(src[0]))), nil
}
