# Exit Operator Build 0074 — Test Status

## Current result

No successful Build 0074 repository verification, image build, OLM validation, browser validation, or live OCP qualification is recorded.

| Validation | Status | Scope |
|---|---|---|
| Dashboard UI/embedded asset synchronization and OLM predecessor guard | Added, not executed | Go test and Makefile assertions; CI execution pending |
| GitHub Actions runner target | Corrected to `ubuntu-latest` | Avoids reliance on an unregistered self-hosted runner; billing/Actions authorization still gates provisioning |
| Dashboard authenticated API tests | Added, not executed | Bearer-token requirement, read-only responses, field filtering; execution pending |
| Build 0073 Kubernetes 1.34 envtest suite | Present, not verified | Reconciler/status/watch behavior; prior Actions attempts had zero jobs |
| `make verify` | Pending | Go tests, vet, build, and release-manifest checks |
| Manager container build | Pending | Build 0074 image tag |
| OLM bundle validation | Pending | Build 0074 CSV, Service, viewer Role and CRDs |
| OCP 4.21.x installation/runtime | Pending | Kubernetes 1.34 manager target |
| Dashboard browser and authorization E2E | Pending | Port-forward, user token, namespaced list-only RBAC |
| OCP 4.22.x manager runtime | Not supported by this build | Requires controller-runtime v0.23.x / Kubernetes 0.35.x |

The confirmed Build 0073 runs [45885046914](https://github.com/0xbogeyman/exit-operator/actions/runs/45885046914), [45884932478](https://github.com/0xbogeyman/exit-operator/actions/runs/45884932478), [46016351503](https://github.com/0xbogeyman/exit-operator/actions/runs/46016351503), [46016451151](https://github.com/0xbogeyman/exit-operator/actions/runs/46016451151), [46016549230](https://github.com/0xbogeyman/exit-operator/actions/runs/46016549230), [46027836373](https://github.com/0xbogeyman/exit-operator/actions/runs/46027836373), and [46047536223](https://github.com/0xbogeyman/exit-operator/actions/runs/46047536223) ended in `startup_failure` with zero jobs. At inspected Build 0074 revision `df1199959be1300c47f4b3984a510b038a4607c9`, runs [46112577534](https://github.com/0xbogeyman/exit-operator/actions/runs/46112577534) and [46112555501](https://github.com/0xbogeyman/exit-operator/actions/runs/46112555501) also ended in `startup_failure`; the jobs endpoint returned an empty list for both. No workflow step or test ran in those attempts. At inspected revision `b732481985190f67c9fdf2eb48978ef9fc5d3958`, run [46112847141](https://github.com/0xbogeyman/exit-operator/actions/runs/46112847141) ended in `startup_failure`; its jobs endpoint returned an empty list. No workflow step or test ran. At inspected revision `842fea550eed0f4a14e264cd86222fdd83ca4a53`, runs [46113349535](https://github.com/0xbogeyman/exit-operator/actions/runs/46113349535) and [46113322599](https://github.com/0xbogeyman/exit-operator/actions/runs/46113322599) ended in `startup_failure`; both jobs endpoints returned empty lists. No workflow steps or tests ran. Changes after that revision need fresh verification.
At inspected revision `3f92789bf7f79d9695c0a9f8a4579e748d95e927`, runs [46113179407](https://github.com/0xbogeyman/exit-operator/actions/runs/46113179407) and [46113182696](https://github.com/0xbogeyman/exit-operator/actions/runs/46113182696) ended in `startup_failure` with zero jobs and a workflow path that did not match the repository CI workflow; no tests ran.

At inspected Build 0074 revision `62ee0a43120c8c811913986e05ba873d7e3d0b8c`, runs [46113807787](https://github.com/0xbogeyman/exit-operator/actions/runs/46113807787) and [46113764138](https://github.com/0xbogeyman/exit-operator/actions/runs/46113764138) ended in `startup_failure`; both jobs endpoints returned empty lists, so no workflow steps or tests ran. The workflow is configured for the self-hosted runner. Its exact availability cause is unresolved; verify the registered runner is available and Idle. New commits require fresh checks.
