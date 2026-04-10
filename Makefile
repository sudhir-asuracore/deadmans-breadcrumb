# Makefile for Dead Man's Breadcrumb

BINARY_NAME=deadmans-breadcrumb
VERSION ?= dev
LDFLAGS=-ldflags "-X main.Version=$(VERSION)"

.PHONY: all build test clean help

all: build

build:
	go build $(LDFLAGS) -o $(BINARY_NAME) main.go

build-all:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME)-linux-amd64 main.go
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME)-darwin-amd64 main.go
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME)-windows-amd64.exe main.go

test:
	go test -v ./...

clean:
	rm -f $(BINARY_NAME) $(BINARY_NAME)-linux-amd64 $(BINARY_NAME)-darwin-amd64 $(BINARY_NAME)-windows-amd64.exe

help:
	@echo "Makefile targets:"
	@echo "  build       Build the binary for current OS/Arch"
	@echo "  build-all   Build binaries for Linux, Darwin, and Windows (amd64)"
	@echo "  test        Run tests"
	@echo "  clean       Remove built binaries"
	@echo ""
	@echo "Example: make build VERSION=1.0.1"
