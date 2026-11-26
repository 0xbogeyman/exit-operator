# Exit Operator v1.0.0 Build 0067 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0067
- Identifier: `v1.0.0-build-0067`
- Repository: `0xbogeyman/exit-operator`
- API group: `tools.kerketta.org`
- Source contract: OpenShift/Kubernetes 4.21.x and 4.22.x
- Destinations: VMware vSphere/vCenter, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP
- VMware destination identifier: `vmware-vsphere`
- License: GNU GPLv3

## Evidence boundary

VMware is included in the destination API/CRD contract and has a sample TransferSession. This is not evidence of a working VMware provider adapter, vCenter authentication, VMDK transfer/conversion, network mapping, VM registration, boot or rollback. Those require dedicated integration and E2E tests.

OCP 4.21.x and 4.22.x remain version-parser contract targets only; live OpenShift Virtualization compatibility is not certified.
