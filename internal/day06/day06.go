package day06

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Light struct {
	ID        int
	Connexion []int
}

type Network struct {
	Lights map[int]*Light
}

func (n *Network) isConnected(a, b int) bool {
	l, ok := n.Lights[a]
	if !ok {
		return false
	}
	for _, id := range l.Connexion {
		if id == b {
			return true
		}
	}
	return false
}

func (n *Network) Connect(a, b int) {
	if a == b || n.isConnected(a, b) {
		return
	}
	la := n.getOrCreate(a)
	lb := n.getOrCreate(b)
	la.Connexion = append(la.Connexion, b)
	lb.Connexion = append(lb.Connexion, a)
}

func (n *Network) AddConnexions(id int, others ...int) {
	n.getOrCreate(id)
	for _, o := range others {
		n.Connect(id, o)
	}
}

func ParseLights(line string) (int, []int) {
	light, others, _ := strings.Cut(line, "-")
	list_others := strings.Split(others, ",")
	a, _ := strconv.Atoi(light)
	b := make([]int, len(list_others))
	for i, o := range list_others {
		n, _ := strconv.Atoi(o)
		b[i] = n
	}
	return a, b
}

func NewNetwork() *Network {
	return &Network{Lights: map[int]*Light{}}
}

func (n *Network) getOrCreate(id int) *Light {
	l, ok := n.Lights[id]
	if !ok {
		l = &Light{ID: id}
		n.Lights[id] = l
	}
	return l
}

func Build(lines []string) *Network {
	net := NewNetwork()
	for _, line := range lines {
		id, others := ParseLights(line)
		net.AddConnexions(id, others...)
	}
	return net
}

func (n *Network) Distances(start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, v := range n.Lights[cur].Connexion {
			if _, seen := dist[v]; !seen {
				dist[v] = dist[cur] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
}

func (n *Network) Middle() int {
	size := n.Size()
	target := size - 1
	var corners []map[int]int
	for id, l := range n.Lights {
		if len(l.Connexion) == 2 {
			corners = append(corners, n.Distances(id))
		}
	}
	for id := range n.Lights {
		ok := true
		for _, d := range corners {
			if d[id] != target {
				ok = false
				break
			}
		}
		if ok {
			return id
		}
	}
	return -1
}

type Point struct {
	X int
	Y int
}

func (p Point) String() string {
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

func (n *Network) Size() int {
	return int(math.Sqrt(float64(len(n.Lights))))
}

func (n *Network) Corner() int {
	for id, l := range n.Lights {
		if len(l.Connexion) == 2 {
			return id
		}
	}
	return -1
}

func (n *Network) OppositeCorner(a int) int {
	d := n.Distances(a)
	target := n.Size() - 1
	for id, l := range n.Lights {
		if len(l.Connexion) == 2 && d[id] == target {
			return id
		}
	}
	return -1
}

func (n *Network) LocalCoords() map[int]Point {
	maxCoord := n.Size() - 1
	a := n.Corner()
	b := n.OppositeCorner(a)
	dA := n.Distances(a)
	dB := n.Distances(b)
	res := make(map[int]Point, len(n.Lights))
	for id := range n.Lights {
		x := (dA[id] - dB[id] + maxCoord) / 2
		y := (dA[id] + dB[id] - maxCoord) / 2
		res[id] = Point{x, y}
	}
	return res
}

func (p Point) Sub(q Point) Point {
	return Point{p.X - q.X, p.Y - q.Y}
}

func (p Point) Add(q Point) Point {
	return Point{p.X + q.X, p.Y + q.Y}
}

func (p Point) Mul(s int) Point {
	return Point{p.X * s, p.Y * s}
}

type Matrix [2][2]int

func Orientations() []Matrix {
	return []Matrix{
		{{1, 0}, {0, 1}},
		{{1, 0}, {0, -1}},
		{{0, 1}, {1, 0}},
		{{0, 1}, {-1, 0}},
		{{0, -1}, {1, 0}},
		{{0, -1}, {-1, 0}},
		{{-1, 0}, {0, 1}},
		{{-1, 0}, {0, -1}},
	}
}

func (m Matrix) Apply(p Point) Point {
	x := m[0][0]*p.X + m[0][1]*p.Y
	y := m[1][0]*p.X + m[1][1]*p.Y
	return Point{x, y}
}

func Scale(a, target Point) (int, bool) {
	var s int
	if a.X != 0 {
		s = target.X / a.X
	} else {
		s = target.Y / a.Y
	}
	if s <= 0 {
		return 0, false
	}
	if a.X*s != target.X || a.Y*s != target.Y {
		return 0, false
	}
	return s, true
}

func FindTransform(p1, p2, p3, q1, q2, q3 Point) (Matrix, int, bool) {
	u := p2.Sub(p1)
	U := q2.Sub(q1)
	v := p3.Sub(p1)
	V := q3.Sub(q1)
	for _, m := range Orientations() {
		s1, ok1 := Scale(m.Apply(u), U)
		s2, ok2 := Scale(m.Apply(v), V)
		if ok1 && ok2 && s1 == s2 {
			return m, s1, true
		}
	}
	return Matrix{}, 0, false
}
