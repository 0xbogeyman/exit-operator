# Exit Operator Build 0076 — Release Validation Checklist

## Source and automated verification

- [ ] Run repository Go tests, including Kubernetes 1.34 envtest, on a host that supports envtest process cleanup.
- [ ] Run `go vet ./...` and `go build ./cmd/exit-operator`.
- [ ] Confirm dashboard authentication and viewer list-only RBAC tests pass.
- [ ] Confirm the source dashboard and embedded asset are identical and JavaScript parses.
- [ ] Verify overview metrics, phase breakdown and recent-session navigation.
- [ ] Verify the detail dialog renders escaped resource fields and status conditions.
- [ ] Verify search, phase filtering, visible-row CSV and disconnect clearing.
- [ ] Build and scan the Build 0076 manager image.
- [ ] Validate one active OLM CSV, Build 0075 history and the Build 0075 upgrade edge.
- [ ] Inspect desktop and mobile browser layouts.

## Platform and dashboard

- [ ] Install on OCP 4.21.x / Kubernetes 1.34.
- [ ] Verify port-forward access and user-scoped read-only RBAC.
- [ ] Confirm unauthorized reads clear stale displayed data.
- [ ] Confirm the base NetworkPolicy blocks pod ingress to port 8082.
- [ ] Complete live OCP 4.21 manager qualification.

## Migration capability and release

- [ ] Keep provider execution, Mapping APIs, per-VM progress and migration actions unavailable until implemented and qualified.
- [ ] Qualify a separate OCP 4.22 runtime using controller-runtime v0.23.x / Kubernetes 0.35.x.
- [ ] Complete adapter, migration E2E, image publication/signing and catalog release gates.

Build 0076 remains development work until the pending checks have evidence.