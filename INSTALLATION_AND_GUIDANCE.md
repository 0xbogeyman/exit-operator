# Exit Operator — Installation and Guidance

**Release:** v1.0.0-build-0067  
**API group:** `tools.kerketta.org`  
**Runtime namespace:** `exit-operator-system`  
**License:** GNU GPLv3

## 1. Scope and deployment status

This guide covers repository-level installation assets and validation. A successful local build does not establish that a complete controller deployment, provider adapter or production migration path is operational.

## 2. Prerequisites

- OpenShift Container Platform 4.21.x or 4.22.x as the intended source platform.
- Cluster-admin access for initial CRD and namespace preparation.
- `oc`, `kubectl`, Go 1.22+, and Git.
- Destination API endpoint, credentials and network routes configured separately.
- Tested backup and recovery plan before production migration.

OpenShift Virtualization/KubeVirt integration must be validated against the exact installed OCP and OpenShift Virtualization versions. This build has source-version unit coverage only.

## 3. Validate the source checkout

```bash
git clone https://github.com/0xbogeyman/exit-operator.git
cd exit-operator
make verify
```

## 4. Prepare the namespace and API

```bash
oc new-project exit-operator-system
oc apply -f config/crd/bases/
oc get crd | grep tools.kerketta.org
```

The API group `tools.kerketta.org` is intentionally preserved as an API compatibility boundary.

## 5. VMware vSphere / vCenter destination

The destination identifier is `vmware-vsphere`. vCenter is the management endpoint; the destination hypervisor/runtime is VMware vSphere/ESXi.

The API/CRD contract and sample are present, but the VMware provider adapter and live migration path are not yet verified. Before enabling an implementation in a real environment, the adapter must cover:

1. vCenter endpoint validation and TLS trust configuration.
2. Secret-backed authentication with least privilege and credential redaction.
3. Datacenter, cluster, host, datastore, folder and network inventory.
4. Source disk format handling and VMDK conversion/transfer with checksums.
5. VM hardware/firmware/controller translation and unsupported-device reporting.
6. Port-group/network mapping and IP/DNS planning.
7. VM registration, power-on, guest readiness and application health checks.
8. Idempotent task polling, retry boundaries, cleanup and rollback.

Never store vCenter passwords or tokens in Git, CRDs, ConfigMaps, logs or metrics. Use Kubernetes Secrets and validate certificate trust; do not silently disable TLS verification.

A VMware TransferSession API example is available at `config/samples/transfersession-v1.0.0-build-0067-vmware.yaml`. Applying the sample creates only a custom resource; it does not initiate a functioning VMware migration until a controller and adapter are implemented and installed.

## 6. Other destination contracts

The current destination enum also includes KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP. Treat these as declared provider contracts, not verified live adapters.

## 7. Source compatibility and operational safety

The source-version validator accepts OpenShift `4.21.patch` and `4.22.patch`. This is not certification of OpenShift Virtualization compatibility.

Before any migration: inventory workloads, validate storage and network mapping, complete security preflight, fence the source, transfer and verify data, validate destination boot, require explicit activation approval, and preserve rollback until source retirement is separately approved.

## 8. Uninstall considerations

Export required custom resources before deleting CRDs. Removing a CRD also removes its custom resources.
