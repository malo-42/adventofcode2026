// Commande aoc exécute les solutions de l'Advent of Code 2026.
//
// Usage :
//
//	aoc [-input fichier] jour...
//	aoc -all
//
// Exemples :
//
//	go run ./cmd/aoc 3                          # jour 3 avec inputs/03.txt
//	go run ./cmd/aoc 1 2 3                      # plusieurs jours
//	go run ./cmd/aoc -all                       # tous les jours enregistrés
//	go run ./cmd/aoc -input exemple.txt 3       # jour 3 sur un autre fichier
//
// Chaque réponse est affichée avec answer.Format, quel que soit son type
// (int, string, Point, answer.Tuple...), suivie du temps d'exécution.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/malo-42/adventofcode2026/internal/answer"
	"github.com/malo-42/adventofcode2026/internal/days"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run est le vrai point d'entrée, séparé de main pour être testable.
// Il renvoie le code de sortie du programme.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aoc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage : aoc [-input fichier] jour...  |  aoc -all")
		fs.PrintDefaults()
	}
	all := fs.Bool("all", false, "lance tous les jours enregistrés")
	input := fs.String("input", "", "fichier d'input à utiliser (un seul jour)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	selected, err := selectDays(fs.Args(), *all)
	if err == nil && *input != "" && len(selected) != 1 {
		err = errors.New("-input ne s'utilise qu'avec un seul jour")
	}
	if err != nil {
		fmt.Fprintf(stderr, "aoc : %v\n", err)
		fs.Usage()
		return 2
	}

	results := make([]days.Result, 0, len(selected))
	failed := false
	for _, n := range selected {
		res, err := days.Run(n, *input)
		if err != nil {
			fmt.Fprintf(stderr, "Day %02d : %v\n", n, err)
			failed = true
			continue
		}
		results = append(results, res)
	}
	if report(stdout, stderr, results) {
		failed = true
	}
	if failed {
		return 1
	}
	return 0
}

// selectDays transforme les arguments positionnels (ou -all) en liste de jours.
func selectDays(args []string, all bool) ([]int, error) {
	if all {
		if len(args) > 0 {
			return nil, errors.New("-all ne prend pas de jours en argument")
		}
		return days.All(), nil
	}
	if len(args) == 0 {
		return nil, errors.New("aucun jour demandé")
	}
	selected := make([]int, 0, len(args))
	for _, a := range args {
		n, err := strconv.Atoi(a)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("jour invalide : %q", a)
		}
		selected = append(selected, n)
	}
	return selected, nil
}

// report affiche un tableau aligné des résultats, puis les réponses sur
// plusieurs lignes et les erreurs. Il renvoie true si une partie a échoué.
func report(stdout, stderr io.Writer, results []days.Result) bool {
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	var details []string
	failed := false
	for _, r := range results {
		fmt.Fprintf(tw, "Day %02d", r.Day)
		for i, p := range r.Parts {
			label := fmt.Sprintf("Day %02d · Star %d", r.Day, i+1)
			cell := answer.Format(p.Answer)
			switch {
			case p.Err != nil:
				cell = "✗ erreur"
				failed = true
				fmt.Fprintf(stderr, "%s : %v\n", label, p.Err)
			case strings.Contains(cell, "\n"):
				details = append(details, label+" :\n"+cell)
				cell = "↓ voir dessous"
			}
			fmt.Fprintf(tw, "\t│ Star %d : %s\t%s", i+1, cell, duration(p))
		}
		fmt.Fprintln(tw)
	}
	_ = tw.Flush()
	for _, d := range details {
		fmt.Fprintf(stdout, "\n%s\n", d)
	}
	return failed
}

// duration formate le temps d'exécution d'une partie, vide si elle n'a pas tourné.
func duration(p days.Part) string {
	if p.Answer == nil && p.Err == nil {
		return ""
	}
	switch d := p.Elapsed; {
	case d < time.Millisecond:
		return d.Round(time.Microsecond).String()
	case d < time.Second:
		return d.Round(10 * time.Microsecond).String()
	default:
		return d.Round(time.Millisecond).String()
	}
}
