BINARY := bin/api
PKG    := ./...

.PHONY: run build test lint tidy docker-up docker-down clean

## run: start the API server
run:
	go run ./cmd/api

## build: compile the binary to bin/api
build:
	go build -o $(BINARY) ./cmd/api

## test: run all tests with race detector
test:
	go test $(PKG) -v -race -count=1

## lint: run golangci-lint
lint:
	golangci-lint run $(PKG)

## tidy: tidy and verify go modules
tidy:
	go mod tidy
	go mod verify

## docker-up: build and start all services
docker-up:
	docker compose up --build -d

## docker-down: stop and remove all services
docker-down:
	docker compose down

## clean: remove compiled binary
clean:
	rm -rf bin/
