# Makefile
.PHONY: build test clean

build:
	go build -o bin/outline-mcp-server ./cmd/server

build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/outline-mcp-server-linux-amd64 ./cmd/server
	GOOS=darwin GOARCH=amd64 go build -o bin/outline-mcp-server-darwin-amd64 ./cmd/server
	GOOS=windows GOARCH=amd64 go build -o bin/outline-mcp-server-windows-amd64.exe ./cmd/server

test:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

clean:
	rm -rf bin/
	rm -f coverage.out
