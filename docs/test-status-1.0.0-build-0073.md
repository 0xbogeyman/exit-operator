# Exit Operator Build 0073 — Test Status

| Test area | Coverage | Execution status |
|---|---|---|
| Kubernetes 1.34 envtest API server and etcd | Retained | Pending CI |
| Canonical CRD installation and status subresource | Retained | Pending CI |
| OCP 4.21.x / Virtualization 4.21.x aligned preflight | Retained | Pending CI |
| OCP 4.22.x / Virtualization 4.22.x aligned preflight | Added | Pending CI |
| Cross-minor rejection in both directions | Expanded | Pending CI |
| SecurityProfile watch and dependent session requeue | Retained | Pending CI |
| ExecutionReady / ActivationReady remain false | Expanded | Pending CI |
| Full Go tests, vet, build and container build | Existing CI targets | Pending CI |
| OLM bundle validation | Not yet executed | Pending |
| Live OCP 4.21 manager E2E | Not run | Pending |
| OCP 4.22 manager runtime | Separate v0.23.x / v0.35.x build | Planned |
| Destination provider E2E | Not implemented | Planned |

## Critical interpretation

The OCP 4.22 aligned-pair case runs against an upstream Kubernetes 1.34 envtest control plane. It tests only source-version and OpenShift Virtualization major.minor preflight. It does not run Build 0073 manager on Kubernetes 1.35 and is not evidence of OCP 4.22 runtime compatibility.

Build 0073 remains restricted to OCP 4.21.x / Kubernetes 1.34. OCP 4.22.x requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x runtime.

## Execution boundary

The test code and workflow are committed but no successful CI execution is recorded. The confirmed manual runs [45885046914](https://github.com/0xbogeyman/exit-operator/actions/runs/45885046914) and [45884932478](https://github.com/0xbogeyman/exit-operator/actions/runs/45884932478), plus subsequent push runs [46016351503](https://github.com/0xbogeyman/exit-operator/actions/runs/46016351503), [46016451151](https://github.com/0xbogeyman/exit-operator/actions/runs/46016451151), [46016549230](https://github.com/0xbogeyman/exit-operator/actions/runs/46016549230) and [46027836373](https://github.com/0xbogeyman/exit-operator/actions/runs/46027836373), plus latest push run [46047536223](https://github.com/0xbogeyman/exit-operator/actions/runs/46047536223), all ended in `startup_failure` with zero jobs; no workflow step executed. The suite, repository-wide vet/build, container build and OLM bundle validation remain pending until a successful run records them.
