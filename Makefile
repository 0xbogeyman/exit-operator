.PHONY: test vet build verify manifests

test:
	go test ./...

vet:
	go vet ./...

build:
	go build -o bin/exit-operator ./cmd/exit-operator

manifests:
	grep -R "tools.kerketta.org" config/crd config/samples config/metrics bundle
	grep -q "vmware-vsphere" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	test "$$(cat BUILD_NUMBER)" = "0067"

verify: test vet build manifests
