.DEFAULT_GOAL := help

CLI := ./mlv-eval

CONFIG ?= examples/image2meta/mlv-eval.yaml
REPORTS ?= data/private/reports
TRIALS ?= 3
SPLIT ?= regression
MODE ?= $(if $(filter examples/%,$(CONFIG)),fixture,independent)
REPORT = $(REPORTS)/$@.json

.PHONY: help
help: ## List available commands
	@printf 'mlv-eval\n'
	@awk -F '## ' '\
		/^##@ / { printf "\n%s\n", substr($$0, 5) } \
		/^[a-z-]+:.*## / { split($$1, target, ":"); printf "  make %-14s %s\n", target[1], $$2 } \
	' Makefile

##@ Getting started
.PHONY: demo examples

demo: build ## Find a regression in two synthetic support reports
	@$(CLI) diff demo/baseline.json demo/candidate.json

examples: build ## Run the bundled detection, ranking and extraction suites
	@set -e; for config in examples/*/mlv-eval.yaml; do \
		echo "== $$config"; \
		$(CLI) run -c "$$config"; \
	done

##@ Evaluation
.PHONY: run baseline candidate diff

run: build ## Score one project with CONFIG=path/to/mlv-eval.yaml
	@$(CLI) run -c "$(CONFIG)" $(FLAGS)

baseline: build  ## Record the current target with DATASET=<revision>
candidate: build ## Record the new target with the same DATASET

# A failed gate (1) still produces a report. A run error (2) does not.
baseline candidate:
	@test -n "$(DATASET)" || { echo "Set DATASET to the dataset revision." >&2; exit 2; }
	@mkdir -p "$(REPORTS)"
	@test ! -e "$(REPORT)" || { echo "Report exists. Set REPORTS to a fresh directory." >&2; exit 2; }
	@set -C; status=0; \
		report=$$($(CLI) run -c "$(CONFIG)" -trials "$(TRIALS)" -name "$@" \
			-dataset "$(DATASET)" -split "$(SPLIT)" -mode "$(MODE)") || status=$$?; \
		[ "$$status" -le 1 ] || exit "$$status"; \
		printf '%s\n' "$$report" > "$(REPORT)" || exit 2; \
		echo "Saved $(REPORT)"; \
		exit "$$status"

diff: build ## Compare the saved baseline and candidate
	@$(CLI) diff "$(REPORTS)/baseline.json" "$(REPORTS)/candidate.json"

##@ Development
.PHONY: build test lint hooks demo-gif

build: ## Build the local executable
	@go build -o $(CLI) ./cmd/mlv-eval

test: ## Run Go tests with race detection
	go test ./... -race -count=1

lint: ## Check formatting and run vet and golangci-lint
	gofmt -l .
	go vet ./...
	golangci-lint run ./...

hooks: ## Enable the repository's pre-commit checks
	git config core.hooksPath .githooks
	@echo "Hooks enabled. Add private terms to .private-terms, one per line."

demo-gif: ## Record the demo with VHS
	vhs assets/demo.tape
