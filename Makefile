SHELL := /bin/bash
GO := go
BINARY_NAME := cgroupv2_exporter

.PHONE: all
all: clean format build

.PHONY: build
build:
	@$(GO) build -ldflags="-s -w -linkmode=external" -o $(BINARY_NAME)

.PHONY: clean
clean:
	@rm -f $(BINARY_NAME)

.PHONY: run
run: clean $(GOFILES)
	@$(GO) run

.PHONY: format
format:
	@$(GO) mod tidy
	@$(GO) fmt
