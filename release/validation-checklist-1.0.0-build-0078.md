# Exit Operator Build 0078 — Release Validation Checklist

## Source and package

- [x] Advance BUILD_NUMBER for the dashboard sorting source change.
- [x] Keep exactly one active CSV and retain Build 0077 under release history.
- [x] Set the active CSV upgrade predecessor to Build 0077.
- [ ] Run repository Go tests, vet and release manifest checks on a supported host.
- [ ] Run the Kubernetes 1.34 envtest suite with successful process cleanup.

## Dashboard

- [x] Add newest, oldest, name and phase sort choices.
- [x] Apply active filters before sorting and pagination.
- [x] Reset to page one when sort, search or phase changes.
- [x] Keep CSV export inclusive of all active-filter matches in the chosen order.
- [ ] Complete browser and accessibility validation.

## Platform and publication

- [ ] Build, scan and publish the Build 0078 manager image.
- [ ] Validate the OLM bundle and upgrade path from Build 0077.
- [ ] Qualify manager behavior on OCP 4.21.x / Kubernetes 1.34.
- [ ] Build and qualify the separate OCP 4.22.x runtime.
- [ ] Complete destination-specific integration and live migration acceptance.
