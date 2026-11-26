# Exit Operator Roadmap

**Current release:** v1.0.0-build-0069  
**API group:** `tools.kerketta.org`

## OpenShift source and OpenShift Virtualization compatibility

| OCP source | OpenShift Virtualization | Red Hat platform alignment | Exit Operator evidence |
|---|---|---|---|
| 4.21.x | 4.21.x | Matching minor release | Alignment unit tests added; cluster E2E pending |
| 4.22.x | 4.22.x | Matching minor release | Alignment unit tests added; cluster E2E pending |
| 4.21.x | 4.22.x | Cross-minor pairing unsupported | Preflight blocks |
| 4.22.x | 4.21.x | Cross-minor pairing unsupported | Preflight blocks |
| Other 4.x.x | Same OCP minor required | Confirm the exact OpenShift Virtualization stream in Red Hat docs | Parser accepts; no complete qualification |
| 5.x.x | Same OCP minor required | Confirm the exact OpenShift Virtualization stream in Red Hat docs | Parser accepts; not qualified by Build 0069 |

Build 0069 compares only major.minor for OCP/OpenShift Virtualization alignment. It does not validate z-stream eligibility, Kubernetes API compatibility, HCO health, KubeVirt component version, storage/network prerequisites or VM migration behavior. The Red Hat documentation snapshot and links are maintained in [compatibility evidence](docs/compatibility-1.0.0-build-0069.md).

## Destination provider matrix

| Destination | Contract identifier | Current evidence | Next gate |
|---|---|---|---|
| VMware vSphere / vCenter | `vmware-vsphere` | CRD enum, release contract and samples | vCenter API adapter, VMDK workflow, registration, boot and rollback E2E |
| KVM / libvirt | `kvm-libvirt` | Contract only | Provider E2E |
| OpenStack | `openstack` | Contract only | Provider E2E |
| Microsoft Hyper-V | `hyperv` | Contract only | Provider E2E |
| Nutanix | `nutanix` | Contract only | Provider E2E |
| AWS / Azure / GCP | `aws` / `azure` / `gcp` | Contract only | Provider E2E |

## Completed repository contracts

| Build | Area | Status |
|---|---|---|
| 0066 | Exit Operator identity and source-version preflight | Unit-level contracts |
| 0067 | VMware vSphere/vCenter destination contract | CRD, sample and release-contract tests added; live E2E pending |
| 0068 | OpenShift 4.x.x and 5.x.x parser contract | Parser unit tests added; platform E2E pending |
| 0069 | OCP/OpenShift Virtualization major.minor alignment gate | Unit tests and controller-helper tests added; cluster E2E pending |

## Next engineering milestones

1. Implement a controller-runtime manager, real reconcilers, status conditions and leader election.
2. Implement read-only cluster discovery for OCP version, OpenShift Virtualization CSV, HCO status, KubeVirt version and served API resources.
3. Establish an evidence-backed OCP minor × OpenShift Virtualization × KubeVirt compatibility matrix.
4. Generate and validate CRDs from canonical API types; add admission and envtest coverage.
5. Implement VMware vCenter adapter: secure session lifecycle, inventory mapping, datastore/network discovery, task polling and idempotent cleanup.
6. Implement VMDK transfer/conversion, disk integrity validation, VM configuration translation and vSphere registration.
7. Add destination readiness, guest/application health, rollback and source-retirement controls.
8. Complete destination-specific integration/E2E, OLM validation, image signing/scanning/publication and catalog testing.

Release evidence must distinguish parser unit tests, compatibility unit tests, manifest validation, cluster integration tests, provider E2E and production acceptance.
