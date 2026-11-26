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
- Added a Kubernetes 1.34 startup guard for the OCP 4.21 runtime target.
- Added namespaced TransferSession reconciliation and SecurityProfile change watches.
- Added source/version, OpenShift Virtualization alignment, destination catalog and SecurityProfile preflight checks.
- Added TransferSession status subresource, phase and condition schema.
- Added Lease-based leader election, health/readiness probes and manager deployment.
- Added least-privilege namespaced RBAC and restricted control-plane/DNS NetworkPolicy paths.
- Added a multi-stage non-root manager container build.
- Fixed provider catalog ID allocation to use the private canonical registry.
- Packaged one active OLM CSV with its owned CRDs and moved historical CSVs to `release/history/`.
- Advertised OCP 4.21 as the maximum compatible minor for this bundle.

## Evidence boundary

Build 0071's manager runtime target is OCP 4.21.x / Kubernetes 1.34. OCP 4.22.x uses Kubernetes 1.35 and is not supported by this controller-runtime v0.22.x build; a separate v0.23.x / v0.35.x build is planned. Build 0069's OCP/OpenShift Virtualization 4.21/4.22 alignment unit tests remain separate from manager runtime qualification.

Build 0071 does not implement source discovery, provider REST clients, disk transfer, conversion, VM creation, destination readiness, activation or rollback. A successful preflight is reported as `PreflightPassed`; `ExecutionReady` and `ActivationReady` remain false.

New tests and container build steps are committed but not yet executed. See [test status](test-status-1.0.0-build-0071.md), [controller-runtime notes](controller-runtime-1.0.0-build-0071.md) and [provider pathways](provider-pathways-1.0.0-build-0070.md).
