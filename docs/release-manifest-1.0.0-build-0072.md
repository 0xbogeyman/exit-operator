# Exit Operator v1.0.0 Build 0072 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0072
- Identifier: `v1.0.0-build-0072`
- Repository: `0xbogeyman/exit-operator`
- API group: `tools.kerketta.org`
- License: GNU GPLv3
- Manager runtime: controller-runtime v0.22.5 / Kubernetes libraries v0.34.3
- Runtime target: OCP 4.21.x / Kubernetes 1.34
- Destination pathway catalog: Proxmox VE, VMware vSphere/vCenter, KVM/libvirt, OpenStack, Hyper-V, Nutanix AHV, AWS, Azure and Google Cloud

## Build contents

- Retained the Build 0071 controller-runtime manager, namespaced TransferSession reconciler, SecurityProfile watch, status conditions, Lease leader-election configuration and health/readiness endpoints.
- Added a Kubernetes 1.34 envtest integration test that installs canonical CRDs into an upstream API server/etcd control plane.
- Added assertions for aligned OCP/OpenShift Virtualization preflight, cross-minor rejection, status-subresource writes and SecurityProfile watch requeue.
- Pinned setup-envtest v0.22.5 and Kubernetes 1.34 test assets in the Makefile.
- Wired envtest into CI through `make verify`.
- Added a generated README validation preview and synchronized release, installation, changelog, roadmap, About, bundle and CI metadata.
- Archived the previous active Build 0071 CSV and retained exactly one active CSV in the bundle.

## Evidence boundary

The Build 0072 envtest test and CI wiring are committed but **not yet executed successfully**. The Build 0072 Actions attempt ended in startup_failure with zero jobs; GitHub rejected a retry with HTTP 403. Do not report tests as passed until a complete CI run records the results.

Build 0072 remains an OCP 4.21.x / Kubernetes 1.34 manager build. OCP 4.22.x uses Kubernetes 1.35 and requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x build. Existing 4.22 source/OpenShift Virtualization alignment unit tests are not manager-runtime evidence.

Envtest does not run OpenShift operators, kubelet, CSI/ODF, enforce NetworkPolicy, test multi-replica leader election or exercise a destination provider. No source discovery, disk transfer, VM provisioning, destination readiness, activation or rollback implementation is included.

See [envtest notes](envtest-1.0.0-build-0072.md), [test status](test-status-1.0.0-build-0072.md), [Build 0071 controller-runtime notes](controller-runtime-1.0.0-build-0071.md) and [provider pathways](provider-pathways-1.0.0-build-0070.md).
