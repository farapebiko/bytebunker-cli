VERSION ?= dev

.PHONY: build test vet fmt check clean

build:
	go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o bytebunker ./cmd/bytebunker

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

check: vet test
	gofmt -l . | tee /dev/stderr | (! read)

clean:
	rm -rf dist bytebunker
