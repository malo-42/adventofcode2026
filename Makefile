DAYS := 1 2 3 4 5 6 7 8 9 10 11 12

.PHONY: $(DAYS) new test fmt vet check help
.DEFAULT_GOAL := help

$(DAYS):
	@$(if $(filter new,$(MAKECMDGOALS)),:,go run ./cmd --day=$@)

new:
	@N="$(or $(N),$(word 2,$(MAKECMDGOALS)))"; \
	if [ -z "$$N" ]; then echo "Usage: make new <numero>  (ou make new N=<numero>)"; exit 1; fi; \
	NUM=$$(echo "$$N" | sed 's/^0*//'); \
	PAD=$$(printf "%02d" "$$NUM"); \
	DIR="internal/day$$PAD"; \
	if [ -d "$$DIR" ]; then echo "$$DIR existe déjà."; exit 1; fi; \
	mkdir -p "$$DIR" inputs; \
	printf 'package day%s\n' "$$PAD" > "$$DIR/day$$PAD.go"; \
	printf 'package day%s\n\nfunc Part1(input string) (int, error) {\n\treturn 0, nil\n}\n' "$$PAD" > "$$DIR/part1.go"; \
	printf 'package day%s\n\nfunc Part2(input string) (int, error) {\n\treturn 0, nil\n}\n' "$$PAD" > "$$DIR/part2.go"; \
	printf 'package day%s\n\nimport "testing"\n\nconst example = ""\n\nfunc TestPart1(t *testing.T) {\n\tt.Skip("TODO: exemple du sujet")\n\tif got, err := Part1(example); err != nil || got != 0 {\n\t\tt.Fatalf("got (%%d, %%v)", got, err)\n\t}\n}\n\nfunc TestPart2(t *testing.T) {\n\tt.Skip("TODO: exemple du sujet")\n\tif got, err := Part2(example); err != nil || got != 0 {\n\t\tt.Fatalf("got (%%d, %%v)", got, err)\n\t}\n}\n' "$$PAD" > "$$DIR/day$$PAD""_test.go"; \
	touch "inputs/$$PAD.txt"; \
	awk -v imp="\t\"aoc/internal/day$$PAD\"" \
	    -v ent="\t$$NUM: {Part1: day$$PAD.Part1, Part2: day$$PAD.Part2}," \
	    '/\/\/ aoc:imports/ {print imp} /\/\/ aoc:days/ {print ent} {print}' \
	    internal/days/days.go > internal/days/days.go.tmp \
	    && mv internal/days/days.go.tmp internal/days/days.go; \
	gofmt -w internal/days/days.go; \
	echo "Créé : $$DIR (+ inputs/$$PAD.txt, enregistré dans internal/days/days.go)"

test:
	go test ./...

fmt:
	gofmt -s -w .

vet:
	go vet ./...

check: fmt vet test

help:
	@echo "Usage :"
	@echo "  make <1..12>        lance un jour (ex. make 3, make 1 2 3)"
	@echo "  make new <numero>   crée et enregistre un nouveau jour"
	@echo "  make test|fmt|vet   outils Go"
	@echo "  make check          fmt + vet + test"
