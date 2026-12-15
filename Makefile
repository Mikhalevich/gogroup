MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
ROOT := $(dir $(MKFILE_PATH))
GOBIN ?= $(ROOT)/tools/bin

GO ?= go
GOFLAGS ?=

LINTER_NAME := golangci-lint
LINTER_VERSION := v2.16.0

.DEFAULT_GOAL := help

.PHONY: help all build test clean install-linter lint fmt \
run-example-group run-example-withcontext run-example-withlimit \

help:
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

all: build test lint

build:
	$(GO) build $(GOFLAGS) ./...

test:
	$(GO) test $(GOFLAGS) -v -cover -race ./...

bench:
	$(GO) test $(GOFLAGS) -bench=. -benchmem ./...

clean:
	$(GO) clean
	rm -f coverage.out
	rm -rf $(ROOT)/tools

install-linter:
	if [ ! -f $(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) ]; then \
		echo INSTALLING $(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) $(LINTER_VERSION) ; \
		curl -sSfL https://golangci-lint.run/install.sh  | sh -s -- -b $(GOBIN)/$(LINTER_VERSION) $(LINTER_VERSION) ; \
		echo DONE ; \
	fi

lint: install-linter
	$(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) run --config .golangci.yml

fmt: install-linter
	$(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) fmt --config .golangci.yml

run-example-group:
	$(GO) run ./examples/group

run-example-withcontext:
	$(GO) run ./examples/withcontext

run-example-withlimit:
	$(GO) run ./examples/withlimit
