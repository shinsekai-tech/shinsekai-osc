.PHONY: all vet test
all: vet test

vet:
	go vet ./...

test:
	go test -coverprofile=coverage.txt -covermode=count ./...
