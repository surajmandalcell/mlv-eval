.PHONY: test lint hooks demo demo-gif

test:
	go test ./... -race -count=1

lint:
	gofmt -l .
	go vet ./...
	golangci-lint run ./...

hooks:
	git config core.hooksPath .githooks
	@echo "hooks on. put private terms, one per line, in .private-terms"

demo:
	go install ./cmd/mlv-eval
	@for dir in examples/*/; do echo "== $$dir"; (cd $$dir && mlv-eval run); done

demo-gif:
	vhs assets/demo.tape
