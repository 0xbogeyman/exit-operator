# Exit Operator release engineering

The current source release is **v1.0.0-build-0076**. The release line remains 1.0.0, API group remains `tools.kerketta.org`, and the project license remains GNU GPLv3.

Build 0076 carries forward controller-runtime v0.22.5 with Kubernetes 1.34 libraries and remains restricted to OCP 4.21.x. OCP 4.22.x uses Kubernetes 1.35 and requires a separate v0.23.x / 0.35.x runtime build. The active OLM CSV advertises OCP 4.21 as the maximum compatible minor.

Build 0076 adds a responsive overview, phase distribution, recent-session details, search, phase filtering and filtered CSV export. No user binding is created automatically. Dashboard/release/controller package tests pass locally without envtest assets; the explicit envtest assertions reached teardown but Windows cleanup returned an unsupported-signal error. Full make verify, container build, OLM validation and live qualification remain pending. The previously confirmed Build 0073 Actions runs ended in `startup_failure` with zero jobs; they do not record test results.

A source commit is not a published release. Before release sign-off, complete Go tests/vet/build, container build and scan, OLM bundle validation, image publication/signing, OCP 4.21 manager E2E, the separate OCP 4.22 runtime build and its E2E, and destination adapter integration tests. See [Build 0076 validation checklist](validation-checklist-1.0.0-build-0076.md), [Build 0076 test status](../docs/test-status-1.0.0-build-0076.md), [Build 0073 envtest notes](../docs/envtest-1.0.0-build-0073.md) and [Build 0073 test status](../docs/test-status-1.0.0-build-0073.md).
