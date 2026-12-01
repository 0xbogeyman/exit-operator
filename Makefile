.PHONY: test vet build manifests verify envtest setup-envtest

LOCALBIN ?= bin
ENVTEST ?= $(LOCALBIN)/setup-envtest
ENVTEST_VERSION ?= v0.24.0
ENVTEST_K8S_VERSION ?= 1.34

envtest: $(ENVTEST)

$(ENVTEST):
	mkdir -p $(LOCALBIN)
	GOBIN=$(abspath $(LOCALBIN)) go install sigs.k8s.io/controller-runtime/tools/setup-envtest@$(ENVTEST_VERSION)

setup-envtest: envtest
	@$(ENVTEST) use $(ENVTEST_K8S_VERSION) --bin-dir $(LOCALBIN) -p path

test: setup-envtest
	@assets="$$($(ENVTEST) use $(ENVTEST_K8S_VERSION) --bin-dir $(LOCALBIN) -p path)"; \
	KUBEBUILDER_ASSETS="$$assets" go test ./...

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
	grep -q "olm.maxOpenShiftVersion" bundle/manifests/exit-operator.v1.0.0-build-0081.clusterserviceversion.yaml
	grep -q "customresourcedefinitions" bundle/manifests/exit-operator.v1.0.0-build-0081.clusterserviceversion.yaml
	grep -q "dashboard-bind-address=:8082" bundle/manifests/exit-operator.v1.0.0-build-0081.clusterserviceversion.yaml
	grep -q "containerPort: 8082" bundle/manifests/exit-operator.v1.0.0-build-0081.clusterserviceversion.yaml
	cmp -s config/dashboard/service.yaml bundle/manifests/exit-operator-dashboard-service.yaml
	cmp -s config/dashboard/viewer-role.yaml bundle/manifests/exit-operator-dashboard-viewer-role.yaml
	cmp -s ui/dashboard.html pkg/dashboard/assets/dashboard.html
	grep -q "planSearch" ui/dashboard.html
	grep -q "phaseFilter" ui/dashboard.html
	grep -q "sortPlans" ui/dashboard.html
	grep -q "comparePlanItems" ui/dashboard.html
	grep -q "exportPlansCSV" ui/dashboard.html
	grep -q "clearResourceViews" ui/dashboard.html
	grep -q "phaseBreakdown" ui/dashboard.html
	grep -q "recentSessions" ui/dashboard.html
	grep -q "sessionDetails" ui/dashboard.html
	grep -q "pageStatus" ui/dashboard.html
	grep -q "visiblePlanItems.slice" ui/dashboard.html
	grep -q "securitySearch" ui/dashboard.html
	grep -q "securitySummary" ui/dashboard.html
	grep -q "securityProfileItems.filter" ui/dashboard.html
	grep -q "exportSecurityProfilesCSV" ui/dashboard.html
	grep -q "visibleSecurityProfileItems" ui/dashboard.html
	grep -q "data-phase-filter" ui/dashboard.html
	grep -q 'phaseFilter").focus' ui/dashboard.html
	grep -q "^  replaces: exit-operator.v1.0.0-build-0080$" bundle/manifests/exit-operator.v1.0.0-build-0081.clusterserviceversion.yaml
	! grep -q "^  replaces: exit-operator.v1.0.0-build-0081$" bundle/manifests/exit-operator.v1.0.0-build-0081.clusterserviceversion.yaml
	test -f config/dashboard/viewer-role.yaml
	grep -q "operators.operatorframework.io.bundle.manifests.v1: manifests/" bundle/metadata/annotations.yaml
	grep -q "operators.operatorframework.io.bundle.metadata.v1: metadata/" bundle/metadata/annotations.yaml
	cmp -s config/crd/bases/tools.kerketta.org_transfersessions.yaml bundle/manifests/tools.kerketta.org_transfersessions.yaml
	cmp -s config/crd/bases/tools.kerketta.org_securityprofiles.yaml bundle/manifests/tools.kerketta.org_securityprofiles.yaml
	test -f cmd/exit-operator/main_test.go
	test -f controllers/transfer_session_envtest_test.go
	test -f config/manager/manager.yaml
	test -f config/dashboard/service.yaml
	test -f pkg/dashboard/server.go
	test -f pkg/dashboard/embed.go
	test -f pkg/dashboard/assets/dashboard.html
	test -f ui/dashboard.html
	test -f docs/dashboard-1.0.0-build-0081.md
	test -f pkg/dashboard/server_test.go
	grep -q "dashboard-bind-address" cmd/exit-operator/main.go
	test -f Dockerfile
	test -f pkg/providers/adapter.go
	test -f bundle/manifests/tools.kerketta.org_transfersessions.yaml
	test -f bundle/manifests/tools.kerketta.org_securityprofiles.yaml
	test -f docs/controller-runtime-1.0.0-build-0071.md
	test -f docs/envtest-1.0.0-build-0073.md
	test -f docs/test-status-1.0.0-build-0073.md
	test -f docs/test-status-1.0.0-build-0081.md
	test -f docs/release-manifest-1.0.0-build-0081.md
	grep -q "DefaultBuild0081" pkg/release/manifest.go
	test -f docs/images/controller-runtime-architecture.svg
	test -f docs/images/envtest-validation.svg
	test -f release/validation-checklist-1.0.0-build-0081.md
	test -f release/history/exit-operator.v1.0.0-build-0071.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0072.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0073.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0074.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0075.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0076.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0077.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0078.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0079.clusterserviceversion.yaml
	test -f release/history/exit-operator.v1.0.0-build-0080.clusterserviceversion.yaml
	test -d release/history
	test "$$(find bundle/manifests -maxdepth 1 -name '*.clusterserviceversion.yaml' | wc -l)" -eq 1
	test "$$(cat BUILD_NUMBER)" = "0081"

verify: test vet build manifests
