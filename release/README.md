# Exit Operator release engineering

The current source release is **v1.0.0-build-0075**. The release line remains 1.0.0, API group remains `tools.kerketta.org`, and the project license remains GNU GPLv3.

Build 0075 carries forward controller-runtime v0.22.5 with Kubernetes 1.34 libraries and remains restricted to OCP 4.21.x. OCP 4.22.x uses Kubernetes 1.35 and requires a separate v0.23.x / 0.35.x runtime build. The active OLM CSV advertises OCP 4.21 as the maximum compatible minor.

Build 0075 adds plan search, phase filtering, filtered CSV export and clearing displayed data on disconnect to the authenticated read-only dashboard. No user binding is created automatically. Focused dashboard/release package tests and UI smoke checks passed in a local validation snapshot; full make verify remains pending. The inherited Build 0073 envtest suite, container build, OLM validation and live qualification still need successful verification. The previously confirmed Build 0073 Actions runs ended in `startup_failure` with zero jobs; they do not record test results.

A source commit is not a published release. Before release sign-off, complete Go tests/vet/build, container build and scan, OLM bundle validation, image publication/signing, OCP 4.21 manager E2E, the separate OCP 4.22 runtime build and its E2E, and destination adapter integration tests. See [Build 0075 validation checklist](validation-checklist-1.0.0-build-0075.md), [Build 0075 test status](../docs/test-status-1.0.0-build-0075.md), [Build 0073 envtest notes](../docs/envtest-1.0.0-build-0073.md) and [Build 0073 test status](../docs/test-status-1.0.0-build-0073.md).
