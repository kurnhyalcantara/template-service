BINARY_NAME=template-service

TOPDIR=$(PWD)
DOCKERCMD=docker
DOCKER_IMAGE=$(BINARY_NAME):latest

.PHONY: build run test lint fmt tidy config docker-build docker-run clean

## build: Compile the binary
build:
	@echo "Building $(BINARY_NAME)..."
	go build \
		-buildmode=pie \
		-ldflags="-s -w" \
		-o bin/$(BINARY_NAME) ./cmd/server
	@echo "Build done: bin/$(BINARY_NAME)"

## run: Run locally (requires .env)
run:
	go run ./cmd/server

## test: Run all tests with race detector
test:
	go test -race -count=1 ./...

## test-cover: Run tests with coverage report
test-cover:
	go test -race -count=1 -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## fmt: Format all Go source files
fmt:
	gofmt -w .

## tidy: Sync go.mod and go.sum
tidy:
	go mod tidy

## docker-build: Build Docker image
docker-build:
	$(DOCKERCMD) build \
		-t $(DOCKER_IMAGE) .

## docker-run: Run Docker container (reads .env)
docker-run:
	$(DOCKERCMD) run --rm --env-file .env -p 9090:9090 $(DOCKER_IMAGE)

## config: Generate .env configuration template
config:
	go run ./cmd/server config

## clean: Remove build artifacts
clean:
	rm -rf bin/ coverage.out coverage.html

## help: Print this help
help:
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
