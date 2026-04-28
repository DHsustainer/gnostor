.PHONY: build clean test install

BINARY_NAME=mnemos
VERSION?=0.1.0
BUILD_DIR=./bin
GOOS?=linux
GOARCH?=amd64

build:
	CGO_ENABLED=0 go build -ldflags="-s -w -X main.Version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/mnemos

build-linux:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/mnemos

build-darwin:
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/mnemos
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/mnemos

build-windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/mnemos

build-all: build-linux build-darwin build-windows

test:
	go test -v -race ./...

clean:
	rm -rf $(BUILD_DIR)
	go clean

install: build
	cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

run:
	go run ./cmd/mnemos

deps:
	go mod download
	go mod tidy

fmt:
	go fmt ./...

lint:
	golangci-lint run

.PHONY: cross-compile
cross-compile: build-all
	@echo "Cross-compilation complete. Binaries in $(BUILD_DIR)/"
