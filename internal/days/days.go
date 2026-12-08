// Package days relie chaque jour à ses solveurs, charge les inputs et
// exécute les deux parties en mesurant leur durée.
//
// La table des jours (registry.go) est générée par scripts/newday.sh à partir
// des dossiers internal/dayNN existants : elle ne doit pas être éditée à la main.
package days

//go:generate ../../scripts/newday.sh

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
)

// Solver résout une partie d'un jour. Il reçoit l'input brut et renvoie une
// réponse de n'importe quel type (int, string, Point, answer.Tuple...).
// Une réponse nil signifie que la partie n'est pas encore résolue.
type Solver func(input string) (any, error)

// Day regroupe les deux solveurs d'un jour.
type Day struct {
	Part1, Part2 Solver
}

// Part est le résultat de l'exécution d'un solveur.
type Part struct {
	Answer  any
	Elapsed time.Duration
	Err     error
}

// Result contient les résultats des deux parties d'un jour.
type Result struct {
	Day   int
	Parts [2]Part
}

// ErrUnknownDay est renvoyée pour un jour absent du registre.
var ErrUnknownDay = errors.New("jour non géré")

// ErrEmptyInput est renvoyée quand le fichier d'input est vide.
var ErrEmptyInput = errors.New("input vide")

// Lookup renvoie les solveurs du jour n.
func Lookup(n int) (Day, error) {
	d, ok := registry[n]
	if !ok {
		return Day{}, fmt.Errorf("%w : %d (lancer : make new %d)", ErrUnknownDay, n, n)
	}
	return d, nil
}

// All renvoie, triés, les numéros de tous les jours enregistrés.
func All() []int {
	return slices.Sorted(maps.Keys(registry))
}

// InputPath renvoie le chemin conventionnel de l'input du jour n (inputs/NN.txt).
func InputPath(n int) string {
	return fmt.Sprintf("inputs/%02d.txt", n)
}

// LoadInput lit un fichier d'input et refuse les fichiers vides.
func LoadInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("%s introuvable : place ton input dedans", path)
	}
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(data)) == "" {
		return "", fmt.Errorf("%w : %s (colle ton input dedans)", ErrEmptyInput, path)
	}
	return string(data), nil
}

// Run charge l'input du jour n depuis path (ou depuis InputPath(n) si path
// est vide) puis exécute ses deux parties.
func Run(n int, path string) (Result, error) {
	d, err := Lookup(n)
	if err != nil {
		return Result{}, err
	}
	if path == "" {
		path = InputPath(n)
	}
	input, err := LoadInput(path)
	if err != nil {
		return Result{}, err
	}
	return Result{Day: n, Parts: d.Solve(input)}, nil
}

// Solve exécute les deux parties sur le même input. Les parties sont
// indépendantes : une erreur dans l'une n'empêche pas l'autre de tourner.
func (d Day) Solve(input string) [2]Part {
	return [2]Part{solve(d.Part1, input), solve(d.Part2, input)}
}

// solve exécute un solveur en mesurant sa durée et transforme une éventuelle
// panique en erreur, pour qu'un bug n'interrompe pas les autres jours.
func solve(s Solver, input string) (p Part) {
	if s == nil {
		return Part{}
	}
	start := time.Now()
	defer func() {
		p.Elapsed = time.Since(start)
		if r := recover(); r != nil {
			p = Part{Elapsed: p.Elapsed, Err: fmt.Errorf("panic : %v", r)}
		}
	}()
	p.Answer, p.Err = s(input)
	return p
}
