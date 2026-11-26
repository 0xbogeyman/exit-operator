# Exit Operator v1.0.0 Build 0069 — Release Manifest

- Product: Exit Operator
- Release: 1.0.0
- Build: 0069
- Identifier: `v1.0.0-build-0069`
- Repository: `0xbogeyman/exit-operator`
- API group: `tools.kerketta.org`
- Source parser contract: numeric OpenShift 4.x.x and 5.x.x
- VM compatibility gate: OCP/OpenShift Virtualization major.minor alignment
- Documented OCP/OpenShift Virtualization pairings: 4.21.x/4.21.x and 4.22.x/4.22.x
- Destinations: VMware vSphere/vCenter, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP
- License: GNU GPLv3

## Evidence boundary

Red Hat documentation confirms OpenShift Virtualization 4.21 on OCP 4.21 and OpenShift Virtualization 4.22 on OCP 4.22. Build 0069 adds a unit-tested major.minor alignment guard and cross-minor rejection. This does not establish live cluster integration, KubeVirt component compatibility, provider execution or migration E2E.

See [compatibility evidence](compatibility-1.0.0-build-0069.md) and [test status](test-status-1.0.0-build-0069.md).
