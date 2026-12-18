GO ?= go
CONTAINER_ENGINE ?= docker
COMPOSE := $(CONTAINER_ENGINE) compose

.PHONY: setup run test vet build fmt infra-up infra-down migrate-up migrate-down migrate-version

setup: migrate-up test vet build
	$(GO) run ./cmd/checksetup

run:
	$(GO) run ./cmd/server

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

build:
	$(GO) build -o bin/server ./cmd/server

fmt:
	$(GO) fmt ./...

lint:
	go tool golangci-lint run --fix -c .golangci.yml ./...

infra-up:
	$(COMPOSE) up -d --wait postgres redis

infra-down:
	$(COMPOSE) down

migrate-up: infra-up
	$(COMPOSE) run --rm migrate up

# Destructive: rolls back the latest migration, dropping attempts at version 1.
migrate-down: infra-up
	$(COMPOSE) run --rm migrate down 1

migrate-version: infra-up
	$(COMPOSE) run --rm migrate version
