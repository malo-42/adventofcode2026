package day06

import (
	"testing"

	"github.com/malo-42/adventofcode2026/internal/aoctest"
)

// Grille 3x3 :
//
//	1 2 3
//	4 5 6
//	7 8 9
const grid3 = "1-2,4\n2-3,5\n3-6\n4-5,7\n5-6,8\n6-9\n7-8\n8-9\n"

func TestNetwork(t *testing.T) {
	net, err := Build([]string{"1-2,2,1", "2-3"})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(net[1]); got != 1 {
		t.Errorf("doublons et boucles doivent être ignorés : 1 a %d voisins", got)
	}
	if d := net.Distances(1)[3]; d != 2 {
		t.Errorf("distance 1 -> 3 = %d, want 2", d)
	}
}

func TestParseLineError(t *testing.T) {
	for _, line := range []string{"x-1", "1-2,y"} {
		if _, _, err := ParseLine(line); err == nil {
			t.Errorf("ParseLine(%q) : erreur attendue", line)
		}
	}
}

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1, aoctest.Case{Name: "3x3", Input: grid3, Want: 5})
}

func TestLocalCoords(t *testing.T) {
	net, err := Build([]string{"1-2,4", "2-3,5", "3-6", "4-5,7", "5-6,8", "6-9", "7-8", "8-9"})
	if err != nil {
		t.Fatal(err)
	}
	local, err := net.LocalCoords()
	if err != nil {
		t.Fatal(err)
	}
	// Le coin 1 est l'origine ; les distances de Manhattan sont conservées.
	if local[1] != (Point{0, 0}) || local[5] != (Point{1, 1}) || local[9] != (Point{2, 2}) {
		t.Errorf("coordonnées inattendues : %v", local)
	}
}

func TestFindTransform(t *testing.T) {
	want := Transform{M: Matrix{{0, -1}, {1, 0}}, S: 2}
	src := [3]Point{{0, 0}, {1, 0}, {0, 1}}
	var dst [3]Point
	offset := Point{10, 10}
	for i, p := range src {
		dst[i] = offset.Add(want.Apply(p))
	}
	got, ok := FindTransform(src, dst)
	if !ok || got != want {
		t.Errorf("FindTransform = %v, %v ; want %v", got, ok, want)
	}
	if _, ok := FindTransform(src, [3]Point{{0, 0}, {1, 0}, {1, 1}}); ok {
		t.Error("aucune transformation ne devrait convenir")
	}
}

func TestScale(t *testing.T) {
	if _, ok := Scale(Point{}, Point{1, 1}); ok {
		t.Error("Scale avec un vecteur nul doit échouer")
	}
	if s, ok := Scale(Point{0, 2}, Point{0, 6}); !ok || s != 3 {
		t.Errorf("Scale = %d, %v ; want 3, true", s, ok)
	}
}
