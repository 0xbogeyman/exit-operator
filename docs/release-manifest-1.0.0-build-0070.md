# Exit Operator v1.0.0 Build 0070 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0070
- Identifier: `v1.0.0-build-0070`
- Repository: `0xbogeyman/exit-operator`
- API group: `tools.kerketta.org`
- Source: OpenShift/Kubernetes, including OpenShift Virtualization workloads
- Destination identifiers: `proxmox`, `vmware-vsphere`, `kvm-libvirt`, `openstack`, `hyperv`, `nutanix`, `aws`, `azure`, `gcp`
- New feature: provider pathway catalog and Proxmox VE TransferSession destination
- License: GNU GPLv3

## Build contents

- Added `pkg/providers` catalog describing control planes, disk formats and ordered lifecycle stages for nine destination pathways.\n- Added a shared `providers.Adapter` lifecycle interface for connection validation, discovery, planning, staging, provisioning, readiness verification and rollback.
- Added Proxmox VE to the TransferSession CRD destination enum.
- Added Proxmox VE to the deterministic destination acceptance plan.
- Added a Proxmox TransferSession sample.
- Added provider pathway architecture and integration guidance.

## Evidence boundary

The provider catalog and API identifiers are pathway contracts only. Build 0070 does not ship live provider clients or prove successful migrations to Proxmox, VMware, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure or GCP. The new provider catalog, destination planner and release-manifest package tests passed in an isolated Go 1.23.2 harness. Full repository CI remains pending. Build 0069's OCP/OpenShift Virtualization version-alignment evidence remains unchanged.

See [provider pathways](provider-pathways-1.0.0-build-0070.md), [Build 0069 compatibility evidence](compatibility-1.0.0-build-0069.md) and [Build 0069 test status](test-status-1.0.0-build-0069.md).
