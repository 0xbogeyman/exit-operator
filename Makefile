.PHONY: test vet build verify

test:
	go test ./...

vet:
	go vet ./...

build:
	go build ./cmd/exit-operator

verify: test vet build
