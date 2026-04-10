BINARY := context-graph
VERSION := 0.1.0
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: build test lint clean release

build:
	go build $(LDFLAGS) -o bin/$(BINARY) ./cmd/context-graph

test:
	go test ./...

lint:
	golangci-lint run

clean:
	rm -rf bin/ .context-graph/

# Build for all platforms (for GitHub releases + npm)
release:
	GOOS=darwin  GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY)-darwin-amd64   ./cmd/context-graph
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY)-darwin-arm64   ./cmd/context-graph
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY)-linux-amd64    ./cmd/context-graph
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY)-linux-arm64    ./cmd/context-graph
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY)-windows-amd64.exe ./cmd/context-graph

install: build
	cp bin/$(BINARY) $(GOPATH)/bin/$(BINARY)

# Run on current directory (for testing)
run: build
	./bin/$(BINARY) analyze . --format claude-md
