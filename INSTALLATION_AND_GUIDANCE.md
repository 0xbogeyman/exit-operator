# Exit Operator — Installation and Guidance

**Release:** v1.0.0-build-0070  
**API group:** `tools.kerketta.org`  
**Runtime namespace:** `exit-operator-system`  
**License:** GNU GPLv3

## 1. Scope and deployment status

This guide covers repository-level installation assets and preflight contracts. A successful local build does not establish that a complete controller deployment, provider adapter or production migration path is operational.

## 2. Prerequisites

- OpenShift Container Platform 4.x.x or 5.x.x as the intended source platform.
- Cluster-admin access for initial CRD and namespace preparation.
- `oc`, `kubectl`, Go 1.22+, and Git.
- Destination API endpoint, credentials and network routes configured separately.
- Tested backup and recovery plan before production migration.

The parser accepts numeric `major.minor.patch` strings for OCP 4.x.x and 5.x.x. For VM workloads, Build 0069 also requires the OpenShift Virtualization major.minor line to match the OCP major.minor line.

## 3. Verify OCP and OpenShift Virtualization versions

Run these read-only commands on the source cluster:

```bash
oc get clusterversion version -o jsonpath='{.status.desired.version}{"\\n"}'
oc get csv -n openshift-cnv -o custom-columns=NAME:.metadata.name,VERSION:.spec.version,PHASE:.status.phase
oc get hyperconverged -n openshift-cnv
oc get kubevirt -n openshift-cnv
```

Confirm that the installed OpenShift Virtualization Operator/CSV is on the matching minor line:

- OCP 4.21.x must use OpenShift Virtualization 4.21.x.
- OCP 4.22.x must use OpenShift Virtualization 4.22.x.
- Do not mix OCP 4.21 with OpenShift Virtualization 4.22, or OCP 4.22 with OpenShift Virtualization 4.21.

Red Hat's current 4.21 and 4.22 product documentation states that each OpenShift Virtualization minor is supported on the corresponding OCP minor. See the [Build 0069 compatibility evidence](docs/compatibility-1.0.0-build-0069.md) for the official links and version snapshot.

The preflight compares major.minor only. It does not validate the installed KubeVirt component version, CSV health, HCO conditions, storage/network support or patch-level eligibility. Those checks remain part of cluster discovery and integration qualification.

## 4. Validate the source checkout

```bash
git clone https://github.com/0xbogeyman/exit-operator.git
cd exit-operator
make verify
```

## 5. Prepare the namespace and API

```bash
oc new-project exit-operator-system
oc apply -f config/crd/bases/
oc get crd | grep tools.kerketta.org
```

The API group `tools.kerketta.org` is intentionally preserved as an API compatibility boundary.

## 6. OpenShift Virtualization TransferSession fields

For a migration that includes virtual machines, set both fields:

```yaml
spec:
  sourceVersion: "4.21.24"
  containsVirtualMachines: true
  sourceVirtualizationVersion: "4.21.24"
```

Use the matching 4.22.x values when the source is OCP 4.22.x. If the session is container-only, omit `sourceVirtualizationVersion` and leave `containsVirtualMachines` false.

The CRD validates version syntax. The Go preflight blocks a VM session if the virtualization version is missing, malformed or on a different major.minor line.

## 7. VMware vSphere / vCenter destination

The destination identifier is `vmware-vsphere`. vCenter is the management endpoint; the destination hypervisor/runtime is VMware vSphere/ESXi.

The API/CRD contract and samples are present, but the VMware provider adapter and live migration path are not yet verified. Before enabling an implementation in a real environment, the adapter must cover endpoint/TLS validation, Secret-backed authentication, inventory discovery, disk conversion and checksums, hardware translation, network mapping, VM registration, readiness, idempotent cleanup and rollback.

Never store vCenter passwords or tokens in Git, CRDs, ConfigMaps, logs or metrics. Use Kubernetes Secrets and validate certificate trust; do not silently disable TLS verification.

Applying a VMware TransferSession sample creates only a custom resource; it does not initiate a functioning VMware migration until a controller and adapter are implemented and installed.

## 8. Proxmox VE destination pathway

The destination identifier is `proxmox`. A sample TransferSession is provided at `config/samples/transfersession-v1.0.0-build-0070-proxmox.yaml`.

The intended workflow is: validate the Proxmox VE API endpoint and TLS certificate; authenticate with a scoped API token; discover cluster nodes, storage and content types, bridges/VLANs and VMID availability; transfer and checksum the disk artifact; import it into target storage; map firmware, machine type, CPU, disk controller and network; create or restore the VM; then verify boot and guest/application health before explicit activation approval.

Do not assume that a storage backend or bridge is available on every node. The future adapter must handle asynchronous Proxmox UPID tasks, shared versus node-local storage, idempotent retries, VMID collisions, capacity and rollback. Credentials must be Secret-backed and TLS verification must remain enabled.

**Current status:** Proxmox is included in the CRD enum, destination planning matrix and provider pathway catalog. The REST client, reconciler, disk import implementation and live migration E2E are not yet complete. Applying the sample creates a custom resource only; it does not perform a migration.

Official documentation: [Proxmox VE Administration Guide](https://pve.proxmox.com/pve-docs/pve-admin-guide.pdf).

## 9. Other destination pathways

The provider catalog also defines pathways for VMware vSphere/vCenter, KVM/libvirt, OpenStack, Microsoft Hyper-V, Nutanix AHV, AWS, Azure and Google Cloud. Each pathway records its control plane, target disk/image formats and lifecycle stages. These are implementation contracts, not verified live adapters. See [Destination Provider Pathways](docs/provider-pathways-1.0.0-build-0070.md).

## 10. Operational safety

## 9. Operational safety

Before any migration: inventory workloads, validate storage and network mapping, complete compatibility and security preflight, fence the source, transfer and verify data, validate destination boot, require explicit activation approval, and preserve rollback until source retirement is separately approved.

## 11. Uninstall considerations

Export required custom resources before deleting CRDs. Removing a CRD also removes its custom resources.
