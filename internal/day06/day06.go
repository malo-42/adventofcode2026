package day06

import (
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

func (n *Network) MostNeighbors() (int, int) {
	bestID, bestCount := -1, -1
	for id, l := range n.Lights {
		if len(l.Connexion) > bestCount {
			bestID, bestCount = id, len(l.Connexion)
		}
	}
	return bestID, bestCount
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
	size := int(math.Sqrt(float64(len(n.Lights))))
	half := size - 1
	var corners []map[int]int
	for id, l := range n.Lights {
		if len(l.Connexion) == 2 {
			corners = append(corners, n.Distances(id))
		}
	}
	for id := range n.Lights {
		ok := true
		for _, d := range corners {
			if d[id] != half {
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
