SHELL := /bin/bash
.PHONY: help demo

help: ## show help
	@echo -e "$$(grep -hE '^\S+:.*##' $(MAKEFILE_LIST) | sed -e 's/:.*##\s*/:/' -e 's/^\(.\+\):\(.*\)/\\x1b[36m\1\\x1b[m:\2/' | column -c2 -t -s :)"

build: ## build gojira binary
	@go build -o dist/gojira

install: build
	@sudo cp dist/gojira /usr/local/bin/

tests: ## run tests
	@go test -cover ./...

demo: ## record README demos against a mock API (needs docker)
	@./demo/record.sh

fixer: ## run static analysis
	@echo "Static analysis..."
	@golangci-lint run --config .golangci.yml --concurrency 8