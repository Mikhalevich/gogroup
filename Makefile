MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
ROOT := $(dir $(MKFILE_PATH))
GOBIN ?= $(ROOT)/tools/bin

GO ?= go
GOFLAGS ?=

LINTER_NAME := golangci-lint
LINTER_VERSION := v2.16.0

.DEFAULT_GOAL := help

.PHONY: help all build test bench clean install-linter lint fmt \
run-example-group run-example-withcontext run-example-withlimit \
run-example-firsterror run-example-firsterrornocallback

help: ## Show this help message
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*##/ {printf "  \033[36m%-24s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

all: build test lint ## Build, test and lint

build: ## Build all packages
	$(GO) build $(GOFLAGS) ./...

test: ## Run tests with race detector and coverage
	$(GO) test $(GOFLAGS) -cover -race ./...

bench: ## Run benchmarks
	$(GO) test $(GOFLAGS) -bench=. -benchmem ./...

clean: ## Remove build cache, coverage file and tools directory
	$(GO) clean
	rm -f coverage.out
	rm -rf $(ROOT)/tools

install-linter: ## Install golangci-lint into tools/bin
	if [ ! -f $(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) ]; then \
		echo INSTALLING $(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) $(LINTER_VERSION) ; \
		curl -sSfL https://golangci-lint.run/install.sh  | sh -s -- -b $(GOBIN)/$(LINTER_VERSION) $(LINTER_VERSION) ; \
		echo DONE ; \
	fi

lint: install-linter ## Run golangci-lint
	$(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) run --config .golangci.yml

fmt: install-linter ## Format code with golangci-lint
	$(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) fmt --config .golangci.yml

run-example-group: ## Run the examples/group example
	$(GO) run ./examples/group

run-example-withcontext: ## Run the examples/withcontext example
	$(GO) run ./examples/withcontext

run-example-withlimit: ## Run the examples/withlimit example
	$(GO) run ./examples/withlimit

run-example-firsterror: ## Run the examples/firsterror example
	$(GO) run ./examples/firsterror

run-example-firsterrornocallback: ## Run the examples/firsterrornocallback example
	$(GO) run ./examples/firsterrornocallback
