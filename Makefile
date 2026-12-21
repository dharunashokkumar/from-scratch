# from-scratch: common tasks. `make help` lists them.
VERSION  ?= $(shell git describe --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X main.version=$(VERSION)
GO       ?= go
COMPOSE  ?= docker compose -f deploy/docker-compose.yml
CONTENT  ?= content

# Defaults for run-local / migrate (override on the command line or in env).
FS_DATABASE_URL ?= postgres://fromscratch:fromscratch@127.0.0.1:5432/fromscratch?sslmode=disable
FS_BASE_URL     ?= http://localhost:8080
export FS_DATABASE_URL FS_BASE_URL

.PHONY: help build test test-pg vet fmt run run-local migrate validate-content clean

help: ## list targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'

build: ## build bin/fromscratch-server and bin/fromscratch
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/fromscratch-server ./backend/cmd/server
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/fromscratch ./cli/cmd/fromscratch

test: ## go test ./... (pg tests skip without a database)
	$(GO) test ./...

test-pg: ## go test with Postgres: FS_TEST_DATABASE_URL=postgres://... make test-pg
	@test -n "$(FS_TEST_DATABASE_URL)" || { echo "set FS_TEST_DATABASE_URL"; exit 1; }
	FS_TEST_DATABASE_URL="$(FS_TEST_DATABASE_URL)" $(GO) test -count=1 ./...

vet: ## go vet ./...
	$(GO) vet ./...

fmt: ## gofmt -w on all Go files
	gofmt -w backend cli ui

run: ## Postgres + server in Docker on :8080
	VERSION=$(VERSION) $(COMPOSE) up --build

dev: ## like run, plus live content/ and ui/ from this checkout (FS_DEV=1)
	VERSION=$(VERSION) $(COMPOSE) -f deploy/docker-compose.dev.yml up --build

run-local: ## run the server from source (needs Postgres at FS_DATABASE_URL)
	FS_CONTENT_DIR=$(CONTENT) FS_UI_DIR=ui FS_DEV=1 $(GO) run -ldflags "$(LDFLAGS)" ./backend/cmd/server serve

migrate: ## apply database migrations to FS_DATABASE_URL
	$(GO) run ./backend/cmd/server migrate

validate-content: ## check the lesson library
	$(GO) run ./backend/cmd/server validate-content $(CONTENT)

clean: ## remove build output
	rm -rf bin
