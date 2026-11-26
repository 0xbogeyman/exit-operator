# Exit Operator Roadmap

**Current release:** v1.0.0-build-0071  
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

### Explicit source-version parser range

| OCP stream | Parser contract | Exit Operator qualification |
|---|---|---|
| `4.16.x`, `4.17.x`, `4.18.x`, `4.19.x`, `4.20.x` | All numeric patch/z-stream values accepted | Parser only; no per-stream cluster E2E |
| `4.21.x` | All numeric patch/z-stream values accepted | Matching virtualization 4.21.x alignment unit tests; cluster E2E pending |
| `4.22.x` | All numeric patch/z-stream values accepted | Matching virtualization 4.22.x alignment unit tests; cluster E2E pending |
| `5.x.x` | All numeric minor and patch values accepted | Parser only; no OCP 5.x cluster qualification |

`x` is a numeric wildcard. Parser acceptance does not imply Red Hat lifecycle support or OpenShift Virtualization availability. OCP 4.17 is listed as EOL by Red Hat; check the [official lifecycle policy](https://access.redhat.com/support/policy/updates/openshift_operators) for current status of every stream. The alignment tests currently target 4.21.x and 4.22.x only.

Build 0069 compares only major.minor for OCP/OpenShift Virtualization alignment. It does not validate z-stream eligibility, Kubernetes API compatibility, HCO health, KubeVirt component version, storage/network prerequisites or VM migration behavior. The Red Hat documentation snapshot and links are maintained in [compatibility evidence](docs/compatibility-1.0.0-build-0069.md).

## Destination provider matrix

| Destination | Contract identifier | Current evidence | Next gate |
|---|---|---|---|
| Proxmox VE | `proxmox` | Build 0070 pathway catalog, CRD enum and sample | REST API client, token auth, node/storage/bridge discovery, disk import, VM lifecycle and E2E |
| VMware vSphere / vCenter | `vmware-vsphere` | Pathway catalog, CRD enum and samples | vCenter API adapter, VMDK workflow, registration, boot and rollback E2E |
| KVM / libvirt | `kvm-libvirt` | Build 0070 pathway catalog | libvirt client, qcow2/raw transfer, domain lifecycle and E2E |
| OpenStack | `openstack` | Build 0070 pathway catalog | Keystone/Glance/Nova/Cinder/Neutron integration and E2E |
| Microsoft Hyper-V | `hyperv` | Build 0070 pathway catalog | PowerShell/Hyper-V integration, VHDX workflow and E2E |
| Nutanix AHV | `nutanix` | Build 0070 pathway catalog | Prism Central integration, image import and E2E |
| AWS | `aws` | Build 0070 pathway catalog | EC2 image import, EBS provisioning and E2E |
| Microsoft Azure | `azure` | Build 0070 pathway catalog | Managed disk/image import, VM provisioning and E2E |
| Google Cloud | `gcp` | Build 0070 pathway catalog | Compute image import, persistent disk provisioning and E2E |

## Completed repository contracts

| Build | Area | Status |
|---|---|---|
| 0066 | Exit Operator identity and source-version preflight | Unit-level contracts |
| 0067 | VMware vSphere/vCenter destination contract | CRD, sample and release-contract tests added; live E2E pending |
| 0068 | OpenShift 4.x.x and 5.x.x parser contract | Parser unit tests added; platform E2E pending |
| 0069 | OCP/OpenShift Virtualization major.minor alignment gate | Unit tests and controller-helper tests added; cluster E2E pending |
| 0070 | Proxmox VE and multi-platform pathway catalog | CRD, provider catalog, samples and documentation added; adapter/E2E pending |
| 0071 | Controller-runtime manager and TransferSession preflight reconciler | Manager, status conditions, profile watches and RBAC added; CI and cluster E2E pending |

## Next engineering milestones

1. Implement a controller-runtime manager, real reconcilers, status conditions and leader election.
2. Implement read-only cluster discovery for OCP version, OpenShift Virtualization CSV, HCO status, KubeVirt version and served API resources.
3. Establish an evidence-backed OCP minor × OpenShift Virtualization × KubeVirt compatibility matrix.
4. Generate and validate CRDs from canonical API types; add admission and envtest coverage.
5. Implement Proxmox VE adapter first: API-token auth, TLS verification, node/storage/bridge discovery, UPID task polling, disk import, VM configuration and idempotent cleanup.
6. Implement VMware vCenter adapter: secure session lifecycle, inventory mapping, datastore/network discovery, task polling and idempotent cleanup.
7. Implement VMDK transfer/conversion, disk integrity validation, VM configuration translation and vSphere registration.
8. Add destination readiness, guest/application health, rollback and source-retirement controls.
9. Complete destination-specific integration/E2E, OLM validation, image signing/scanning/publication and catalog testing.

Release evidence must distinguish parser unit tests, compatibility unit tests, manifest validation, cluster integration tests, provider E2E and production acceptance.
