BINARY := c2go

.PHONY: build test clean vet

build:
	go build -o $(BINARY) ./cmd/c2go

test:
	go test -v -race ./...

vet:
	go vet ./...

clean:
	rm -f $(BINARY)
