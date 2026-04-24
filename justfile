#!/usr/bin/env just --justfile
set dotenv-load := true
set shell := ["bash", "-uc"]

defaukt: build

# Build the binary
build:
  go build -o ccmon ./cmd/ccmon

# Run tests
test:
  go test ./...

# Run tests with coverage
coverage:
  go test -cover ./...

# Format code
fmt:
  go fmt ./...

# Run linter
lint:
  go vet ./...

# Clean build artifacts
clean:
  rm -f ccmon
  go clean

# Dev workflow: format, lint, test
dev: fmt lint test

# Install binary
install: build
  cp ccmon ~/go/bin/ccmon

# Show help
help:
  just --list
