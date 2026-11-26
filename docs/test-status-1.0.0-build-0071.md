# Exit Operator Build 0071 — Test Status

## New test coverage

| Test area | Added in repository | Execution status |
|---|---|---|
| Successful TransferSession preflight status | Yes | Pending execution |
| Cross-minor OCP/OpenShift Virtualization rejection | Yes | Pending execution |
| Missing SecurityProfile handling | Yes | Pending execution |
| SecurityProfile watch-to-TransferSession mapping | Implemented in controller; dedicated test pending | Not run |
| Status subresource schema | Updated | CRD/OLM validation pending |
| Leader election and health/readiness endpoints | Implemented | Runtime cluster test pending |
| Container image build | Dockerfile added | Build pending |
| OCP 4.21.x + Virtualization 4.21.x | Inherited Build 0069 targeted unit-test evidence | Manager E2E pending |
| OCP 4.22.x + Virtualization 4.22.x | Inherited Build 0069 targeted unit-test evidence | Manager E2E pending |

## Environment limitation

The repository was inspected at the latest main-branch head before this change. The execution environment has Go 1.23.2, below the new module minimum of Go 1.24.0. Outbound DNS/network access is also unavailable, so the new controller-runtime dependencies could not be downloaded and the new tests, vet, build and container build were not run locally.

The latest observed Build 0070 GitHub Actions runs ended with `startup_failure` before any jobs started. This is not a passing CI result and does not establish a code failure. Build 0071 CI must complete successfully before the new implementation is marked verified.

## Platform qualification boundary

- OCP 4.21.x / OpenShift Virtualization 4.21.x: prior targeted version-alignment unit tests are recorded in Build 0069 evidence; no Build 0071 manager cluster E2E.
- OCP 4.22.x / OpenShift Virtualization 4.22.x: prior targeted version-alignment unit tests are recorded in Build 0069 evidence; no Build 0071 manager cluster E2E.
- OCP 4.16.x–4.20.x and 5.x.x: parser acceptance only; controller-runtime deployment qualification is planned.
- All destination adapters and live migration paths: not implemented or tested.

Do not use this test-status file as production certification. See [controller-runtime implementation notes](controller-runtime-1.0.0-build-0071.md) and the [release validation checklist](../release/validation-checklist-1.0.0-build-0071.md).
