# Exit Operator v1.0.0 Build 0079 — Release Manifest

- Build: 0079
- Active CSV: `bundle/manifests/exit-operator.v1.0.0-build-0079.clusterserviceversion.yaml`
- Upgrade predecessor: Build 0078
- Image reference: `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0079`
- Runtime: OCP 4.21.x / Kubernetes 1.34; OCP 4.22.x requires a separate runtime build.
- Dashboard: authenticated, namespaced, read-only access. Security Profiles search matches profile, namespace, allowed namespace, and policy requirement text in the browser.

Build 0079 changes dashboard presentation only. It does not add API calls, Kubernetes permissions, CRDs, or migration operations. The active CSV advertises OCP 4.21 as the maximum compatible minor and replaces Build 0078.

The source commit is not a published or qualified release. See the [test status](test-status-1.0.0-build-0079.md) and [validation checklist](../release/validation-checklist-1.0.0-build-0079.md) for local results and outstanding gates.
