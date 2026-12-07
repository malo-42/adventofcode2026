DAYS := $(shell seq 1 12)

.PHONY: $(DAYS) new registry fmt vet check help all
.DEFAULT_GOAL := help

$(DAYS):
	@$(if $(filter new,$(MAKECMDGOALS)),:,go run ./cmd --day=$@)

new:
	@N="$(or $(N),$(filter-out new,$(MAKECMDGOALS)))"; \
	if [ -z "$$N" ]; then echo "Usage : make new <numero>  (ou make new N=<numero>)"; exit 1; fi; \
	./scripts/newday.sh $$N

all:
	@for d in internal/day[0-9]*; do n=$$(echo $${d#internal/day} | sed 's/^0//'); echo "== Day $$n =="; go run ./cmd --day=$$n; done

registry:
	@./scripts/newday.sh

fmt:
	gofmt -s -w .

vet:
	go vet ./...

check: fmt vet

help:
	@echo "Usage :"
	@echo "  make <1..12>        lance un day (ex. make 3, make 1 2 3)"
	@echo "  make new <numero>   crée un nouveau day et l'enregistre"
	@echo "  make registry       régénère internal/days/registry.go"
	@echo "  make fmt|vet        outils Go"
	@echo "  make check          fmt + vet"
	@echo "  make all            lance tous les days"
