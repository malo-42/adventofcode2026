package day02

import "testing"

func check(t *testing.T, fn func(string) (int, error), input string, want int) {
	t.Helper()
	if got, err := fn(input); err != nil || got != want {
		t.Fatalf("got (%d, %v), want %d", got, err, want)
	}
}

func TestPart1(t *testing.T) { check(t, Part1, "oo\n", 7) }
func TestPart2(t *testing.T) { check(t, Part2, "oo\n", 7) }

func TestUnknownColor(t *testing.T) {
	if _, err := Part1("rx"); err == nil {
		t.Fatal("une erreur est attendue sur une couleur inconnue")
	}
	if _, err := Part2("rx"); err == nil {
		t.Fatal("une erreur est attendue sur une couleur inconnue")
	}
}
