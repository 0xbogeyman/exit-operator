# Exit Operator v1.0.0 Build 0081 — Release Manifest

- Build: 0081
- Active CSV: `bundle/manifests/exit-operator.v1.0.0-build-0081.clusterserviceversion.yaml`
- Upgrade predecessor: Build 0080
- Image reference: `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0081`
- Runtime: OCP 4.21.x / Kubernetes 1.34; OCP 4.22.x requires a separate runtime build.
- Dashboard: authenticated, namespaced, read-only access. Overview phase controls navigate to the matching TransferSessions filter.

Build 0081 adds client-side phase drill-down over data already returned by the read-only API. It adds no API calls, Kubernetes permissions, CRDs, or migration operations. The active CSV advertises OCP 4.21 as the maximum compatible minor and replaces Build 0080.

The source commit is not a published or qualified release. See the [test status](test-status-1.0.0-build-0081.md) and [validation checklist](../release/validation-checklist-1.0.0-build-0081.md) for local results and outstanding gates.
