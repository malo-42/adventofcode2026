# 🎄 Advent of Code 2026

[![CI](https://github.com/malo-42/adventofcode2026/actions/workflows/ci.yml/badge.svg)](https://github.com/malo-42/adventofcode2026/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)

Mes solutions de l'[Advent of Code 2026](https://adventofcode.com/2026) en Go,
sans aucune dépendance externe : seulement la bibliothèque standard.

```console
$ make all
Day 01  │ Star 1 : 30     64µs   │ Star 2 : 8200   53µs
Day 02  │ Star 1 : 10496  44µs   │ Star 2 : 17995  46µs
...
```

## Démarrage rapide

```bash
make new 7        # crée internal/day07 (modèle, part1, part2, test) + inputs/07.txt
$EDITOR inputs/07.txt   # colle ton input (les inputs ne sont pas versionnés)
make 7            # lance le jour 7
make 1 2 3        # plusieurs jours, dans un même tableau
make all          # tous les jours
```

Le binaire peut aussi être appelé directement :

```bash
go run ./cmd/aoc 3                     # jour 3 avec inputs/03.txt
go run ./cmd/aoc -input ex.txt 3       # jour 3 sur l'exemple de l'énoncé
go run ./cmd/aoc -all
```

## Qualité

| Commande         | Rôle                                                        |
| ---------------- | ----------------------------------------------------------- |
| `make fmt`       | formate le code (gofumpt + goimports)                       |
| `make lint`      | golangci-lint (revive, staticcheck, gosec…) + shellcheck    |
| `make test`      | tests unitaires avec le détecteur de data races             |
| `make cover`     | rapport de couverture dans le navigateur                    |
| `make check`     | tout ce que la CI vérifie, à lancer avant chaque push       |
| `make tools`     | installe la version de golangci-lint utilisée par la CI     |

La CI (GitHub Actions) vérifie le formatage, le lint, les scripts, que le
registre généré est à jour, et lance les tests à chaque push.

## Architecture

```
cmd/aoc/               point d'entrée : arguments, tableau des résultats
internal/days/         Solver, Day, exécution chronométrée des deux parties
internal/days/registry.go   GÉNÉRÉ : jour -> solveurs (ne pas éditer)
internal/answer/       mise en forme des réponses (any -> texte)
internal/aoctest/      helper pour tester les solveurs sur les exemples
internal/parse/        lecture de l'input (Lines, Text, Ints)
internal/dayNN/
    dayNN.go           le modèle : types, parsing, méthodes
    part1.go           func Part1(input string) (any, error)
    part2.go           func Part2(input string) (any, error)
    dayNN_test.go      tests sur les exemples de l'énoncé
scripts/newday.sh      générateur de jours et du registre (make new / make registry)
```

## Conventions

- **Un modèle par jour.** `dayNN.go` décrit le problème avec des types nommés
  (`Grid`, `Barcode`, `Network`…) et leurs méthodes. `part1.go` et `part2.go`
  restent courts : parser, appeler une méthode, renvoyer le résultat.
- **Des solveurs purs.** Ils reçoivent l'input en `string` et ne lisent aucun
  fichier, ce qui les rend triviaux à tester.
- **Des réponses de n'importe quel type.** Un solveur renvoie `any` :
  - un `int` ou une `string` sont affichés tels quels ;
  - un type avec une méthode `String()` (ex. `Point` -> `"x,y"`) utilise celle-ci ;
  - un slice ou un `answer.Tuple{a, b}` est affiché `a,b` ;
  - `nil` signifie « pas encore résolu » et s'affiche `—`.
- **Des parties indépendantes.** Une erreur ou une panique dans une partie est
  signalée sans empêcher l'autre partie ni les autres jours de tourner.
- **Un registre généré.** `internal/days/registry.go` est reconstruit à partir
  des dossiers `internal/dayNN`. Après une création ou suppression à la main :
  `make registry` (ou `go generate ./...`).

## Tester un jour sur l'exemple de l'énoncé

`make new` génère `dayNN_test.go`. Il suffit d'y coller l'exemple et la
réponse attendue :

```go
const example = `...`

func TestPart1(t *testing.T) {
	aoctest.Run(t, Part1, aoctest.Case{Name: "exemple", Input: example, Want: 142})
}
```

```bash
go test ./internal/day07/
```
