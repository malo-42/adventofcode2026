// Package aoctest fournit des helpers pour tester les solveurs sur les
// exemples de l'énoncé, en comparant les réponses telles qu'elles s'affichent.
package aoctest

import (
	"testing"

	"github.com/malo-42/adventofcode2026/internal/answer"
)

// Case est un exemple : un input et la réponse attendue.
// Un Case dont l'Input est vide est ignoré (exemple pas encore renseigné).
type Case struct {
	Name  string
	Input string
	Want  any
}

// Run exécute solve sur chaque cas et compare answer.Format(got) à
// answer.Format(want) : Want peut donc être un int, une string, un Tuple...
func Run(t *testing.T, solve func(string) (any, error), cases ...Case) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if c.Input == "" {
				t.Skip("exemple non renseigné")
			}
			got, err := solve(c.Input)
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if g, w := answer.Format(got), answer.Format(c.Want); g != w {
				t.Errorf("got %s, want %s", g, w)
			}
		})
	}
}
