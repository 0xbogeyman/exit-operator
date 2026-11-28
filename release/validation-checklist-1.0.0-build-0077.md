# Exit Operator Build 0077 — Release Validation Checklist

## Source and package

- [x] Advance BUILD_NUMBER for the pagination source change.
- [x] Keep exactly one active CSV and retain Build 0076 under release history.
- [x] Set the active CSV upgrade predecessor to Build 0076.
- [ ] Run repository tests, vet and release manifest checks on a supported host.
- [ ] Run the Kubernetes 1.34 envtest suite with successful process cleanup.

## Dashboard

- [x] Add 25, 50 and 100 row page-size choices.
- [x] Reset pagination when the search or phase filter changes.
- [x] Keep CSV export inclusive of all active-filter matches across pages.
- [ ] Complete browser and accessibility validation.

## Platform and publication

- [ ] Build, scan and publish the Build 0077 manager image.
- [ ] Validate the OLM bundle and upgrade path from Build 0076.
- [ ] Qualify manager behavior on OCP 4.21.x / Kubernetes 1.34.
- [ ] Build and qualify the separate OCP 4.22.x runtime.
- [ ] Complete provider migration integration and live migration acceptance.