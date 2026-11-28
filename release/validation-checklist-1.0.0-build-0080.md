# Exit Operator Build 0080 — Release Validation Checklist

## Source and metadata

- [x] Advance `BUILD_NUMBER` for the Security Profiles CSV export source change.
- [x] Keep one active CSV, with Build 0079 retained under release history.
- [x] Set the active CSV upgrade predecessor to Build 0079.
- [x] Keep manager image, release manifest, documentation, and dashboard build labels on Build 0080.
- [x] Preserve the OCP 4.21.x / Kubernetes 1.34 manager boundary.
- [x] Export only displayed, already-authorized fields; add no API permissions.

## Local validation

- [x] Run repository Go tests without envtest assets and record the exact command/result.
- [x] Run `go vet ./...` and build the Windows manager binary.
- [x] Check dashboard syntax, embedded asset equality, CSV behavior, and release metadata.
- [ ] Run full envtest on a host with supported process cleanup.

## Release gates

- [ ] Resolve GitHub Actions startup failures and obtain a run with jobs that complete.
- [ ] Build and scan the manager image; publish and sign it before OLM installation.
- [ ] Validate the bundle/catalog and perform browser accessibility checks.
- [ ] Qualify manager behavior on OCP 4.21.x.
- [ ] Build and qualify a separate OCP 4.22.x runtime before claiming support there.
- [ ] Complete destination adapter integration and migration E2E before describing migration execution as available.
