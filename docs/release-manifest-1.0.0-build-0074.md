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

At inspected revision `3f92789bf7f79d9695c0a9f8a4579e748d95e927`, runs [46113179407](https://github.com/0xbogeyman/exit-operator/actions/runs/46113179407) and [46113182696](https://github.com/0xbogeyman/exit-operator/actions/runs/46113182696) ended in `startup_failure` with zero jobs and a workflow path that did not match the repository CI workflow; no tests ran.

The manager remains restricted to Kubernetes 1.34 / OCP 4.21.x. Build 0074 does not implement provider execution, VM-level transfer progress, mappings, migration actions, public Route exposure, or live cluster qualification. OCP 4.22.x requires the separate controller-runtime v0.23.x / Kubernetes 0.35.x runtime line.

## Release gates

Run `make verify`, build the manager image tagged `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0074`, validate the OLM bundle, qualify authenticated dashboard access and RBAC on OCP 4.21.x, and complete the platform and migration evidence listed in the Build 0074 validation checklist.

At inspected Build 0074 revision `62ee0a43120c8c811913986e05ba873d7e3d0b8c`, runs [46113807787](https://github.com/0xbogeyman/exit-operator/actions/runs/46113807787) and [46113764138](https://github.com/0xbogeyman/exit-operator/actions/runs/46113764138) ended in `startup_failure`; both jobs endpoints returned empty lists, so no workflow steps or tests ran. The workflow is configured for the self-hosted runner. Its exact availability cause is unresolved; verify the registered runner is available and Idle. New commits require fresh checks.
