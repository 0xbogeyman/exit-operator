# Exit Operator — Destination Provider Pathways

**Release line:** 1.0.0  
**Build:** 0070  
**API group:** `tools.kerketta.org`

## Scope and implementation status

Build 0070 adds a provider pathway catalog and exposes Proxmox VE as a valid TransferSession destination. The catalog describes the integration sequence each adapter must implement. Its disk-format entries are interchange/conversion formats for the adapter pipeline, not a promise that each provider API natively accepts every format. It is not a claim that any listed destination adapter is production-ready.

The current repository has destination identifiers, a deterministic acceptance-plan helper and provider pathway metadata. It does **not** yet contain end-to-end provider clients for the destinations below. Every live migration path remains an implementation and qualification task.

## Destination pathways

| Destination | API identifier | Control plane | Disk/import pathway | Status |
|---|---|---|---|---|
| Proxmox VE | `proxmox` | Proxmox VE REST API | Upload/import disk to target storage, configure VM, create/restore VM | Catalog + API enum + sample; adapter/E2E pending |
| VMware vSphere / vCenter | `vmware-vsphere` | vSphere Web Services API | Transfer VMDK/OVF/OVA, translate hardware, register VM | Contract + samples; adapter/E2E pending |
| KVM / libvirt | `kvm-libvirt` | libvirt API | Convert to qcow2/raw, define domain, attach storage/network | Catalog contract; adapter/E2E pending |
| OpenStack | `openstack` | Keystone, Glance, Nova, Cinder, Neutron | Upload image, provision volume, create Nova server and ports | Catalog contract; adapter/E2E pending |
| Microsoft Hyper-V | `hyperv` | PowerShell / Hyper-V management | Convert/import VHD/VHDX, configure VM and virtual switch | Catalog contract; adapter/E2E pending |
| Nutanix AHV | `nutanix` | Prism Central API | Import image, select storage container/subnet, create VM | Catalog contract; adapter/E2E pending |
| AWS | `aws` | EC2 API | Import image, create EBS volumes and EC2 instance | Catalog contract; adapter/E2E pending |
| Microsoft Azure | `azure` | Azure Resource Manager | Import VHD, create managed disk/image and VM | Catalog contract; adapter/E2E pending |
| Google Cloud | `gcp` | Compute Engine API | Import image, create persistent disks and instance | Catalog contract; adapter/E2E pending |

## Proxmox VE pathway

The intended Proxmox flow is:

1. Validate the Proxmox API endpoint, TLS certificate and scoped API token.
2. Discover cluster nodes, node health, VMID availability, storage targets, content types, bridges, VLANs and CPU capabilities.
3. Select a target node and storage backend (for example, ZFS, LVM-thin, directory, Ceph or NFS) based on the discovered capabilities and policy.
4. Transfer the staged disk artifact using a supported import/upload workflow. Verify size and checksum before attaching it.
5. Import/convert the disk into the selected Proxmox storage and map bus/controller, firmware (SeaBIOS/OVMF), machine type, CPU model, memory and boot order.
6. Map source networks to Proxmox bridges/VLANs and verify MTU and connectivity requirements.
7. Create or restore the VM configuration, attach disks and cloud-init/guest customization where applicable.
8. Keep the VM powered off until destination readiness checks and explicit activation approval pass.
9. Verify boot, guest agent, application health and data integrity. Retain source rollback eligibility until retirement is separately approved.

Proxmox-specific implementation requirements:
- Support API-token authentication with least-privilege ACLs; never persist credentials in CRDs or ConfigMaps.
- Handle API task UPIDs asynchronously and poll task completion with bounded retries and timeouts.
- Respect node-local versus shared storage semantics and ensure the selected node can access the imported volume.
- Avoid VMID collisions and make retries idempotent.
- Validate storage content type and disk format conversion before transfer.
- Treat bridge/VLAN mapping, firewall policy and MTU as explicit preflight requirements.
- Do not assume that an ESXi datastore, Ceph pool or ZFS pool is interchangeable without checking semantics and capacity.

Official documentation:
- [Proxmox VE Administration Guide](https://pve.proxmox.com/pve-docs/pve-admin-guide.pdf)
- [Proxmox VE documentation source — introduction and API overview](https://github.com/proxmox/pve-docs/blob/master/pve-intro.adoc)

## Shared adapter contract

The common Go interface is defined in `pkg/providers/adapter.go`. It stages and provisions a list of disk artifacts so multi-disk VMs are represented explicitly. Each future provider adapter should implement the same lifecycle boundaries:

| Stage | Adapter responsibility | Required safety evidence |
|---|---|---|
| Validate | Endpoint, TLS, credentials, API version and permissions | No plaintext credentials; certificate verification |
| Discover | Inventory, compute, storage, network and quotas | Read-only discovery; stable resource IDs |
| Plan | Disk format, CPU/firmware, network and storage mapping | Explicit plan and unsupported-feature report |
| Stage | Transfer/import disks or images | Checksums, size verification, resumable transfer |
| Provision | Create VM/instance and attach resources | Idempotency key or deterministic reconciliation |
| Verify | Boot, guest readiness, network and application health | Readiness conditions and health evidence |
| Activate | Power on / route traffic only after approval | Explicit user approval and source fence |
| Roll back | Cleanup destination and preserve source recovery | Auditable rollback decision and retention |

The provider adapter must not decide to retire the source. Source retirement is a separate, irreversible approval.

## API sample

A Proxmox TransferSession sample is available at [config/samples/transfersession-v1.0.0-build-0070-proxmox.yaml](../config/samples/transfersession-v1.0.0-build-0070-proxmox.yaml). It creates a custom resource only; it does not trigger a working Proxmox migration until the provider adapter and reconciler are implemented.

## Engineering order

1. Proxmox VE adapter (REST client, token auth, discovery, task polling).
2. Shared transfer engine (resumable chunk transfer, checksum, format conversion).
3. KVM/libvirt adapter (reusable conversion and domain lifecycle primitives).
4. VMware vSphere adapter (VMDK/OVF workflows and vCenter task lifecycle).
5. OpenStack and Nutanix private-cloud adapters.
6. Hyper-V adapter (VHD/VHDX and PowerShell remoting).
7. AWS, Azure and GCP image/disk import adapters.
8. Provider integration environments, failure injection, rollback and full migration E2E.

This ordering reuses the Linux/KVM disk conversion and transfer primitives for Proxmox, libvirt, VMware and OpenStack while keeping cloud-specific image import and provisioning logic isolated.
