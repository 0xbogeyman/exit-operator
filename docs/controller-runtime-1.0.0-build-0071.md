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

The controller-runtime v0.22 line targets Kubernetes 1.34. OCP 4.21 is based on Kubernetes 1.34; OCP 4.22 is based on Kubernetes 1.35. This is a conservative candidate baseline for the requested 4.21/4.22 streams, not a certification or a claim of completed cluster compatibility. Build 0071 manager install/reconcile E2E is still pending on both streams.

Official references:
- [controller-runtime v0.22.5 release](https://github.com/kubernetes-sigs/controller-runtime/releases/tag/v0.22.5)
- [controller-runtime v0.22.5 module requirements](https://github.com/kubernetes-sigs/controller-runtime/blob/v0.22.5/go.mod)
- [OpenShift Container Platform 4.21 release notes](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/release_notes/ocp-4-21-release-notes)
- [OpenShift Container Platform 4.22 release notes](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/release_notes/ocp-4-22-release-notes)
- [Kubernetes version skew policy](https://kubernetes.io/releases/version-skew-policy/)

## Build and deployment

Build the manager image from the repository root:

```bash
podman build -t ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0071 .
podman push ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0071
```

After the image is published to a registry accessible by the cluster:

```bash
oc new-project exit-operator-system
oc apply -f config/crd/bases/
oc apply -f config/rbac/
oc apply -f config/manager/manager.yaml
oc apply -f config/samples/securityprofile-v1.0.0-build-0061.yaml
oc rollout status deployment/exit-operator-controller-manager -n exit-operator-system
```

Apply a TransferSession sample only after confirming its SecurityProfile allows the target namespace. Inspect reconciliation output with:

```bash
oc get transfersessions -n exit-operator-system
oc get transfersession <name> -n exit-operator-system -o yaml
oc logs deployment/exit-operator-controller-manager -n exit-operator-system
```

## Test and platform evidence

Build 0071 adds fake-client reconciler tests for successful preflight reporting, cross-minor OCP/OpenShift Virtualization rejection and missing SecurityProfile handling. These tests have not been executed in this run: the available local Go toolchain is 1.23.2, below the module's 1.24 minimum, and outbound network access is unavailable for retrieving dependencies. GitHub Actions runs observed on the preceding Build 0070 commits ended in `startup_failure` before jobs started.

Build 0069 previously recorded targeted local unit-test evidence for matching OCP/OpenShift Virtualization 4.21.x and 4.22.x pairs and cross-minor rejection. That evidence is not a live-cluster test and does not qualify the new controller-runtime manager.

| Platform stream | Existing evidence | Build 0071 manager qualification |
|---|---|---|
| OCP 4.21.x + OpenShift Virtualization 4.21.x | Prior targeted alignment unit tests reported | Planned; cluster install/reconcile E2E not run |
| OCP 4.22.x + OpenShift Virtualization 4.22.x | Prior targeted alignment unit tests reported | Planned; cluster install/reconcile E2E not run |
| OCP 4.16.x–4.20.x | Parser contract only | Planned; no manager cluster tests |
| OCP 5.x.x | Parser contract only | Planned; no OCP 5.x qualification |

## Next engineering gate

Implement read-only source discovery (ClusterVersion, OpenShift Virtualization CSV, HyperConverged and KubeVirt health), then add envtest and live-cluster coverage. Provider adapters remain separate milestones; Proxmox is still the first planned destination adapter.
