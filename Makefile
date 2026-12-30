# Longshot Shell (longshot-shell) — public preview edition. Pure Go standard library.
VERSION ?= 0.1.0
BIN     := bin
PKG     := ./cmd/longshot-shell
NAME    := longshot-shell
LDFLAGS := -s -w -X main.version=$(VERSION)
BUILD   := CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)"

.PHONY: all test vet build build-amd64 build-arm64 build-all install clean

all: test build-all

test:
	go test ./...

vet:
	go vet ./...

build:
	@mkdir -p $(BIN)
	$(BUILD) -o $(BIN)/$(NAME) $(PKG)

build-amd64:
	@mkdir -p $(BIN)
	GOOS=linux GOARCH=amd64 $(BUILD) -o $(BIN)/$(NAME)-linux-amd64 $(PKG)

build-arm64:
	@mkdir -p $(BIN)
	GOOS=linux GOARCH=arm64 $(BUILD) -o $(BIN)/$(NAME)-linux-arm64 $(PKG)

build-all: build-amd64 build-arm64

install:
	./install.sh

clean:
	rm -rf $(BIN)
