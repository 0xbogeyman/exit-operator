# Exit Operator Build 0075 — Release Validation Checklist

## Source and automated verification

- [ ] Run make verify successfully, including Kubernetes 1.34 envtest.
- [ ] Confirm dashboard authentication tests pass and viewer RBAC remains list-only.
- [ ] Confirm dashboard HTML source and embedded asset are identical.
- [ ] Verify plan search includes session metadata and condition text.
- [ ] Verify phase filtering and empty-result messaging.
- [ ] Verify CSV export includes only visible rows, quotes cells and neutralizes spreadsheet formulas.
- [ ] Verify disconnect clears the token and rendered cluster data.
- [ ] Build and scan the Build 0075 manager image.
- [ ] Validate the OLM bundle has one active CSV, retains Build 0074 history, and upgrades from Build 0074.
- [ ] Verify the dashboard JavaScript and layout in supported browsers.

## Platform and dashboard

- [ ] Install on OCP 4.21.x / Kubernetes 1.34.
- [ ] Verify port-forward access and user-scoped read-only RBAC.
- [ ] Confirm unauthorized reads clear stale displayed data.
- [ ] Confirm the base NetworkPolicy continues to block pod ingress to port 8082.
- [ ] Complete live OCP 4.21.x manager qualification.

## Migration capability and release

- [ ] Keep provider execution, Mapping APIs, per-VM progress and migration actions marked unavailable until implemented and qualified.
- [ ] Qualify a separate OCP 4.22.x runtime using controller-runtime v0.23.x / Kubernetes 0.35.x.
- [ ] Complete provider adapter, migration E2E, image publication/signing and catalog release gates.

Build 0075 remains development work until the pending checks above have evidence.
