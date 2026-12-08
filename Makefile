# Advent of Code 2026 — tâches courantes. Lancer `make` pour l'aide.

GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT ?= golangci-lint
DAYS := $(shell seq 1 12)
# Jours demandés sur la ligne de commande : lancés en un seul appel, pour un tableau aligné.
REQUESTED := $(filter $(DAYS),$(MAKECMDGOALS))

.DEFAULT_GOAL := help
.PHONY: $(DAYS) all new registry fmt fmt-check lint vet test cover check tools help

$(DAYS): ## make 3, make 1 2 3 : lance un ou plusieurs jours
	@$(if $(filter new,$(MAKECMDGOALS)),:,$(if $(filter $@,$(firstword $(REQUESTED))),go run ./cmd/aoc $(REQUESTED),:))

all: ## lance tous les jours enregistrés
	@go run ./cmd/aoc -all

new: ## make new 7 (ou N=7) : crée internal/day07 et l'enregistre
	@N="$(or $(N),$(filter-out new,$(MAKECMDGOALS)))"; \
	if [ -z "$$N" ]; then echo "Usage : make new <numéro> (ou make new N=<numéro>)"; exit 1; fi; \
	./scripts/newday.sh $$N

registry: ## régénère internal/days/registry.go
	@./scripts/newday.sh

fmt: ## formate le code (gofumpt + goimports)
	$(GOLANGCI_LINT) fmt ./...

fmt-check: ## échoue si un fichier n'est pas formaté
	$(GOLANGCI_LINT) fmt --diff ./...

lint: ## golangci-lint + shellcheck
	$(GOLANGCI_LINT) run ./...
	@if command -v shellcheck >/dev/null; then shellcheck scripts/*.sh; \
	else echo "shellcheck absent : scripts non vérifiés"; fi

vet: ## go vet
	go vet ./...

test: ## tests avec le détecteur de data races
	go test -race ./...

cover: ## rapport de couverture des tests dans le navigateur
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

check: fmt-check vet lint test ## tout ce que la CI vérifie

tools: ## installe golangci-lint
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

help: ## affiche cette aide
	@echo "Usage : make <cible>"
	@grep -E '^[^.#[:space:]][^:]*:.*## ' $(MAKEFILE_LIST) \
		| sed -e 's/^\$$(DAYS)/1..12/' \
		| awk 'BEGIN {FS = ":.*## "} {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'
