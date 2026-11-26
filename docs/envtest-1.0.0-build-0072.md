# Exit Operator — Kubernetes 1.34 envtest integration (Build 0072)

**Release:** 1.0.0  
**Build:** 0072  
**API group:** `tools.kerketta.org`  
**License:** GNU GPLv3

## Purpose

Build 0072 adds an integration test around the Build 0071 controller-runtime manager and TransferSession reconciler. It starts an upstream Kubernetes 1.34 API server and etcd, installs canonical Exit Operator CRDs, and exercises real API writes and controller watch/reconcile behavior.

The test addresses the first unfinished validation gate: proving that the namespaced manager cache, CRD schemas, status subresource and SecurityProfile watch work together on the Kubernetes 1.34 dependency line used by OCP 4.21.

## Test topology

1. `setup-envtest` v0.22.5 provisions Kubernetes 1.34 test binaries.
2. envtest starts `kube-apiserver` and `etcd`; the test installs CRDs from `config/crd/bases`.
3. The controller-runtime manager starts with a cache restricted to `exit-operator-system`.
4. The test creates an aligned VM TransferSession and confirms `PreflightPassed`, while `ExecutionReady=False` and `ActivationReady=False`.
5. The test creates a cross-minor OCP 4.21 / OpenShift Virtualization 4.22 session and confirms preflight is blocked.
6. The test changes the referenced SecurityProfile audit policy and confirms its watch requeues the aligned session and changes status to `Blocked`.

![Exit Operator envtest validation](images/envtest-validation.svg)

## Run locally

Requirements: Go 1.27.4, Make, and network access for the first tool and binary download.

```bash
make test
make verify
```

The Makefile pins `sigs.k8s.io/controller-runtime/tools/setup-envtest@v0.22.5` and provisions Kubernetes `1.34` assets. The integration test skips when `KUBEBUILDER_ASSETS` is not set; use `make test` rather than invoking `go test ./...` directly when the envtest case must execute.

## What this test establishes

- Canonical TransferSession and SecurityProfile CRDs install into an upstream Kubernetes 1.34 API server.
- The TransferSession status subresource accepts controller phase and condition writes.
- The manager cache observes resources in `exit-operator-system`.
- A matching OCP/OpenShift Virtualization major.minor pair passes implemented preflight.
- A cross-minor pair is blocked.
- A SecurityProfile update is observed and causes dependent TransferSessions to be reconciled again.
- Execution and activation conditions remain false; preflight does not claim to start a migration.

## What this test does not establish

Envtest is not a complete Kubernetes distribution or a live OpenShift cluster. It does not run kubelet, scheduler, controller-manager, ClusterVersion Operator, Operator Lifecycle Manager, OpenShift Virtualization Operator, HCO or KubeVirt. It does not validate ODF/CSI, storage classes, Multus/SR-IOV, NetworkPolicy enforcement, node networking, ingress, multi-replica leader election, destination APIs or migration E2E.

A passing envtest suite is controller/API integration evidence, not OCP certification, production qualification or migration E2E.

## Platform compatibility boundary

- **OCP 4.21.x / OpenShift Virtualization 4.21.x:** Build 0072 retains controller-runtime v0.22.5 and Kubernetes libraries v0.34.3, matching Kubernetes 1.34. The envtest binary line is 1.34. CI execution and live OCP 4.21 cluster qualification are pending.
- **OCP 4.22.x / OpenShift Virtualization 4.22.x:** OCP 4.22 uses Kubernetes 1.35. Build 0072 remains unsupported on this manager runtime and rejects Kubernetes 1.35 at startup. A separate controller-runtime v0.23.x / Kubernetes 0.35.x build is required. Existing 4.22 alignment unit tests are not manager-runtime evidence.
- **OCP 4.16.x–4.20.x and 5.x.x:** source parser acceptance only; no manager-runtime qualification.

Controller-runtime maintainers state each minor is tested with a matching Kubernetes/client-go minor; other minor combinations are neither supported nor tested. OCP 4.21 release notes identify Kubernetes 1.34; OCP 4.22 release notes identify Kubernetes 1.35.

## Execution status

The envtest test code and CI wiring are committed but **not yet executed successfully**. The Build 0072 Actions attempt ended in `startup_failure` with zero jobs. GitHub rejected a retry with HTTP 403 (the workflow run cannot be retried). No test job started; a successful CI execution is still required before test results can be reported.

## References

- [controller-runtime compatibility matrix](https://github.com/kubernetes-sigs/controller-runtime#compatibility)
- [Kubebuilder envtest configuration](https://book.kubebuilder.io/reference/envtest)
- [controller-runtime v0.22.5](https://github.com/kubernetes-sigs/controller-runtime/tree/v0.22.5)
- [OCP 4.21 release notes](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/release_notes/ocp-4-21-release-notes)
- [OCP 4.22 release notes](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/release_notes/ocp-4-22-release-notes)
