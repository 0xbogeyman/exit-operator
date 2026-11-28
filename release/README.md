# Exit Operator release engineering

The current source release is **v1.0.0-build-0077**. The release line remains 1.0.0, API group remains `tools.kerketta.org`, and the project license remains GNU GPLv3.

Build 0077 carries forward controller-runtime v0.22.5 with Kubernetes 1.34 libraries and remains restricted to OCP 4.21.x. OCP 4.22.x uses Kubernetes 1.35 and requires a separate v0.23.x / 0.35.x runtime build. The active OLM CSV advertises OCP 4.21 as the maximum compatible minor.

Build 0077 adds responsive TransferSession pagination at 25, 50 or 100 rows; filters return to page one and CSV includes all filtered records across pages. Local checks passed: repository Go tests with envtest unprovisioned, go vet, Windows binary build, JavaScript syntax, embed consistency and pagination interaction smoke. The prior explicit envtest reached teardown but exited non-zero on unsupported Windows cleanup signals. The latest pre-Build 0077 Actions runs ended in startup_failure with zero jobs. Full make verify, clean envtest teardown, container build, OLM validation, browser checks and live qualification remain pending.

A source commit is not a published release. Before release sign-off, complete Go tests/vet/build, container build and scan, OLM bundle validation, image publication/signing, OCP 4.21 manager E2E, the separate OCP 4.22 runtime build and its E2E, and destination adapter integration tests. See [Build 0077 validation checklist](validation-checklist-1.0.0-build-0077.md), [Build 0077 test status](../docs/test-status-1.0.0-build-0077.md), [Build 0073 envtest notes](../docs/envtest-1.0.0-build-0073.md) and [Build 0073 test status](../docs/test-status-1.0.0-build-0073.md).
