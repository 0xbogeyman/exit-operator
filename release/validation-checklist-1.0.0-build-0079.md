# Exit Operator Build 0079 — Release Validation Checklist

## Source and metadata

- [x] Advance `BUILD_NUMBER` for the Security Profiles search source change.
- [x] Keep one active CSV, with Build 0078 retained under release history.
- [x] Set the active CSV upgrade predecessor to Build 0078.
- [x] Keep manager image, release manifest, documentation, and dashboard build labels on Build 0079.
- [x] Preserve the OCP 4.21.x / Kubernetes 1.34 manager boundary.
- [x] Keep Security Profiles search in the browser over already-authorized data; add no API permissions.

## Local validation

- [ ] Run repository Go tests without envtest assets and record the exact command/result.
- [ ] Run `go vet ./...` and build the Windows manager binary.
- [ ] Check dashboard syntax, embedded asset equality, search interactions, and release metadata.
- [ ] Run full envtest on a host with supported process cleanup.

## Release gates

- [ ] Resolve GitHub Actions startup failures and obtain a run with jobs that complete.
- [ ] Build and scan the manager image; publish and sign it before OLM installation.
- [ ] Validate the bundle/catalog and perform browser accessibility checks.
- [ ] Qualify manager behavior on OCP 4.21.x.
- [ ] Build and qualify a separate OCP 4.22.x runtime before claiming support there.
- [ ] Complete destination adapter integration and migration E2E before describing migration execution as available.
