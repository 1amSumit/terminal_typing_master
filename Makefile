# TypeMaster Makefile
# Usage: make [target]

BINARY_NAME=typemaster
VERSION=1.0.0
BUILD_FLAGS=-ldflags="-X main.version=$(VERSION)"

.PHONY: all build run install uninstall clean cross-compile

## Build the binary for your current platform
build:
	go mod tidy
	go build $(BUILD_FLAGS) -o $(BINARY_NAME) .
	@echo "✅ Built: ./$(BINARY_NAME)"

## Build and run immediately (no install)
run:
	go run .

## Install to /usr/local/bin (Linux/macOS, needs sudo)
install: build
	sudo mv $(BINARY_NAME) /usr/local/bin/
	@echo "✅ Installed: /usr/local/bin/$(BINARY_NAME)"
	@echo "   Run: typemaster"

## Remove installed binary and data
uninstall:
	sudo rm -f /usr/local/bin/$(BINARY_NAME)
	rm -rf ~/.typemaster
	@echo "✅ Uninstalled TypeMaster and removed data."

## Remove build artifacts
clean:
	rm -f $(BINARY_NAME) $(BINARY_NAME).exe
	@echo "✅ Cleaned."

## Cross-compile for all major platforms
cross-compile:
	GOOS=linux   GOARCH=amd64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-linux-amd64 .
	GOOS=darwin  GOARCH=amd64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin  GOARCH=arm64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-windows-amd64.exe .
	@echo "✅ Cross-compiled binaries in ./dist/"

## Show help
help:
	@echo "TypeMaster v$(VERSION) — Available make targets:"
	@echo ""
	@echo "  make build          Build for current platform"
	@echo "  make run            Run without building"
	@echo "  make install        Build and install to /usr/local/bin"
	@echo "  make uninstall      Remove binary and data"
	@echo "  make clean          Remove build artifacts"
	@echo "  make cross-compile  Build for Linux, macOS, Windows"
