// Package day06 résout le jour 6 : un réseau de lumières câblées en grille
// carrée, dont on ne connaît que les connexions. On en retrouve le centre,
// puis la position réelle d'une lumière à partir de trois repères.
package day06

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Network est un graphe non orienté : chaque lumière pointe vers ses voisines.
type Network map[int][]int

// ParseLine lit une ligne "id-voisin,voisin,...".
func ParseLine(line string) (id int, neighbors []int, err error) {
	head, tail, _ := strings.Cut(line, "-")
	if id, err = strconv.Atoi(strings.TrimSpace(head)); err != nil {
		return 0, nil, fmt.Errorf("ligne %q : identifiant invalide : %w", line, err)
	}
	for _, f := range strings.Split(tail, ",") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		n, err := strconv.Atoi(f)
		if err != nil {
			return 0, nil, fmt.Errorf("ligne %q : voisin invalide : %w", line, err)
		}
		neighbors = append(neighbors, n)
	}
	return id, neighbors, nil
}

// Build construit le réseau à partir des lignes de l'input.
func Build(lines []string) (Network, error) {
	n := make(Network, len(lines))
	for _, line := range lines {
		id, neighbors, err := ParseLine(line)
		if err != nil {
			return nil, err
		}
		n.Add(id, neighbors...)
	}
	return n, nil
}

// Add enregistre la lumière id et la relie à chacune des autres.
func (n Network) Add(id int, others ...int) {
	if _, ok := n[id]; !ok {
		n[id] = nil
	}
	for _, o := range others {
		n.Connect(id, o)
	}
}

// Connect relie a et b dans les deux sens. Les boucles et les doublons sont
// ignorés.
func (n Network) Connect(a, b int) {
	if a == b || slices.Contains(n[a], b) {
		return
	}
	n[a] = append(n[a], b)
	n[b] = append(n[b], a)
}

// IDs renvoie les identifiants triés, pour des parcours déterministes.
func (n Network) IDs() []int {
	return slices.Sorted(maps.Keys(n))
}

// Size renvoie le côté de la grille (le réseau en compte Size² lumières).
func (n Network) Size() int {
	return int(math.Sqrt(float64(len(n))))
}

// Corners renvoie, triées, les lumières qui n'ont que deux voisines : les
// coins de la grille.
func (n Network) Corners() []int {
	var res []int
	for _, id := range n.IDs() {
		if len(n[id]) == 2 {
			res = append(res, id)
		}
	}
	return res
}

// Distances renvoie la distance (en nombre de liens) de start à chaque
// lumière atteignable, par un parcours en largeur.
func (n Network) Distances(start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, v := range n[cur] {
			if _, seen := dist[v]; !seen {
				dist[v] = dist[cur] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
}

// Middle renvoie la lumière centrale : la seule à distance Size-1 des quatre
// coins.
func (n Network) Middle() (int, error) {
	target := n.Size() - 1
	corners := n.Corners()
	fromCorners := make([]map[int]int, len(corners))
	for i, c := range corners {
		fromCorners[i] = n.Distances(c)
	}
	for _, id := range n.IDs() {
		if !slices.ContainsFunc(fromCorners, func(d map[int]int) bool { return d[id] != target }) {
			return id, nil
		}
	}
	return 0, errors.New("aucune lumière centrale")
}

// LocalCoords donne à chaque lumière des coordonnées dans un repère arbitraire
// de la grille : l'origine est un coin A et l'axe X va vers un coin voisin B.
//
// Pour une lumière en (x, y) : dA = x + y et dB = (Size-1-x) + y, d'où
// x = (dA - dB + Size-1) / 2 et y = (dA + dB - (Size-1)) / 2.
func (n Network) LocalCoords() (map[int]Point, error) {
	side := n.Size() - 1
	corners := n.Corners()
	if len(corners) == 0 {
		return nil, errors.New("aucun coin trouvé")
	}
	a := corners[0]
	dA := n.Distances(a)
	i := slices.IndexFunc(corners, func(c int) bool { return dA[c] == side })
	if i < 0 {
		return nil, fmt.Errorf("aucun coin voisin de %d", a)
	}
	dB := n.Distances(corners[i])

	res := make(map[int]Point, len(n))
	for id := range n {
		res[id] = Point{
			X: (dA[id] - dB[id] + side) / 2,
			Y: (dA[id] + dB[id] - side) / 2,
		}
	}
	return res, nil
}
