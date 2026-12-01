# Exit Operator v1.0.0 Build 0076 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0076
- Identifier: `v1.0.0-build-0076`
- API group: `tools.kerketta.org`
- OLM predecessor: `exit-operator.v1.0.0-build-0075`
- Runtime target: OCP 4.21.x / Kubernetes 1.34
- CI runner target: self-hosted GitHub Actions runner; availability unresolved
- Release state: source changes proposed in draft PR #2; image publication and platform qualification remain pending

## Build contents

Build 0076 adds a responsive dashboard overview with session phase distribution and recent sessions, plus a read-only TransferSession detail dialog. The session API now includes destination version. The browser keeps the bearer token in memory, clears it from the input after connect, clears resource views on disconnect or failed reads, and rejects stale refresh results after disconnect. Search, phase filtering and CSV export remain available. Provider execution and migration mutations are not implemented.

The controller now uses unstructured Kubernetes objects for the custom-resource scheme, matching the objects delivered by Kubernetes watch streams. The envtest suite reached its scenario assertions after this change on the local Windows workstation; teardown returned an upstream unsupported-signal error for the API server and etcd. The Makefile pins the standalone `setup-envtest` tool at v0.24.0 and downloads Kubernetes 1.34 assets.

## Evidence boundary

Passed: `go test -mod=mod ./pkg/dashboard ./pkg/release ./controllers -count=1` without envtest assets; JavaScript syntax, embedded-asset equality and mock-DOM interaction checks also passed. The explicit envtest command reached teardown after controller scenarios, but exited non-zero during Windows process cleanup. Full repository verification, browser validation, manager image build, OLM validation and live OCP qualification remain pending.

The latest observed PR runs before Build 0076, [46120650503](https://github.com/0xbogeyman/exit-operator/actions/runs/46120650503) and [46120647250](https://github.com/0xbogeyman/exit-operator/actions/runs/46120647250), ended in `startup_failure` with zero jobs; no workflow step ran.

## Release gates

Run `make verify` on the configured runner, build and scan the manager image tagged `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0076`, validate the OLM bundle, test authenticated access on OCP 4.21.x, and complete platform and migration evidence in the Build 0076 validation checklist.