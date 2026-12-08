package days

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSolve(t *testing.T) {
	boom := errors.New("boom")
	d := Day{
		Part1: func(string) (any, error) { return nil, boom },
		Part2: func(in string) (any, error) { return len(in), nil },
	}
	parts := d.Solve("abc")
	if !errors.Is(parts[0].Err, boom) {
		t.Errorf("part 1 : err = %v, want %v", parts[0].Err, boom)
	}
	if parts[1].Err != nil || parts[1].Answer != 3 {
		t.Errorf("part 2 = %+v, want 3", parts[1])
	}
}

func TestSolveRecoversPanic(t *testing.T) {
	d := Day{Part1: func(string) (any, error) { panic("oups") }}
	if p := d.Solve("x")[0]; p.Err == nil {
		t.Error("une panique doit devenir une erreur")
	}
}

func TestLookup(t *testing.T) {
	if _, err := Lookup(-1); !errors.Is(err, ErrUnknownDay) {
		t.Errorf("Lookup(-1) : err = %v, want ErrUnknownDay", err)
	}
	for _, n := range All() {
		if _, err := Lookup(n); err != nil {
			t.Errorf("Lookup(%d) : %v", n, err)
		}
	}
	if !slices.IsSorted(All()) {
		t.Error("All() doit être trié")
	}
}

func TestLoadInput(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(empty, []byte(" \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadInput(empty); !errors.Is(err, ErrEmptyInput) {
		t.Errorf("LoadInput(vide) : err = %v, want ErrEmptyInput", err)
	}
	if _, err := LoadInput(filepath.Join(dir, "absent.txt")); err == nil {
		t.Error("LoadInput(absent) : erreur attendue")
	}
}

func TestInputPath(t *testing.T) {
	if got, want := InputPath(7), "inputs/07.txt"; got != want {
		t.Errorf("InputPath(7) = %q, want %q", got, want)
	}
}
