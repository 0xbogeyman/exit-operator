# Exit Operator Roadmap

**Current release:** v1.0.0-build-0067  
**API group:** `tools.kerketta.org`

## Support and validation matrix

| Area | 4.21.x | 4.22.x | Evidence status |
|---|---|---|---|
| Source version parser | Covered | Covered | Go unit tests |
| API/CRD schema acceptance | Pending | Pending | Requires target-cluster validation |
| OpenShift Virtualization/KubeVirt discovery | Planned | Planned | No live E2E evidence |
| VM disk/snapshot transfer | Planned | Planned | No live E2E evidence |

## Destination provider matrix

| Destination | Contract identifier | Current evidence | Next gate |
|---|---|---|---|
| VMware vSphere / vCenter | `vmware-vsphere` | CRD enum, release contract and sample | vCenter API adapter, VMDK workflow, registration, boot and rollback E2E |
| KVM / libvirt | `kvm-libvirt` | Contract only | Provider E2E |
| OpenStack | `openstack` | Contract only | Provider E2E |
| Microsoft Hyper-V | `hyperv` | Contract only | Provider E2E |
| Nutanix | `nutanix` | Contract only | Provider E2E |
| AWS / Azure / GCP | `aws` / `azure` / `gcp` | Contract only | Provider E2E |

**Important:** VMware is now an explicit destination in the API and release contract. It is not yet a tested or production-ready VMware migration implementation. Likewise, OCP 4.21.x and 4.22.x have parser unit coverage only, not certified OpenShift Virtualization compatibility.

## Completed repository contracts

| Build | Area | Status |
|---|---|---|
| 0066 | Exit Operator identity and OCP source-version preflight | Unit-level version tests |
| 0067 | VMware vSphere/vCenter destination contract | CRD, sample and release-contract tests added; CI pending |

## Next engineering milestones

1. Implement controller-runtime manager, reconcilers, status conditions and leader election.
2. Generate and validate CRDs from canonical API types.
3. Implement OpenShift Virtualization discovery and read-only inventory.
4. Implement VMware vCenter adapter: secure session lifecycle, inventory mapping, datastore/network discovery, task polling and idempotent cleanup.
5. Implement VMDK transfer/conversion strategy, disk integrity validation, VM configuration translation and vSphere VM registration.
6. Add VMware destination readiness, guest/application health, rollback and source-retirement controls.
7. Add OCP 4.21.x and 4.22.x cluster CI matrices with supported OpenShift Virtualization versions.
8. Complete destination-specific integration/E2E, OLM validation, image signing/scanning/publication and catalog testing.

Release evidence must distinguish unit tests, manifest validation, cluster integration tests, provider E2E and production acceptance.
