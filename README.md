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
3. Préparer un nouveau jour :
   ```bash
   make new 7      # ou : make new N=7, ou : ./scripts/newday.sh 7
   ```
   Ça crée `internal/day07/` (modèle, part1, part2), `inputs/07.txt`,
   et régénère `internal/days/registry.go`. Il ne reste plus qu'à coder.
4. Qualité : `make fmt`, `make vet`, ou `make check` pour les deux.

## Structure

```
cmd/main.go                point d'entrée (--day=N)
scripts/newday.sh          seul générateur de jours (utilisé par make new)
internal/days/days.go      types Day/Solver + lecture de l'input + Run(n)
internal/days/registry.go  GÉNÉRÉ : table jour -> solveurs (ne pas éditer)
internal/util/             helpers de parsing (Lines, Text)
internal/dayNN/
    dayNN.go               le modèle : types, parsing, méthodes partagées
    part1.go               func Part1(input string) (any, error)
    part2.go               func Part2(input string) (any, error)
```

## Conventions

- `dayNN.go` décrit le problème avec des types nommés (`Grid`, `Barcode`,
  `Network`...) et leurs méthodes. `part1.go` / `part2.go` restent courts :
  parser, appeler une méthode, renvoyer le résultat.
- Les solveurs reçoivent l'input en `string` : aucune lecture de fichier.
- Ils renvoient `any` : un `int`, une `string`, un `Point`... tout ce que `fmt` sait afficher
  avec `%v`. Pour un type à toi, ajoute une méthode `String()` pour choisir l'affichage.
- Le registre est reconstruit à partir des dossiers `internal/dayNN`
  existants. Si tu crées ou supprimes un dossier à la main, lance `make registry`.
