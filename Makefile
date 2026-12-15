.PHONY: help build demo examples run baseline candidate diff test lint hooks demo-gif

CONFIG ?= examples/image2meta/mlv-eval.yaml
REPORTS ?= data/private/reports
TRIALS ?= 3
SPLIT ?= regression
MODE ?= $(if $(filter examples/%,$(CONFIG)),fixture,independent)

help:
	@echo "make demo        Compare two synthetic support reports"
	@echo "make examples    Score all three bundled examples"
	@echo "make run         Score one project (CONFIG=path/to/mlv-eval.yaml)"
	@echo "make baseline    Save repeated trials (CONFIG=... DATASET=revision)"
	@echo "make candidate   Repeat after changing the target"
	@echo "make diff        Compare the saved trials"
	@echo "make build       Build the local executable"
	@echo "make test        Run the Go tests with race detection"
	@echo "make lint        Check formatting, vet and lint"

build:
	@go build -o ./mlv-eval ./cmd/mlv-eval

demo: build
	@./mlv-eval diff demo/baseline.json demo/candidate.json

examples: build
	@set -e; for config in examples/*/mlv-eval.yaml; do \
		echo "== $$config"; ./mlv-eval run -c "$$config"; \
	done

run: build
	@./mlv-eval run -c "$(CONFIG)" $(FLAGS)

baseline candidate: build
	@test -n "$(DATASET)" || { echo "Set DATASET to the dataset revision." >&2; exit 2; }
	@mkdir -p "$(REPORTS)"
	@test ! -e "$(REPORTS)/$@.json" || { echo "Report exists. Set REPORTS to a fresh directory." >&2; exit 2; }
	@set -C; status=0; report=$$(./mlv-eval run -c "$(CONFIG)" -trials "$(TRIALS)" \
		-name "$@" -dataset "$(DATASET)" -split "$(SPLIT)" -mode "$(MODE)") || status=$$?; \
		[ "$$status" -le 1 ] || exit "$$status"; \
		printf '%s\n' "$$report" > "$(REPORTS)/$@.json" || exit 2; \
		echo "Saved $(REPORTS)/$@.json"; exit "$$status"

diff: build
	@./mlv-eval diff "$(REPORTS)/baseline.json" "$(REPORTS)/candidate.json"

test:
	go test ./... -race -count=1

lint:
	gofmt -l .
	go vet ./...
	golangci-lint run ./...

hooks:
	git config core.hooksPath .githooks
	@echo "hooks on. put private terms, one per line, in .private-terms"

demo-gif:
	vhs assets/demo.tape
