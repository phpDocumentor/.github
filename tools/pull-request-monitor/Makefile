GO ?= go
IMAGE ?= pull-request-monitor
BINARY ?= bin/pull-request-monitor
CONFIG ?= config.toml

.PHONY: help format test vet check build docker-build run-once clean

help:
	@printf '%s\n' \
		'format       Format Go source files' \
		'test         Run the test suite' \
		'vet          Run go vet' \
		'check        Run formatting, tests, and vet' \
		'build        Build the local binary' \
		'docker-build  Build the Docker image' \
		'run-once      Run one scan using CONFIG and GITHUB_TOKEN' \
		'clean        Remove build artifacts'

format:
	$(GO) fmt ./...

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

check: format test vet

build:
	mkdir -p $(@D)
	$(GO) build -o $(BINARY) ./cmd/pull-request-monitor

docker-build:
	docker build --tag $(IMAGE) .

run-once:
	$(GO) run ./cmd/pull-request-monitor --config $(CONFIG) --once

clean:
	rm -rf bin
