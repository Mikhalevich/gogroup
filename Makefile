MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
ROOT := $(dir $(MKFILE_PATH))
GOBIN ?= $(ROOT)/tools/bin
GO ?= go
GOFLAGS ?=

.DEFAULT_GOAL := help

.PHONY: help all build test clean \
run-example-group run-example-withcontext \

help:
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

all: build test

build:
	$(GO) build $(GOFLAGS) ./...

test:
	$(GO) test $(GOFLAGS) -v -cover -race ./...

clean:
	$(GO) clean
	rm -f coverage.out

run-example-group:
	$(GO) run ./examples/group

run-example-withcontext:
	$(GO) run ./examples/withcontext
