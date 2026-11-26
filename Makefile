.PHONY: test vet build manifests verify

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
	grep -q "pattern:" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	grep -q "sourceVirtualizationVersion" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	grep -q "containsVirtualMachines" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	grep -q "subresources:" config/crd/bases/tools.kerketta.org_transfersessions.yaml
	grep -q "allowedNamespaces" config/crd/bases/tools.kerketta.org_securityprofiles.yaml
	grep -q "coordination.k8s.io" config/rbac/role.yaml
	grep -q "TransferSessionReconciler" controllers/transfer_session_reconciler.go
	grep -q "LeaderElectionID" cmd/exit-operator/main.go
	grep -q "validateKubernetesServerVersion" cmd/exit-operator/main.go
	grep -q "olm.maxOpenShiftVersion" bundle/manifests/exit-operator.v1.0.0-build-0071.clusterserviceversion.yaml
	test -f cmd/exit-operator/main_test.go
	grep -q "customresourcedefinitions" bundle/manifests/exit-operator.v1.0.0-build-0071.clusterserviceversion.yaml
	grep -q "operators.operatorframework.io.bundle.manifests.v1: manifests/" bundle/metadata/annotations.yaml
	grep -q "operators.operatorframework.io.bundle.metadata.v1: metadata/" bundle/metadata/annotations.yaml
	cmp -s config/crd/bases/tools.kerketta.org_transfersessions.yaml bundle/manifests/tools.kerketta.org_transfersessions.yaml
	cmp -s config/crd/bases/tools.kerketta.org_securityprofiles.yaml bundle/manifests/tools.kerketta.org_securityprofiles.yaml
	test -f config/manager/manager.yaml
	test -f Dockerfile
	test -f pkg/providers/adapter.go
	test -f bundle/manifests/tools.kerketta.org_transfersessions.yaml
	test -f bundle/manifests/tools.kerketta.org_securityprofiles.yaml
	test -f docs/controller-runtime-1.0.0-build-0071.md
	test -f docs/test-status-1.0.0-build-0071.md
	test -f docs/images/controller-runtime-architecture.svg
	test -f release/validation-checklist-1.0.0-build-0071.md
	test -d release/history
	test "$$(find bundle/manifests -maxdepth 1 -name '*.clusterserviceversion.yaml' | wc -l)" -eq 1
	test "$$(cat BUILD_NUMBER)" = "0071"

verify: test vet build manifests
