BINARY := agystatus
VERSION ?= dev
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build install test bench clean fmt vet

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/agystatus

install: build
	mkdir -p $(HOME)/.local/bin
	cp $(BINARY) $(HOME)/.local/bin/$(BINARY)

test:
	go test -race -v ./...

bench:
	go test -bench=. -benchmem ./internal/render/...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

clean:
	rm -f $(BINARY) coverage.out
	rm -rf dist
