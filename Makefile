.PHONY: test vet build verify manifests

test:
	go test ./...

vet:
	go vet ./...

build:
	mkdir -p bin
	go build -o bin/exit-operator ./cmd/exit-operator

manifests:
	grep -R "tools.kerketta.org" config/crd config/samples config/metrics bundle
	test "$$(cat BUILD_NUMBER)" = "0066"

verify: test vet build manifests
