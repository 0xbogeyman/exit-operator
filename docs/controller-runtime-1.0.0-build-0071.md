# Exit Operator — Controller-runtime foundation (Build 0071)

**Release:** 1.0.0  
**Build:** 0071  
**API group:** `tools.kerketta.org`  
**License:** GNU GPLv3

## Delivered

Build 0071 replaces the contract-only executable with a controller-runtime manager and a namespaced TransferSession reconciler.

- Registers TransferSession and SecurityProfile CRDs using distinct unstructured runtime types.
- Watches TransferSessions and requeues sessions when their referenced SecurityProfile changes.
- Restricts the manager cache to its runtime namespace, matching the namespaced RBAC boundary.
- Enables Kubernetes Lease-based leader election.
- Exposes liveness and readiness endpoints at `/healthz` and `/readyz`.
- Validates source provider/version, OpenShift Virtualization major.minor alignment, destination pathway identifier, SecurityProfile policy and namespace allowlist.
- Writes a status subresource with `phase`, `observedGeneration` and Kubernetes-style conditions.
- Checks the Kubernetes API server minor before manager startup and exits unless it is Kubernetes 1.34.
- Adds a non-root, read-only-root-filesystem manager deployment and a multi-stage container build.

## Reconciliation contract

| Status field / condition | Meaning |
|---|---|
| `status.phase: Blocked` | A source, destination, SecurityProfile or version preflight gate failed |
| `status.phase: PreflightPassed` | All implemented preflight checks passed; this is not a migration-ready or active state |
| `PreflightReady=True` | Implemented source, destination catalog and SecurityProfile checks passed |
| `ExecutionReady=False` | Provider adapters and migration execution are not implemented |
| `ActivationReady=False` | Destination readiness and explicit activation are not implemented |

The reconciler does not call provider APIs, transfer disks, fence a source, create a destination VM, power on workloads, or retire a source. Setting `spec.approved=true` does not bypass these boundaries and does not activate a workload.

## Security and RBAC

The controller cache and watches are restricted to `exit-operator-system`. It has read-only access to TransferSessions and SecurityProfiles, update access only to the TransferSession status subresource, and the Lease verbs required for leader election. It does not read provider Secrets in this build.

The base NetworkPolicy keeps ingress denied except for the metrics endpoint from `openshift-monitoring`; egress is restricted to the OpenShift API server and DNS namespaces. Non-OpenShift Kubernetes installations must adapt the namespace selectors to their control-plane and DNS topology before deployment.

## Dependency and platform baseline

- Controller-runtime: v0.22.5.
- Kubernetes API, apimachinery and client-go: v0.34.3.
- Go module minimum: 1.24.0.
- CI/container build toolchain: Go 1.27.4.

The controller-runtime project tests each minor version with one matching Kubernetes/client-go minor. Its compatibility guidance explicitly says other client-go minor versions may work by chance but are neither supported nor tested. The v0.22 line maps to Kubernetes 1.34 and Go 1.24. OCP 4.21 uses Kubernetes 1.34, so Build 0071 targets OCP 4.21.x only. OCP 4.22 uses Kubernetes 1.35 and is not supported by this manager build; a separate controller-runtime v0.23.x / Kubernetes 0.35.x build is required.

The CSV advertises OCP 4.21 as its maximum compatible minor using `olm.maxOpenShiftVersion`. The manager also performs a startup version guard and exits on Kubernetes 1.35. This is a deliberate fail-closed boundary, not a claim that the OCP 4.21 manager has passed live-cluster qualification.

Official references:
- [controller-runtime version compatibility](https://github.com/kubernetes-sigs/controller-runtime#compatibility)
- [controller-runtime v0.22.5 release](https://github.com/kubernetes-sigs/controller-runtime/releases/tag/v0.22.5)
- [controller-runtime v0.22.5 module requirements](https://github.com/kubernetes-sigs/controller-runtime/blob/v0.22.5/go.mod)
- [OpenShift Container Platform 4.21 release notes — Kubernetes 1.34](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/release_notes/ocp-4-21-release-notes)
- [OpenShift Container Platform 4.22 release notes — Kubernetes 1.35](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/release_notes/ocp-4-22-release-notes)
- [Kubernetes version skew policy](https://kubernetes.io/releases/version-skew-policy/)
- [Red Hat OLM maximum OpenShift version property](https://docs.redhat.com/en/documentation/openshift_container_platform/4.19/html/extensions/olm-v1)

## Test and platform evidence

Build 0071 adds fake-client reconciler tests and a startup-version guard test for Kubernetes 1.34 acceptance / 1.35 rejection. These tests have not been executed in this run: the available local Go toolchain is 1.23.2, below the module's 1.24 minimum, and outbound network access is unavailable for retrieving dependencies. GitHub Actions on the Build 0071 commit ended in `startup_failure` before jobs started.

Build 0069 previously recorded targeted local unit-test evidence for matching OCP/OpenShift Virtualization 4.21.x and 4.22.x pairs and cross-minor rejection. That evidence does not qualify the Build 0071 manager runtime.

| Platform stream | Build 0071 status |
|---|---|
| OCP 4.21.x + OpenShift Virtualization 4.21.x | Runtime dependency minor matches; manager install/reconcile E2E pending |
| OCP 4.22.x + OpenShift Virtualization 4.22.x | Source/Virtualization alignment unit tests exist; manager runtime is not supported by Build 0071; separate v0.23.x build planned |
| OCP 4.16.x–4.20.x | Parser contract only; no manager runtime qualification |
| OCP 5.x.x | Parser contract only; no manager runtime qualification |

## Next engineering gate

Complete envtest and live OCP 4.21 cluster validation, then add the separate OCP 4.22 build flavor before implementing read-only source discovery and destination adapters.
