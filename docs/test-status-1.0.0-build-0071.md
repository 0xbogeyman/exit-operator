# Exit Operator Build 0071 — Test Status

## New test coverage

| Test area | Added in repository | Execution status |
|---|---|---|
| Successful TransferSession preflight status | Yes | Pending execution |
| Cross-minor OCP/OpenShift Virtualization rejection | Yes | Pending execution |
| Missing SecurityProfile handling | Yes | Pending execution |
| Kubernetes 1.34 startup accepted | Yes | Pending execution |
| Kubernetes 1.35 startup rejected | Yes | Pending execution |
| SecurityProfile watch-to-TransferSession mapping | Implemented in controller; dedicated test pending | Not run |
| Status subresource schema | Updated | CRD/OLM validation pending |
| Leader election and health/readiness endpoints | Implemented | Runtime cluster test pending |
| Container image build | Dockerfile added | Build pending |

## Environment limitation

The repository was inspected at the latest main-branch head before this change. The execution environment has Go 1.23.2, below the module minimum of Go 1.24.0. Outbound DNS/network access is also unavailable, so the new controller-runtime dependencies could not be downloaded and the new tests, vet, build and container build were not run locally.

The GitHub Actions run for Build 0071 ended with `startup_failure` before any jobs started. GitHub returned 403 when a retry was requested, and the run has no job records. This is an infrastructure/startup blocker, not a passing CI result and not evidence of a code failure. Build 0071 CI must complete successfully before the implementation is marked verified.

## Platform qualification boundary

- OCP 4.21.x / OpenShift Virtualization 4.21.x: controller-runtime v0.22.5 and client-go v0.34.3 align with Kubernetes 1.34; manager install/reconcile E2E has not run.
- OCP 4.22.x / OpenShift Virtualization 4.22.x: OCP uses Kubernetes 1.35; Build 0071's v0.22.x / v0.34.x manager is explicitly unsupported and fails its startup version guard. A separate v0.23.x / v0.35.x build is planned.
- OCP 4.16.x–4.20.x and 5.x.x: parser acceptance only; no manager runtime qualification.
- All destination adapters and live migration paths: not implemented or tested.

Build 0069's OCP/OpenShift Virtualization alignment unit tests are not manager runtime compatibility evidence. Do not use this test-status file as production certification. See [controller-runtime implementation notes](controller-runtime-1.0.0-build-0071.md) and the [release validation checklist](../release/validation-checklist-1.0.0-build-0071.md).
