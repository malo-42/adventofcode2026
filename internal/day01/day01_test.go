package day01

import "testing"

const example = "2\n2\n3\n3\n3\n5\n5\n7\n"

func check(t *testing.T, fn func(string) (int, error), input string, want int) {
	t.Helper()
	if got, err := fn(input); err != nil || got != want {
		t.Fatalf("got (%d, %v), want %d", got, err, want)
	}
}

func TestPart1(t *testing.T) { check(t, Part1, example, 30) }
func TestPart2(t *testing.T) { check(t, Part2, example, 70) }

func TestEmpty(t *testing.T) {
	if _, err := Part1(""); err == nil {
		t.Fatal("une erreur est attendue sur un input vide")
	}
}
