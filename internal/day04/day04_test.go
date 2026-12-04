package day04

import "testing"

func check(t *testing.T, fn func(string) (int, error), input string, want int) {
	t.Helper()
	if got, err := fn(input); err != nil || got != want {
		t.Fatalf("got (%d, %v), want %d", got, err, want)
	}
}

func TestPart1(t *testing.T) { check(t, Part1, "aaaa\nabab\n", 3) }
func TestPart2(t *testing.T) { check(t, Part2, "ab?b\n", 2) }
