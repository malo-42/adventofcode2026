package parse

import (
	"slices"
	"testing"
)

func TestLines(t *testing.T) {
	tests := []struct {
		name, input string
		want        []string
	}{
		{"unix", "a\nb\n", []string{"a", "b"}},
		{"windows", "a\r\nb\r\n", []string{"a", "b"}},
		{"sans saut final", "a\nb", []string{"a", "b"}},
		{"ligne vide au milieu", "a\n\nb\n", []string{"a", "", "b"}},
		{"vide", "", nil},
		{"juste un saut", "\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Lines(tt.input); !slices.Equal(got, tt.want) {
				t.Errorf("Lines(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestText(t *testing.T) {
	if got, want := Text("ab\r\ncd\n"), "abcd"; got != want {
		t.Errorf("Text() = %q, want %q", got, want)
	}
}

func TestInts(t *testing.T) {
	got, err := Ints([]string{"1", " 2 ", "", "-3"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 2, -3}; !slices.Equal(got, want) {
		t.Errorf("Ints() = %v, want %v", got, want)
	}
	if _, err := Ints([]string{"x"}); err == nil {
		t.Error("Ints(x) : erreur attendue")
	}
}
