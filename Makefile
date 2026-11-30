APP := nrg-runes-minter
VERSION ?= v0.1.0
LDFLAGS := -s -w -X main.Version=$(VERSION)

.PHONY: all build test clean release-local

all: build

build:
	@mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(APP) ./cmd/nrg-runes-minter

test:
	go test -v ./...

release-local:
	@mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(APP)-linux-amd64 ./cmd/nrg-runes-minter
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(APP)-linux-arm64 ./cmd/nrg-runes-minter
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(APP)-windows-amd64.exe ./cmd/nrg-runes-minter
	@ls -lh dist/

clean:
	rm -rf bin dist
