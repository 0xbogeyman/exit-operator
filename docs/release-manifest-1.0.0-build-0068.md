# Exit Operator v1.0.0 Build 0068 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0068
- Identifier: `v1.0.0-build-0068`
- Repository: `0xbogeyman/exit-operator`
- API group: `tools.kerketta.org`
- Source version contract: all numeric OpenShift 4.x.x and 5.x.x versions
- Destinations: VMware vSphere/vCenter, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP
- License: GNU GPLv3

## Evidence boundary

The source parser accepts `4.minor.patch` and `5.minor.patch` numeric version strings. Representative low/high versions are covered by unit tests. This does not certify every OCP minor release or every OpenShift Virtualization/KubeVirt operator combination. Cluster/API acceptance and live VM migration E2E must be qualified per supported release combination.

Existing VMware destination work remains a contract/sample only; provider execution and live migration E2E are not yet verified.
