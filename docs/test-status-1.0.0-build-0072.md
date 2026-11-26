# Exit Operator Build 0072 — Test Status

## Added test coverage

| Test area | Added | Execution status |
|---|---|---|
| Kubernetes 1.34 envtest control plane | Yes | Pending CI |
| Canonical CRD installation and schema acceptance | Yes | Pending CI |
| TransferSession status subresource update | Yes | Pending CI |
| Matching OCP/OpenShift Virtualization 4.21.x preflight | Yes | Pending CI |
| Cross-minor OCP 4.21 / Virtualization 4.22 rejection | Yes | Pending CI |
| SecurityProfile watch and dependent session requeue | Yes | Pending CI |
| ExecutionReady / ActivationReady remain false | Yes | Pending CI |
| Existing fake-client reconciler tests | Yes | Pending execution |
| Kubernetes 1.34 startup accepted / 1.35 rejected | Yes | Pending execution |
| Go vet, build, manifest checks and container image | Existing CI targets | Pending CI |
| OLM bundle validation | No dedicated operator-sdk execution yet | Pending |
| Live OCP 4.21 cluster test | Not run | Pending |
| OCP 4.22 manager runtime | Separate v0.23.x / v0.35.x build required | Planned |
| Destination provider E2E | Not implemented | Planned |

## Execution environment and CI

The envtest test is committed in `controllers/transfer_session_envtest_test.go`. `make test` installs setup-envtest v0.22.5 and Kubernetes 1.34 binaries, sets `KUBEBUILDER_ASSETS`, and runs `go test ./...`. CI invokes this through `make verify`.

The test skips if `KUBEBUILDER_ASSETS` is absent. A direct `go test ./...` without assets is not evidence that the envtest case ran.

The Build 0072 Actions attempt ended in `startup_failure` with zero jobs. The previous Build 0071 run also failed before job startup. GitHub rejected a retry with HTTP 403 (the workflow run cannot be retried). No test job executed. This is an Actions startup/infrastructure failure, not a test pass and not a code-level test failure; execution results must remain pending.

The previous local execution environment had Go 1.23.2, below the module's Go 1.24 minimum, and no outbound DNS/network access for dependency downloads. No local test, vet, build or image result is claimed in this report.

## Platform qualification boundary

- **OCP 4.21.x / OpenShift Virtualization 4.21.x:** controller-runtime v0.22.5 and Kubernetes libraries v0.34.3 align with Kubernetes 1.34. Envtest is added but not executed; live OCP 4.21 qualification remains pending.
- **OCP 4.22.x / OpenShift Virtualization 4.22.x:** OCP uses Kubernetes 1.35. Build 0072 is unsupported on this manager runtime and exits at startup. A separate controller-runtime v0.23.x / Kubernetes 0.35.x build is planned.
- **OCP 4.16.x–4.20.x and 5.x.x:** parser contract only; no manager runtime qualification.
- **All destination providers:** pathway catalog only; no production adapter or live migration E2E.

Existing Build 0069 OCP/OpenShift Virtualization alignment unit-test evidence is distinct from manager-runtime compatibility and live cluster qualification. See [Build 0071 controller-runtime notes](controller-runtime-1.0.0-build-0071.md), [Build 0072 envtest notes](envtest-1.0.0-build-0072.md) and the [Build 0072 release checklist](../release/validation-checklist-1.0.0-build-0072.md).
