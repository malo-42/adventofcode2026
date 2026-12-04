package main

import (
	"flag"
	"fmt"
	"os"

	"aoc/internal/days"
)

func main() {
	day := flag.Int("day", 1, "Numéro du jour")
	flag.Parse()

	star1, star2, err := days.Run(*day)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur (jour %d) : %v\n", *day, err)
		os.Exit(1)
	}

	fmt.Printf("Star1 : %d | Star2 : %d\n", star1, star2)
}
