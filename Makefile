.PHONY: 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 new test fmt vet help

DAY_ARG := $(firstword $(filter 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25,$(MAKECMDGOALS)))
ifeq ($(DAY_ARG),)
  DAY_ARG := 1
endif

DAY_PAD := $(shell printf "%02d" "$(DAY_ARG)")

1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25:
	@if [ ! -d "internal/day$(DAY_PAD)" ]; then \
		echo "Erreur : le dossier internal/day$(DAY_PAD) n'existe pas."; \
		exit 1; \
	fi
	@go run ./cmd --day=$(DAY_ARG)

new:
	@if [ -z "$(word 2,$(MAKECMDGOALS))" ]; then \
		echo "Usage: make new <numero>"; \
		exit 1; \
	fi; \
	N=$(word 2,$(MAKECMDGOALS)); \
	PAD=$$(printf "%02d" "$$N"); \
	DIR="internal/day$$PAD"; \
	if [ -d "$$DIR" ]; then \
		echo "$$DIR existe déjà."; \
		exit 1; \
	fi; \
	mkdir -p "$$DIR/part1" "$$DIR/part2"; \
	printf "package part1\n\nfunc Solve() (int, error) {\n\treturn 0, nil\n}\n" > "$$DIR/part1/solve.go"; \
	printf "package part2\n\nfunc Solve() (int, error) {\n\treturn 0, nil\n}\n" > "$$DIR/part2/solve.go"; \
	touch "$$DIR/input.txt"; \
	printf "package day$$PAD\n\nimport \"testing\"\n\nfunc TestPlaceholder(t *testing.T) {}\n" > "$$DIR/solve_test.go"; \
	echo "Créé : $$DIR"

test:
	go test ./...

fmt:
	gofmt -s -w .

vet:
	go vet ./...

help:
	@echo "Usage: make <1..25> | make new <numero>"
