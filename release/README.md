# Exit Operator release engineering

The current source release is **v1.0.0-build-0081**. The release line remains 1.0.0, API group remains `tools.kerketta.org`, and the project license remains GNU GPLv3.

Build 0081 carries forward controller-runtime v0.22.5 with Kubernetes 1.34 libraries and remains restricted to OCP 4.21.x. OCP 4.22.x uses Kubernetes 1.35 and requires a separate v0.23.x / 0.35.x runtime build. The active OLM CSV advertises OCP 4.21 as the maximum compatible minor.

Build 0081 adds keyboard-accessible Overview phase drill-down into the filtered TransferSessions table. Build 0080 Security Profiles export remains browser-side, quotes CSV fields, neutralizes formula-like values and adds no permission. Local test results are recorded in the Build 0081 test-status document. Build 0081 push run [46165607648](https://github.com/0xbogeyman/exit-operator/actions/runs/46165607648) and pull-request run [46165612404](https://github.com/0xbogeyman/exit-operator/actions/runs/46165612404) ended in `startup_failure` with zero jobs. Full envtest teardown, container build, OLM validation, browser checks and live qualification remain pending.

A source commit is not a published release. Before release sign-off, complete Go tests/vet/build, container build and scan, OLM bundle validation, image publication/signing, OCP 4.21 manager E2E, the separate OCP 4.22 runtime build and its E2E, and destination adapter integration tests. See [Build 0081 validation checklist](validation-checklist-1.0.0-build-0081.md), [Build 0081 test status](../docs/test-status-1.0.0-build-0081.md), [Build 0073 envtest notes](../docs/envtest-1.0.0-build-0073.md) and [Build 0073 test status](../docs/test-status-1.0.0-build-0073.md).
