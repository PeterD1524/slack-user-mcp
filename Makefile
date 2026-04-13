VERSION ?= 0.1.0
COMMIT ?= local
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X github.com/PeterD1524/slack-user-mcp/internal/version.Version=$(VERSION) -X github.com/PeterD1524/slack-user-mcp/internal/version.Commit=$(COMMIT) -X github.com/PeterD1524/slack-user-mcp/internal/version.BuildDate=$(BUILD_DATE)
GOFLAGS :=

.PHONY: fmt fmt-check test build build-slack-mcp build-slackctl install-local clean ready ci

fmt:
	gofmt -w cmd internal

fmt-check:
	test -z "$$(gofmt -l cmd internal)"

test:
	go test ./...

build:
	mkdir -p bin
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o ./bin/slack-mcp ./cmd/slack-mcp
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o ./bin/slackctl ./cmd/slackctl

build-slack-mcp:
	mkdir -p bin
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o ./bin/slack-mcp ./cmd/slack-mcp

build-slackctl:
	mkdir -p bin
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o ./bin/slackctl ./cmd/slackctl

install-local: build
	install -d "$(HOME)/.local/bin"
	install -m 0755 ./bin/slack-mcp "$(HOME)/.local/bin/slack-mcp"
	install -m 0755 ./bin/slackctl "$(HOME)/.local/bin/slackctl"

ready:
	go run ./cmd/slackctl ready

ci: fmt-check test build

clean:
	rm -rf ./bin
