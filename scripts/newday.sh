#!/usr/bin/env bash
set -euo pipefail

MAX_DAY=12
REGISTRY="internal/days/registry.go"

cd "$(dirname "$0")/.."

die() {
	echo "x $*" >&2
	exit 1
}

render() { sed "s/__PAD__/$1/g"; }

create_day() {
	local num pad dir

	[[ $1 =~ ^[0-9]+$ ]] || die "'$1' n'est pas un numéro de jour valide"
	num=$((10#$1))
	((num >= 1 && num <= MAX_DAY)) || die "jour $num hors limites (1..$MAX_DAY)"

	pad=$(printf '%02d' "$num")
	dir="internal/day$pad"

	if [ -d "$dir" ]; then
		echo "= $dir existe déjà, ignoré"
		return
	fi
	mkdir -p "$dir" inputs

	render "$pad" >"$dir/day$pad.go" <<'EOF'
package day__PAD__
EOF

	render "$pad" >"$dir/part1.go" <<'EOF'
package day__PAD__

func Part1(input string) (any, error) {
	return nil, nil
}
EOF

	render "$pad" >"$dir/part2.go" <<'EOF'
package day__PAD__

func Part2(input string) (any, error) {
	return nil, nil
}
EOF

	[ -f "inputs/$pad.txt" ] || : >"inputs/$pad.txt"
	echo "+ $dir  (+ inputs/$pad.txt)"
}

generate_registry() {
	local dirs=() d pad
	for d in internal/day[0-9][0-9]; do
		[ -d "$d" ] && dirs+=("${d#internal/day}")
	done

	{
		echo "package days"
		echo
		if ((${#dirs[@]} > 0)); then
			echo "import ("
			for pad in "${dirs[@]}"; do
				echo "	\"aoc/internal/day$pad\""
			done
			echo ")"
			echo
		fi
		echo "var registry = map[int]Day{"
		for pad in "${dirs[@]}"; do
			echo "	$((10#$pad)): {Part1: day$pad.Part1, Part2: day$pad.Part2},"
		done
		echo "}"
	} >"$REGISTRY"

	echo "~ $REGISTRY régénéré (${#dirs[@]} jours)"
}

for d in "$@"; do
	create_day "$d"
done
generate_registry
