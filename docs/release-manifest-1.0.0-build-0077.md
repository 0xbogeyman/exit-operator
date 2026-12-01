# Exit Operator v1.0.0 Build 0077 — Release Manifest

- Release: 1.0.0
- Build: 0077
- API group: tools.kerketta.org
- Runtime target: OCP 4.21.x / Kubernetes 1.34
- Controller runtime: v0.22.5
- Active CSV: bundle/manifests/exit-operator.v1.0.0-build-0077.clusterserviceversion.yaml
- Upgrade predecessor: Build 0076
- Dashboard: authenticated, namespaced, read-only API access; TransferSession rows paginate at 25, 50 or 100 per page.
- Export boundary: CSV includes all records matching the active filters across pages.
- Image reference: ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0077

## Release boundary

Build 0077 adds client-side pagination to the TransferSessions view. It does not change manager dependencies or platform scope. OCP 4.22.x manager runtime support still requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x build.

No provider adapter execution, disk transfer, destination VM creation, VM-level progress, activation, cutover, cancellation or rollback is included. The Build 0077 source commit is not a published or qualified release.

## Verification record

The Build 0076 head had pre-Build 0077 Actions runs 46143625617, 46143537224 and 46143513589 (pull request), plus 46143509819 (push). They ended in startup_failure with empty job lists, so no workflow step executed.

Local Build 0077 verification is recorded in the matching test-status document after execution. Clean envtest teardown, full make verify, image build, OLM validation, browser checks and live OCP 4.21 qualification remain release gates.