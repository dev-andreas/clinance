PREFIX ?= /usr/local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || printf dev)

.PHONY: install uninstall

install:
	mkdir -p "$(PREFIX)/bin"
	go build -ldflags "-X github.com/dev-andreas/clinance/internal/cli.version=$(VERSION)" -o "$(PREFIX)/bin/clinance" ./cmd/clinance

uninstall:
	rm -f "$(PREFIX)/bin/clinance"
