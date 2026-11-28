# Exit Operator v1.0.0 Build 0074 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0074
- Identifier: `v1.0.0-build-0074`
- API group: `tools.kerketta.org`
- OLM predecessor: `exit-operator.v1.0.0-build-0073`
- Runtime target: OCP 4.21.x / Kubernetes 1.34
- CI runner target: GitHub-hosted `ubuntu-latest`
- CI runner target: GitHub-hosted `ubuntu-latest`
- Release state: source changes proposed in draft PR #2; image publication and qualification are pending

## Build contents

Build 0074 carries forward the Build 0073 controller-runtime manager and Kubernetes 1.34 envtest coverage. It adds a manager-served, read-only dashboard with bearer-token authentication, viewer-identity Kubernetes RBAC, live TransferSession and SecurityProfile views, pathway catalog, and an explicit unavailable Mappings view. The OLM bundle includes the dashboard Service and a namespaced list-only viewer Role; no RoleBinding is created automatically. Manual installation instructions apply the Service and Role and bind access to chosen users.

## Evidence boundary

Dashboard API unit tests and repository verification have not been successfully executed for Build 0074. Build 0073 envtest and full verification remain unverified because its confirmed Actions runs ended in startup_failure with zero jobs. At inspected revision `3f92789bf7f79d9695c0a9f8a4579e748d95e927`, run records [46113179407](https://github.com/0xbogeyman/exit-operator/actions/runs/46113179407) and [46113182696](https://github.com/0xbogeyman/exit-operator/actions/runs/46113182696) ended in `startup_failure` with zero jobs after the runner target was set to `ubuntu-latest`. Their API metadata identifies workflow ID `360822655` / path `BuildFailed`, not the registered Exit Operator CI workflow; no tests executed. Do not treat the test code, manifest wiring, or source commits as passing verification.

The manager remains restricted to Kubernetes 1.34 / OCP 4.21.x. Build 0074 does not implement provider execution, VM-level transfer progress, mappings, migration actions, public Route exposure, or live cluster qualification. OCP 4.22.x requires the separate controller-runtime v0.23.x / Kubernetes 0.35.x runtime line.

## Release gates

Run `make verify`, build the manager image tagged `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0074`, validate the OLM bundle, qualify authenticated dashboard access and RBAC on OCP 4.21.x, and complete the platform and migration evidence listed in the Build 0074 validation checklist.
