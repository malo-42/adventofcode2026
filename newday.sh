#!/usr/bin/env bash
set -euo pipefail

MAX_DAY=12
REGISTRY="internal/days/days.go"

cd "$(dirname "$0")/.."

usage() {
	echo "Usage : scripts/new_day.sh <jour> [<jour> ...]   (1 <= jour <= $MAX_DAY)" >&2
	exit 1
}

render() { sed "s/__PAD__/$1/g"; }

create_day() {
	local num pad dir

	if ! [[ $1 =~ ^[0-9]+$ ]]; then
		echo "x '$1' n'est pas un numéro de jour valide" >&2
		return 1
	fi
	num=$((10#$1))
	if ((num < 1 || num > MAX_DAY)); then
		echo "x jour $num hors limites (1..$MAX_DAY)" >&2
		return 1
	fi

	pad=$(printf '%02d' "$num")
	dir="internal/day$pad"

	if [ -d "$dir" ]; then
		echo "= $dir existe déjà, ignoré"
		return 0
	fi
	mkdir -p "$dir" inputs

	render "$pad" > "$dir/day$pad.go" <<'EOF'
package day__PAD__
EOF

	render "$pad" > "$dir/part1.go" <<'EOF'
package day__PAD__

func Part1(input string) (int, error) {
	return 0, nil
}
EOF

	render "$pad" > "$dir/part2.go" <<'EOF'
package day__PAD__

func Part2(input string) (int, error) {
	return 0, nil
}
EOF

	render "$pad" > "$dir/day${pad}_test.go" <<'EOF'
package day__PAD__

import "testing"

const example = ""

func check(t *testing.T, fn func(string) (int, error), input string, want int) {
	t.Helper()
	if got, err := fn(input); err != nil || got != want {
		t.Fatalf("got (%d, %v), want %d", got, err, want)
	}
}

func TestPart1(t *testing.T) {
	t.Skip("TODO: exemple du sujet")
	check(t, Part1, example, 0)
}

func TestPart2(t *testing.T) {
	t.Skip("TODO: exemple du sujet")
	check(t, Part2, example, 0)
}
EOF

	[ -f "inputs/$pad.txt" ] || : > "inputs/$pad.txt"

	if ! grep -q "\"aoc/internal/day$pad\"" "$REGISTRY"; then
		awk -v imp="$(printf '\t"aoc/internal/day%s"' "$pad")" \
			-v ent="$(printf '\t%d: {Part1: day%s.Part1, Part2: day%s.Part2},' "$num" "$pad" "$pad")" \
			'/\/\/ aoc:imports/ {print imp} /\/\/ aoc:days/ {print ent} {print}' \
			"$REGISTRY" > "$REGISTRY.tmp"
		mv "$REGISTRY.tmp" "$REGISTRY"
	fi

	echo "+ $dir  (+ inputs/$pad.txt, enregistré dans $REGISTRY)"
}

[ $# -ge 1 ] || usage
if [ ! -f "$REGISTRY" ] || ! grep -q '// aoc:imports' "$REGISTRY" || ! grep -q '// aoc:days' "$REGISTRY"; then
	echo "x $REGISTRY introuvable ou marqueurs '// aoc:imports' / '// aoc:days' manquants" >&2
	exit 1
fi

status=0
for d in "$@"; do
	create_day "$d" || status=1
done

if command -v gofmt >/dev/null 2>&1; then
	gofmt -w "$REGISTRY"
fi
exit "$status"
