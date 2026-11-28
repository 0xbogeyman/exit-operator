# Exit Operator Build 0074 — Test Status

## Current result

No successful Build 0074 repository verification, image build, OLM validation, browser validation, or live OCP qualification is recorded.

| Validation | Status | Scope |
|---|---|---|
| Dashboard authenticated API tests | Added, not executed | Bearer-token requirement, read-only responses, field filtering; execution pending |
| Build 0073 Kubernetes 1.34 envtest suite | Present, not verified | Reconciler/status/watch behavior; prior Actions attempts had zero jobs |
| `make verify` | Pending | Go tests, vet, build, and release-manifest checks |
| Manager container build | Pending | Build 0074 image tag |
| OLM bundle validation | Pending | Build 0074 CSV, Service, viewer Role and CRDs |
| OCP 4.21.x installation/runtime | Pending | Kubernetes 1.34 manager target |
| Dashboard browser and authorization E2E | Pending | Port-forward, user token, namespaced list-only RBAC |
| OCP 4.22.x manager runtime | Not supported by this build | Requires controller-runtime v0.23.x / Kubernetes 0.35.x |

The confirmed Build 0073 runs [45885046914](https://github.com/0xbogeyman/exit-operator/actions/runs/45885046914), [45884932478](https://github.com/0xbogeyman/exit-operator/actions/runs/45884932478), [46016351503](https://github.com/0xbogeyman/exit-operator/actions/runs/46016351503), [46016451151](https://github.com/0xbogeyman/exit-operator/actions/runs/46016451151), [46016549230](https://github.com/0xbogeyman/exit-operator/actions/runs/46016549230), [46027836373](https://github.com/0xbogeyman/exit-operator/actions/runs/46027836373), and [46047536223](https://github.com/0xbogeyman/exit-operator/actions/runs/46047536223) ended in `startup_failure` with zero jobs. They do not establish that any workflow step or test ran. See this report's linked CI evidence and update it only after inspecting the runs associated with the current Build 0074 head.
