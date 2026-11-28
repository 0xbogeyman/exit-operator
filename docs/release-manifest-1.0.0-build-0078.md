# Exit Operator v1.0.0 Build 0078 — Release Manifest

- Release: 1.0.0
- Build: 0078
- API group: tools.kerketta.org
- Runtime target: OCP 4.21.x / Kubernetes 1.34
- Controller runtime: v0.22.5
- Active CSV: `bundle/manifests/exit-operator.v1.0.0-build-0078.clusterserviceversion.yaml`
- Upgrade predecessor: Build 0077
- Dashboard: authenticated, namespaced, read-only API access; TransferSession rows paginate at 25, 50 or 100 per page and sort by creation time, name or phase.
- Export boundary: CSV contains all records matching active filters across every page in the selected order.
- Image reference: `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0078`

## Release boundary

Build 0078 adds client-side sorting to the dashboard. It does not change manager dependencies, Kubernetes API permissions, or platform scope. OCP 4.22.x manager runtime support still requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x build.

No provider adapter execution, disk transfer, destination VM creation, VM-level progress, activation, cutover, cancellation or rollback is included. The Build 0078 source commit is not a published or qualified release.

## Verification record

The preceding Build 0077 head run [46147034187](https://github.com/0xbogeyman/exit-operator/actions/runs/46147034187) and Build 0078 PR runs [46151354290](https://github.com/0xbogeyman/exit-operator/actions/runs/46151354290) and [46151753833](https://github.com/0xbogeyman/exit-operator/actions/runs/46151753833) ended in `startup_failure` with empty job lists, so no workflow step ran. Local Build 0078 verification is recorded in [test status](test-status-1.0.0-build-0078.md). Clean envtest teardown, full `make verify`, image build, OLM validation, browser checks and live OCP 4.21 qualification remain release gates.
