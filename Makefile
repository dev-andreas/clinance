PREFIX ?= /usr/local

.PHONY: install uninstall

install:
	mkdir -p "$(PREFIX)/bin"
	go build -o "$(PREFIX)/bin/clinance" ./cmd/clinance

uninstall:
	rm -f "$(PREFIX)/bin/clinance"
