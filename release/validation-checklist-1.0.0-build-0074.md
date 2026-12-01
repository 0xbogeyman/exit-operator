# Exit Operator Build 0074 — Release Validation Checklist

## Source and automated verification

- [ ] Run `make verify` successfully, including Kubernetes 1.34 envtest.
- [ ] Confirm dashboard authentication tests pass and viewer RBAC is list-only.
- [ ] Confirm dashboard HTML source and embedded asset are identical.
- [ ] Build and scan the Build 0074 manager image.
- [ ] Validate the OLM bundle and its single active CSV, Service, viewer Role and CRDs.
- [ ] Verify the active CSV replaces Build 0073 and does not self-replace.
- [ ] Verify the dashboard source matches the embedded asset and its JavaScript loads in a browser.

## Platform and dashboard

- [ ] Install on OCP 4.21.x / Kubernetes 1.34.
- [ ] Verify the OLM-created Service and Role and manually bind only intended viewers.
- [ ] Verify port-forward access, token rejection, allowed reads, denied reads and token clearing in a browser.
- [ ] Confirm the base NetworkPolicy blocks pod ingress to port 8082.
- [ ] Complete live OCP 4.21.x manager qualification.

## Migration capability and release

- [ ] Keep provider execution, Mapping APIs, per-VM progress and migration actions marked unavailable until implemented and qualified.
- [ ] Qualify a separate OCP 4.22.x runtime using controller-runtime v0.23.x / Kubernetes 0.35.x.
- [ ] Complete provider adapter, migration E2E, image publication/signing and catalog release gates.

Build 0074 is development work until the pending checks above have evidence. Source and manifests alone do not constitute a verified release.
