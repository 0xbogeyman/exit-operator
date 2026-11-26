# Exit Operator release engineering

The current source release is **v1.0.0-build-0073**. The release line remains 1.0.0, API group remains `tools.kerketta.org`, and the project license remains GNU GPLv3.

Build 0073 uses controller-runtime v0.22.5 with Kubernetes 1.34 libraries and is restricted to OCP 4.21.x. OCP 4.22.x uses Kubernetes 1.35 and requires a separate v0.23.x / 0.35.x runtime build. The active OLM CSV advertises OCP 4.21 as the maximum compatible minor. The OCP 4.22 envtest case is not manager-runtime evidence.

Build 0073 adds Kubernetes 1.34 expanded envtest coverage for OCP 4.21.x and 4.22.x source/Virtualization preflight, cross-minor rejection, status updates and SecurityProfile watch requeue; the previous Build 0072 Actions attempt ended in startup_failure with zero jobs. Build 0073 Actions run [45880917846](https://github.com/0xbogeyman/exit-operator/actions/runs/45880917846) ended in startup_failure with zero jobs and no job records; test execution remains pending. The OLM bundle contains one active CSV with its owned CRDs; historical CSVs are retained under `release/history/`.

A source commit is not a published release. Before release sign-off, complete Go tests/vet/build, container build and scan, OLM bundle validation, image publication/signing, OCP 4.21 manager E2E, the separate OCP 4.22 runtime build and its E2E, and destination adapter integration tests. See [Build 0073 validation checklist](validation-checklist-1.0.0-build-0073.md), [envtest notes](../docs/envtest-1.0.0-build-0073.md) and [test status](../docs/test-status-1.0.0-build-0073.md).
