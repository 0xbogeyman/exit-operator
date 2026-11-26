# Exit Operator v1.0.0 Build 0073 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0073
- Identifier: `v1.0.0-build-0073`
- Repository: `0xbogeyman/exit-operator`
- Default branch: `main`
- API group: `tools.kerketta.org`
- License: GNU GPLv3
- Manager runtime: controller-runtime v0.22.5 / Kubernetes libraries v0.34.3
- Runtime target: OCP 4.21.x / Kubernetes 1.34
- Destination pathways: Proxmox VE, VMware vSphere/vCenter, KVM/libvirt, OpenStack, Hyper-V, Nutanix AHV, AWS, Azure and Google Cloud

## Build contents

- Extended Kubernetes 1.34 envtest with aligned OCP 4.22.x / OpenShift Virtualization 4.22.x source-pair preflight.
- Added reverse cross-minor rejection and assertions that execution and activation remain disabled.
- Added manual workflow_dispatch trigger for CI recovery.
- Synchronized active README, installation guidance, changelog, roadmap, About, manager image, OLM CSV and release metadata.
- Archived the previous active Build 0072 CSV and retained exactly one active CSV in the bundle.

## Evidence boundary

The new envtest coverage is committed but not yet executed successfully. The OCP 4.22.x source-pair test runs on upstream Kubernetes 1.34 envtest and does not establish OCP 4.22 manager-runtime compatibility. Build 0073 remains OCP 4.21.x / Kubernetes 1.34 only. A separate controller-runtime v0.23.x / Kubernetes 0.35.x runtime is required for OCP 4.22.x.

No live OCP E2E, destination provider execution, disk transfer, VM provisioning, activation or rollback is claimed.
