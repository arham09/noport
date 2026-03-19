VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"
BINARY := noport

.PHONY: build test install clean

build:
	go build $(LDFLAGS) -o $(BINARY) ./cmd/cli

test:
	go test ./... -v -race

install:
	go install $(LDFLAGS) ./cmd/cli

clean:
	rm -f $(BINARY)
