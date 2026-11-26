# Exit Operator Build 0073 — Release Validation Checklist

## Expanded Kubernetes 1.34 envtest coverage

- [x] Retain the real API-server/etcd envtest control plane and canonical CRDs.
- [x] Assert matching OCP 4.21.x / OpenShift Virtualization 4.21.x preflight.
- [x] Assert matching OCP 4.22.x / OpenShift Virtualization 4.22.x preflight as a source-pair contract only.
- [x] Assert cross-minor rejection in both directions.
- [x] Assert execution and activation remain disabled after aligned preflight.
- [x] Retain status-subresource and SecurityProfile watch/requeue coverage.
- [x] Add manual workflow_dispatch support.
- [x] Synchronize README, installation guide, changelog, roadmap, About, manager image, OLM bundle and release metadata.
- [ ] Execute envtest suite in GitHub Actions.
- [ ] Execute `go vet ./...`, `go build ./cmd/exit-operator` and `make verify`.
- [ ] Build manager container image and validate OLM bundle.
- [ ] Publish and scan Build 0073 manager image.

## Platform validation

- [ ] Install and test Build 0073 on OCP 4.21.x with OpenShift Virtualization 4.21.x.
- [ ] Validate leader election, health/readiness probes and NetworkPolicy behavior on OCP 4.21.
- [ ] Build a separate controller-runtime v0.23.x / Kubernetes 0.35.x runtime for OCP 4.22.x.
- [ ] Install and test the OCP 4.22 runtime on OCP 4.22.x with OpenShift Virtualization 4.22.x.

## Migration execution

- [ ] Implement read-only ClusterVersion, OpenShift Virtualization CSV, HyperConverged and KubeVirt discovery.
- [ ] Implement Proxmox VE REST client, token authentication and TLS verification.
- [ ] Implement node/storage/bridge discovery, disk import, task polling and idempotent VM configuration.
- [ ] Implement transfer integrity, destination readiness, activation and rollback.
- [ ] Run provider integration and live migration E2E.

## Release decision

Build 0073 is an expanded test-coverage milestone, not a production-qualified release. The new envtest cases are committed but have not executed successfully. The 4.22 test validates only version-pair preflight logic on an upstream Kubernetes 1.34 test API server. The manager remains restricted to Kubernetes 1.34 / OCP 4.21.x.
