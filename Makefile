BINARY = mcp-my-tg
INSTALL_PATH = /usr/local/bin

.PHONY: build install

build:
	go build -o $(BINARY) ./cmd/mcp-my-tg/

install: build
	cp $(BINARY) $(INSTALL_PATH)/$(BINARY)
