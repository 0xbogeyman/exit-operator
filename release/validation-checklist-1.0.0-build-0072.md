# Exit Operator Build 0072 — Release Validation Checklist

## Kubernetes 1.34 envtest integration

- [x] Add envtest integration test using controller-runtime v0.22.5.
- [x] Provision upstream Kubernetes 1.34 API server/etcd assets through pinned setup-envtest v0.22.5.
- [x] Install canonical TransferSession and SecurityProfile CRDs in envtest.
- [x] Assert aligned OCP 4.21 / OpenShift Virtualization 4.21 preflight.
- [x] Assert cross-minor OCP 4.21 / OpenShift Virtualization 4.22 rejection.
- [x] Assert status-subresource conditions and phase updates.
- [x] Assert SecurityProfile watch requeues dependent TransferSessions.
- [x] Assert execution and activation remain disabled after preflight.
- [x] Wire envtest into Makefile `test` and CI `make verify`.
- [x] Synchronize README, installation guide, changelog, roadmap, About, OLM bundle and release metadata.
- [ ] Execute envtest suite in GitHub Actions.
- [ ] Execute `go vet ./...`.
- [ ] Execute `go build ./cmd/exit-operator`.
- [ ] Build manager container image.
- [ ] Validate OLM bundle with operator-sdk / bundle tooling.
- [ ] Publish and scan Build 0072 manager image.

## Platform validation

- [ ] Install and test Build 0072 on OCP 4.21.x with OpenShift Virtualization 4.21.x.
- [ ] Validate leader election, health/readiness probes and NetworkPolicy behavior on OCP 4.21.
- [ ] Build a separate controller-runtime v0.23.x / Kubernetes 0.35.x runtime for OCP 4.22.x.
- [ ] Install and test the OCP 4.22 runtime on OCP 4.22.x with OpenShift Virtualization 4.22.x.
- [ ] Validate OCP 4.16.x–4.20.x and 5.x.x runtime compatibility.

## Migration execution

- [ ] Implement read-only ClusterVersion, OpenShift Virtualization CSV, HyperConverged and KubeVirt discovery.
- [ ] Implement Proxmox VE REST client, token authentication and TLS verification.
- [ ] Implement node/storage/bridge discovery, disk import, task polling and idempotent VM configuration.
- [ ] Implement transfer integrity, destination readiness, activation and rollback.
- [ ] Run provider integration and live migration E2E.

## Release decision

Build 0072 is a test-coverage milestone, not a production-qualified release. The envtest suite is present but execution is pending CI startup and completion. Envtest is not a live OCP cluster test. The manager remains restricted to Kubernetes 1.34 / OCP 4.21.x; do not install it on OCP 4.22.x. Do not describe any destination pathway as an implemented migration adapter.
