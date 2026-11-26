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
	grep -q "vmware-vsphere" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	grep -q "proxmox" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	grep -Fq "pattern: '^[45]\\.[0-9]+\\.[0-9]+$$'" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	grep -q "sourceVirtualizationVersion" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	grep -q "containsVirtualMachines" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	test -f config/samples/transfersession-v1.0.0-build-0069-vmware-ocp-4.21.yaml
	test -f config/samples/transfersession-v1.0.0-build-0069-vmware-ocp-4.22.yaml
	test -f config/samples/transfersession-v1.0.0-build-0070-proxmox.yaml
	test -f bundle/manifests/exit-operator.v1.0.0-build-0070.clusterserviceversion.yaml
	test -f docs/provider-pathways-1.0.0-build-0070.md
	test -f docs/images/compatibility-matrix.svg
	test "$$(cat BUILD_NUMBER)" = "0070"

verify: test vet build manifests
