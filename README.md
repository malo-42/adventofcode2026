# Advent of Code 2026

[Advent of Code 2026](https://adventofcode.com/2026)

Les fichiers d'input ne sont pas suivis par git (`inputs/` est ignoré).

## Usage

1. Placer l'input dans `inputs/` (ex. `inputs/01.txt`).
2. Lancer un ou plusieurs jours :
   ```bash
   make 1
   make 1 2 3
   ```
3. Préparer un nouveau jour (crée le package, les tests et l'enregistre dans `internal/days/days.go`) :
   ```bash
   make new 5      # ou : make new N=5
   ```
4. Qualité : `make fmt`, `make vet`, `make test`, ou `make check` pour tout enchaîner.

## Structure

```
cmd/main.go            point d'entrée (--day=N)
internal/days/days.go  registre des jours + lecture de l'input + Run(n)
internal/util/         helpers de parsing (Lines, Text)
internal/dayNN/
    dayNN.go           helpers partagés entre les deux parties
    part1.go           func Part1(input string) (int, error)
    part2.go           func Part2(input string) (int, error)
    dayNN_test.go      tests sur les exemples du sujet
```

Chaque partie reçoit l'input sous forme de `string` : plus de lecture de fichier
dans les solveurs, ce qui les rend testables directement avec les exemples.
