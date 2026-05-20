BINARY := ironclaw
PREFIX ?= /usr/local
BINDIR := $(PREFIX)/bin

.PHONY: fmt build run mock install uninstall clean

fmt:
	go fmt ./...

build: fmt
	go build -o $(BINARY) .

run:
	go run .

mock:
	ASSISTANT_LOCAL_BACKEND=mock ASSISTANT_WEB_BACKEND=mock go run .

install: build
	install -Dm755 $(BINARY) $(DESTDIR)$(BINDIR)/$(BINARY)

uninstall:
	rm -f $(DESTDIR)$(BINDIR)/$(BINARY)

clean:
	rm -f $(BINARY)

