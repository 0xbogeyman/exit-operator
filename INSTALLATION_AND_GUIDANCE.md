# Exit Operator — Installation and Guidance

**Release:** v1.0.0-build-0068  
**API group:** `tools.kerketta.org`  
**Runtime namespace:** `exit-operator-system`  
**License:** GNU GPLv3

## 1. Scope and deployment status

This guide covers repository-level installation assets and validation. A successful local build does not establish that a complete controller deployment, provider adapter or production migration path is operational.

## 2. Prerequisites

- OpenShift Container Platform 4.x.x or 5.x.x as the intended source platform.
- Cluster-admin access for initial CRD and namespace preparation.
- `oc`, `kubectl`, Go 1.22+, and Git.
- Destination API endpoint, credentials and network routes configured separately.
- Tested backup and recovery plan before production migration.

The version parser accepts numeric `major.minor.patch` strings for major versions 4 and 5. Before deployment, confirm that the exact OCP minor release is supported by the corresponding OpenShift Virtualization operator and KubeVirt versions. Build 0068 does not claim E2E qualification for every release in either major family.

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

The API/CRD contract and sample are present, but the VMware provider adapter and live migration path are not yet verified. Before enabling an implementation in a real environment, the adapter must cover endpoint/TLS validation, Secret-backed authentication, inventory discovery, disk conversion and checksums, hardware translation, network mapping, VM registration, readiness, idempotent cleanup and rollback.

Never store vCenter passwords or tokens in Git, CRDs, ConfigMaps, logs or metrics. Use Kubernetes Secrets and validate certificate trust; do not silently disable TLS verification.

Applying the VMware TransferSession sample creates only a custom resource; it does not initiate a functioning VMware migration until a controller and adapter are implemented and installed.

## 6. Other destination contracts

The current destination enum also includes KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP. Treat these as declared provider contracts, not verified live adapters.

## 7. Source compatibility and operational safety

Version parser support for OpenShift 4.x.x and 5.x.x is not equivalent to tested cluster compatibility. Qualify the exact OCP minor, OpenShift Virtualization operator, KubeVirt, storage and networking combination.

Before any migration: inventory workloads, validate storage and network mapping, complete security preflight, fence the source, transfer and verify data, validate destination boot, require explicit activation approval, and preserve rollback until source retirement is separately approved.

## 8. Uninstall considerations

Export required custom resources before deleting CRDs. Removing a CRD also removes its custom resources.
