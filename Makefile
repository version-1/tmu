BINARY := bin/tmu
PACKAGE := ./cmd/tmu
VERSION ?= dev
LDFLAGS := -X github.com/kyoh86/tmu/internal/version.Value=$(VERSION)

.DEFAULT_GOAL := build

.PHONY: build test vet check clean release-snapshot

build:
	mkdir -p $(dir $(BINARY))
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) $(PACKAGE)

test:
	go test -race ./...

vet:
	go vet ./...

check: test vet

clean:
	rm -rf bin dist

release-snapshot:
	goreleaser release --snapshot --clean
