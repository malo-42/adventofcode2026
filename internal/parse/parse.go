// Package parse regroupe les helpers de lecture d'input partagés par tous les jours.
//
// Les inputs arrivent sous forme de string brute : ces fonctions normalisent
// les fins de ligne (\r\n ou \n) pour que les solveurs n'aient pas à s'en soucier.
package parse

import (
	"fmt"
	"strconv"
	"strings"
)

// Lines découpe l'input en lignes, sans les \r, en ignorant le saut de ligne final.
func Lines(input string) []string {
	input = strings.ReplaceAll(input, "\r", "")
	input = strings.TrimSuffix(input, "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

// Text renvoie l'input sur une seule ligne, tous les sauts de ligne supprimés.
func Text(input string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(input)
}

// Ints convertit chaque champ en int. Les champs vides sont ignorés, ce qui
// permet de passer directement le résultat d'un strings.Split.
func Ints(fields []string) ([]int, error) {
	res := make([]int, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("entier invalide %q : %w", f, err)
		}
		res = append(res, n)
	}
	return res, nil
}
