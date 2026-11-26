# Exit Operator OLM bundle

The active bundle is Build 0071. It contains exactly one active ClusterServiceVersion under `bundle/manifests/` and the two owned CRDs. Historical CSVs are retained under `release/history/` so they do not contaminate the active OLM bundle directory.

Build 0071 uses controller-runtime v0.22.5 and Kubernetes 1.34 libraries. Its manager runtime target is OCP 4.21.x only. The CSV advertises OCP 4.21 as its maximum compatible minor through `olm.maxOpenShiftVersion`; OCP 4.22 runtime support requires a separate v0.23.x / Kubernetes 0.35.x build.

The bundle adds the controller-runtime manager, TransferSession preflight reconciliation, SecurityProfile watches, status conditions, Lease leader election and health/readiness probes. Build 0070's Proxmox VE provider pathway catalog and shared multi-disk adapter interface remain in place.

The CSV references `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0071`. That image must be built, scanned and published before OLM installation. Bundle metadata is not equivalent to a published OperatorHub release. Operator SDK bundle validation, image signing, vulnerability scanning, registry publication, catalog validation and live platform tests remain release gates.
