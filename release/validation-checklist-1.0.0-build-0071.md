# Exit Operator Build 0071 — Release Validation Checklist

## Controller-runtime foundation

- [x] Add controller-runtime manager entrypoint and scheme registration.
- [x] Add Kubernetes 1.34 startup version guard and unit tests for 1.34 acceptance / 1.35 rejection.
- [x] Add TransferSession reconciler with source, version, destination and SecurityProfile preflight checks.
- [x] Requeue TransferSessions when their referenced SecurityProfile changes.
- [x] Add explicit PreflightReady, ExecutionReady and ActivationReady conditions.
- [x] Add status subresource schema and observed-generation tracking.
- [x] Add Lease-based leader election and health/readiness endpoints.
- [x] Restrict manager cache and watches to the runtime namespace.
- [x] Add namespaced RBAC for CR reads, status writes and Lease operations.
- [x] Add manager Deployment, restricted container security context and Dockerfile.
- [x] Fix provider catalog ID allocation and preserve the shared multi-disk adapter contract.
- [x] Package one active OLM CSV with its owned CRDs; archive historical CSVs under release/history.
- [x] Advertise OCP 4.21 as the maximum compatible minor for this runtime build.
- [x] Synchronize README, installation guide, changelog, roadmap, About page, OLM CSV and release metadata.
- [ ] Execute `go test ./...` in CI.
- [ ] Execute `go vet ./...` in CI.
- [ ] Execute `go build ./cmd/exit-operator` in CI.
- [ ] Build the manager container image.
- [ ] Validate CRDs and OLM bundle with operator-sdk / bundle tooling.
- [ ] Publish and scan the Build 0071 manager image.

## Platform validation

- [ ] Install and test on OCP 4.21.x with OpenShift Virtualization 4.21.x.
- [ ] Build a separate controller-runtime v0.23.x / Kubernetes 0.35.x release for OCP 4.22.x.
- [ ] Install and test the OCP 4.22 build on OCP 4.22.x with OpenShift Virtualization 4.22.x.
- [ ] Validate OCP 4.16.x–4.20.x runtime compatibility.
- [ ] Validate OCP 5.x.x runtime compatibility.

## Migration execution (not part of Build 0071)

- [ ] Implement read-only OCP/OpenShift Virtualization/KubeVirt discovery.
- [ ] Implement Proxmox VE REST client, token authentication and TLS verification.
- [ ] Implement node/storage/bridge discovery, disk import, task polling and idempotent VM configuration.
- [ ] Implement transfer integrity, destination readiness, activation and rollback.
- [ ] Run provider integration and live migration E2E.

## Release decision

Build 0071 is an OCP 4.21 Kubernetes 1.34 preflight foundation. Do not install this manager build on OCP 4.22 or mark it production-qualified until CI, bundle validation and OCP 4.21 cluster tests pass. OCP 4.22 requires the separate controller-runtime v0.23.x build. Do not describe any destination pathway as an implemented migration adapter.
