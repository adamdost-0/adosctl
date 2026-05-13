VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || echo "unknown")
BINARY_NAME = adosctl
LDFLAGS = -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)"

.PHONY: build build-all clean test lint

build:
	CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/adosctl

build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME).exe ./cmd/adosctl

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux ./cmd/adosctl

build-all: build-windows build-linux

# Windows build with SSPI (requires CGO)
build-windows-sspi:
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -tags sspi -o bin/$(BINARY_NAME)-sspi.exe ./cmd/adosctl

# FIPS-compliant build (requires Go 1.19+ with boringcrypto)
build-fips:
	CGO_ENABLED=0 GOEXPERIMENT=boringcrypto go build $(LDFLAGS) -o bin/$(BINARY_NAME)-fips ./cmd/adosctl

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

install: build
	cp bin/$(BINARY_NAME) $(GOPATH)/bin/
