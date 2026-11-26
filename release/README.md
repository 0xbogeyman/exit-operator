# Exit Operator release engineering

The current source release is **v1.0.0-build-0071**. The release line remains 1.0.0, API group remains `tools.kerketta.org`, and the project license remains GNU GPLv3.

Build 0071 adds a controller-runtime manager, namespaced TransferSession preflight reconciliation, SecurityProfile watches, status conditions, Lease leader election, health/readiness probes and the manager container build. The OLM bundle contains one active CSV with its owned CRDs; historical CSVs are retained under `release/history/`.

A source commit is not a published release. Before release sign-off, complete Go tests/vet/build, container build and scan, OLM bundle validation, image publication/signing, OCP 4.21/4.22 manager E2E, and destination adapter integration tests. See [Build 0071 validation checklist](validation-checklist-1.0.0-build-0071.md) and [test status](../docs/test-status-1.0.0-build-0071.md).
