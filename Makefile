.PHONY: build test check install

build:
	cliamp plugins build .

test:
	go test ./...

check: test build
	cliamp plugins check tidal.wasm
	cliamp plugins test tidal.wasm

install: check
	cliamp plugins install ./tidal.wasm
