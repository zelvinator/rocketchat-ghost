BINARY  := bin/rocketchat-ghost
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test vet fmt run run-http clean

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) ./cmd/rocketchat-ghost

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

run:
	go run ./cmd/rocketchat-ghost

run-http:
	go run ./cmd/rocketchat-ghost -transport http -addr :8080

clean:
	rm -rf bin
