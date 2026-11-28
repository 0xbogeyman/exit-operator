# Exit Operator v1.0.0 Build 0080 — Release Manifest

- Build: 0080
- Active CSV: `bundle/manifests/exit-operator.v1.0.0-build-0080.clusterserviceversion.yaml`
- Upgrade predecessor: Build 0079
- Image reference: `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0080`
- Runtime: OCP 4.21.x / Kubernetes 1.34; OCP 4.22.x requires a separate runtime build.
- Dashboard: authenticated, namespaced, read-only access. Security Profiles search results can be downloaded as CSV.

Build 0080 adds a browser-side export over visible Security Profile fields already returned by the read-only API. CSV quoting and formula neutralization are applied. No API calls, Kubernetes permissions, CRDs, or migration operations are added. The active CSV advertises OCP 4.21 as the maximum compatible minor and replaces Build 0079.

The source commit is not a published or qualified release. See the [test status](test-status-1.0.0-build-0080.md) and [validation checklist](../release/validation-checklist-1.0.0-build-0080.md) for local results and outstanding gates.
