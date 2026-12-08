package day06

import "fmt"

// Point est une position entière dans le plan.
type Point struct {
	X, Y int
}

// String affiche le point au format attendu par le site : "x,y".
func (p Point) String() string {
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

// Add renvoie p + q.
func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

// Sub renvoie p - q.
func (p Point) Sub(q Point) Point { return Point{p.X - q.X, p.Y - q.Y} }

// Mul renvoie p multiplié par le scalaire s.
func (p Point) Mul(s int) Point { return Point{p.X * s, p.Y * s} }

// Matrix est une matrice 2x2 appliquée aux points.
type Matrix [2][2]int

// Apply renvoie m × p.
func (m Matrix) Apply(p Point) Point {
	return Point{
		X: m[0][0]*p.X + m[0][1]*p.Y,
		Y: m[1][0]*p.X + m[1][1]*p.Y,
	}
}

// Orientations liste les 8 symétries du carré (4 rotations, avec ou sans miroir).
var Orientations = [...]Matrix{
	{{1, 0}, {0, 1}},
	{{1, 0}, {0, -1}},
	{{0, 1}, {1, 0}},
	{{0, 1}, {-1, 0}},
	{{0, -1}, {1, 0}},
	{{0, -1}, {-1, 0}},
	{{-1, 0}, {0, 1}},
	{{-1, 0}, {0, -1}},
}

// Scale renvoie s > 0 tel que a × s == target, s'il existe.
func Scale(a, target Point) (int, bool) {
	var s int
	switch {
	case a.X != 0:
		s = target.X / a.X
	case a.Y != 0:
		s = target.Y / a.Y
	default:
		return 0, false
	}
	if s <= 0 || a.Mul(s) != target {
		return 0, false
	}
	return s, true
}

// Transform est une similitude sans translation : orientation puis
// mise à l'échelle.
type Transform struct {
	M Matrix
	S int
}

// Apply renvoie (M × p) × S.
func (t Transform) Apply(p Point) Point {
	return t.M.Apply(p).Mul(t.S)
}

// FindTransform cherche la transformation qui envoie le triangle src sur le
// triangle dst (à translation près) : dst[i]-dst[0] == t(src[i]-src[0]).
func FindTransform(src, dst [3]Point) (Transform, bool) {
	u, U := src[1].Sub(src[0]), dst[1].Sub(dst[0])
	v, V := src[2].Sub(src[0]), dst[2].Sub(dst[0])
	for _, m := range Orientations {
		s1, ok1 := Scale(m.Apply(u), U)
		s2, ok2 := Scale(m.Apply(v), V)
		if ok1 && ok2 && s1 == s2 {
			return Transform{M: m, S: s1}, true
		}
	}
	return Transform{}, false
}
