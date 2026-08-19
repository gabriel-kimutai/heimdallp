.PHONY: all build test test-race test-cover fmt vet clean help

GO ?= go
PKGS := ./...

all: test

build:
	$(GO) build $(PKGS)

test:
	$(GO) test $(PKGS)

test-race:
	$(GO) test -race $(PKGS)

test-cover:
	$(GO) test -coverprofile=coverage.out $(PKGS)
	$(GO) tool cover -func=coverage.out

fmt:
	$(GO) fmt $(PKGS)

vet:
	$(GO) vet $(PKGS)

clean:
	rm -f coverage.out

help:
	@echo "Targets:"
	@echo "  all         Run tests (default)"
	@echo "  build       Compile all packages"
	@echo "  test        Run tests"
	@echo "  test-race   Run tests with the race detector"
	@echo "  test-cover  Run tests and print coverage summary"
	@echo "  fmt         Format Go source"
	@echo "  vet         Run go vet"
	@echo "  clean       Remove generated artifacts"
	@echo "  help        Show this help"
