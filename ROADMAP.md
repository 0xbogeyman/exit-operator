# Exit Operator Roadmap

**Current release:** v1.0.0-build-0068  
**API group:** `tools.kerketta.org`

## OpenShift source support and validation matrix

| Source version family | Version parser | CRD/API acceptance | OpenShift Virtualization E2E |
|---|---|---|---|
| All OpenShift 4.x.x | Accepted; representative low/high values unit-tested | Pending per release | Not yet qualified across all minors |
| All OpenShift 5.x.x | Accepted; representative low/high values unit-tested | Pending per release | Not yet qualified across all minors |
| Other major versions | Rejected | Unsupported | Unsupported |

The parser contract intentionally does not hard-code minor releases. Real compatibility remains dependent on the Kubernetes API level, OCP minor release, OpenShift Virtualization operator release, KubeVirt API/schema, storage/network integrations and provider support. Qualify each released OCP minor and virtualization operator combination before production use.

## Destination provider matrix

| Destination | Contract identifier | Current evidence | Next gate |
|---|---|---|---|
| VMware vSphere / vCenter | `vmware-vsphere` | CRD enum, release contract and sample | vCenter API adapter, VMDK workflow, registration, boot and rollback E2E |
| KVM / libvirt | `kvm-libvirt` | Contract only | Provider E2E |
| OpenStack | `openstack` | Contract only | Provider E2E |
| Microsoft Hyper-V | `hyperv` | Contract only | Provider E2E |
| Nutanix | `nutanix` | Contract only | Provider E2E |
| AWS / Azure / GCP | `aws` / `azure` / `gcp` | Contract only | Provider E2E |

## Completed repository contracts

| Build | Area | Status |
|---|---|---|
| 0066 | Exit Operator identity and source-version preflight | Unit-level tests |
| 0067 | VMware vSphere/vCenter destination contract | CRD, sample and release-contract tests added; CI pending |
| 0068 | OpenShift 4.x.x and 5.x.x parser contract | Unit tests added; CI pending |

## Next engineering milestones

1. Implement controller-runtime manager, reconcilers, status conditions and leader election.
2. Generate and validate CRDs from canonical API types.
3. Implement OpenShift Virtualization discovery and read-only inventory.
4. Establish a supported OCP minor × OpenShift Virtualization operator × KubeVirt compatibility matrix.
5. Implement VMware vCenter adapter: secure session lifecycle, inventory mapping, datastore/network discovery, task polling and idempotent cleanup.
6. Implement VMDK transfer/conversion, disk integrity validation, VM configuration translation and vSphere registration.
7. Add destination readiness, guest/application health, rollback and source-retirement controls.
8. Complete destination-specific integration/E2E, OLM validation, image signing/scanning/publication and catalog testing.

Release evidence must distinguish parser unit tests, manifest validation, cluster integration tests, provider E2E and production acceptance.
