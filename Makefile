PKG=$(shell go list)
GOIMPORTS=golang.org/x/tools/cmd/goimports

.PHONY: build test vet clean tidy fmt

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

clean:
	go clean ./...

tidy:
	go mod tidy

fmt:
	go tool $(GOIMPORTS) --local ${PKG} -l -w .