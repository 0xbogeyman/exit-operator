# Exit Operator v1.0.0 Build 0075 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0075
- Identifier: `v1.0.0-build-0075`
- API group: `tools.kerketta.org`
- OLM predecessor: `exit-operator.v1.0.0-build-0074`
- Runtime target: OCP 4.21.x / Kubernetes 1.34
- CI runner target: self-hosted GitHub Actions runner; availability unresolved
- Release state: source changes proposed in draft PR #2; image publication and qualification are pending

## Build contents

Build 0075 carries forward the Build 0074 controller-runtime manager and Kubernetes 1.34 envtest coverage. It adds a manager-served, read-only dashboard plan workspace with search, phase filtering and filtered CSV export. Disconnect clears the token and visible cluster data; viewer-identity Kubernetes RBAC remains in force. The OLM bundle includes the dashboard Service and a namespaced list-only viewer Role; no RoleBinding is created automatically. Manual installation instructions apply the Service and Role and bind access to chosen users.

## Evidence boundary

Focused local checks passed for go test ./pkg/dashboard ./pkg/release -count=1, JavaScript syntax, source/embedded asset equality, and a mock-DOM UI smoke scenario. Full make verify, browser validation, image build, OLM validation and live OCP qualification remain pending.

On UI commit 8327eefc1d95e779ddfe93cc7d77f4ff037a8b22, PR run 46120462517 ended in startup_failure; its jobs endpoint returned an empty list, so no workflow steps ran. The self-hosted runner availability cause remains unresolved.

## Release gates

Run `make verify`, build the manager image tagged `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0075`, validate the OLM bundle, qualify authenticated dashboard access and RBAC on OCP 4.21.x, and complete the platform and migration evidence listed in the Build 0075 validation checklist.

At parent revision `67a0e8bcd131fb8551cb026066ad855edbcf60b6`, run [46113965437](https://github.com/0xbogeyman/exit-operator/actions/runs/46113965437) ended in `startup_failure`; its jobs endpoint returned an empty list, so no workflow steps ran. Build 0075 has no completed checks yet. The self-hosted runner availability cause is unresolved.
