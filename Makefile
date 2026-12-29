BINARY  := codeperminute
MODULE  := github.com/nightails/codeperminute
VERSION ?= dev
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(MODULE)/cmd.version=$(VERSION) \
           -X $(MODULE)/cmd.commit=$(COMMIT) \
           -X $(MODULE)/cmd.date=$(DATE)

.PHONY: build run test vet lint generate migrate clean

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

generate:
	go tool sqlc generate

migrate:
	go run . db migrate up

clean:
	rm -rf bin dist
