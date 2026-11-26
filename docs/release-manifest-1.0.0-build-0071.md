# Exit Operator v1.0.0 Build 0071 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0071
- Identifier: `v1.0.0-build-0071`
- Repository: `0xbogeyman/exit-operator`
- API group: `tools.kerketta.org`
- License: GNU GPLv3
- Source contract: OpenShift/Kubernetes, including OpenShift Virtualization workloads
- Destination pathway catalog: Proxmox VE, VMware vSphere/vCenter, KVM/libvirt, OpenStack, Hyper-V, Nutanix AHV, AWS, Azure and Google Cloud

## Build contents

- Added controller-runtime manager startup and scheme registration.
- Added namespaced TransferSession reconciliation and SecurityProfile change watches.
- Added source/version, OpenShift Virtualization alignment, destination catalog and SecurityProfile preflight checks.
- Added TransferSession status subresource, phase and condition schema.
- Added Lease-based leader election, health/readiness probes and manager deployment.
- Added least-privilege namespaced RBAC and restricted control-plane/DNS NetworkPolicy paths.
- Added a multi-stage non-root manager container build.
- Fixed provider catalog ID allocation to use the private canonical registry.
- Packaged one active OLM CSV with its owned CRDs and moved historical CSVs to `release/history/`.
- Synchronized README, installation guidance, roadmap, changelog, About page, OLM CSV and CI metadata.

## Evidence boundary

Build 0071 introduces the controller runtime and preflight status reporting only. It does not implement source discovery, provider REST clients, disk transfer, conversion, VM creation, destination readiness, activation or rollback. A successful preflight is reported as `PreflightPassed`; `ExecutionReady` and `ActivationReady` remain false.

New tests and container build steps are committed but not yet executed. The prior Build 0069 OCP/OpenShift Virtualization alignment unit-test evidence is inherited; OCP 4.21.x and 4.22.x manager cluster E2E remains pending. See [test status](test-status-1.0.0-build-0071.md), [controller-runtime notes](controller-runtime-1.0.0-build-0071.md) and [provider pathways](provider-pathways-1.0.0-build-0070.md).
