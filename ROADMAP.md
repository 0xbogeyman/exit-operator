# Exit Operator Roadmap

**Current release:** v1.0.0-build-0081  
**API group:** `tools.kerketta.org`

## Dashboard work in progress

Build 0081 makes Overview phase counts keyboard-accessible drill-down controls. Selecting a phase opens TransferSessions with that phase selected, clears text search so the phase results are complete, and focuses the phase selector. The interaction uses already-loaded data and adds no API access. Security Profiles search/export and existing TransferSession search, filtering, sorting, pagination and ordered CSV export remain. Browser/E2E validation, secure Console integration, versioned Provider/Mapping resources, provider connection tests, per-VM progress resources and execution actions remain open.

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
| Nutanix AHV | `nutanix`` | Build 0070 pathway catalog | Prism Central integration, image import and E2E |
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
| 0073 | Kubernetes 1.34 envtest integration coverage | Assertions exercised locally after watch fix; clean teardown on supported host pending |
| 0074 | Authenticated read-only dashboard foundation | API views, viewer RBAC, Service and OLM packaging added; tests and deployment validation pending |
| 0075 | Dashboard plan workspace | Search, phase filter, CSV export and disconnect clearing added |
| 0076 | Dashboard operations workspace | Responsive overview, phase distribution, recent sessions and read-only session detail view added; browser validation pending |
| 0077 | TransferSession pagination | 25/50/100 rows, filter reset and full filtered-result CSV export added; browser validation pending |
| 0078 | TransferSession sorting | Newest, oldest, name and phase sorting added; filtered CSV follows selected order; browser validation pending |
| 0079 | Security Profiles search | Browser-side search across profile, namespace, allowed namespaces and policy requirements; API/RBAC unchanged |
| 0080 | Security Profiles CSV export | Exports search matches with quoted fields and formula neutralization; no API or RBAC changes |
| 0081 | Overview phase drill-down | Accessible phase controls navigate to the filtered TransferSessions table without new API access |

## Build 0081 runtime compatibility boundary

Build 0081 retains controller-runtime v0.22.5 with Kubernetes API/client libraries v0.34.3 and a Go 1.24 module minimum. The controller-runtime project tests each minor against one matching client-go/Kubernetes minor and explicitly warns that other minors are neither supported nor tested. OCP 4.21 uses Kubernetes 1.34, so the Build 0081 manager is restricted to OCP 4.21.x and performs a startup server-version guard. OCP 4.22 uses Kubernetes 1.35; its manager runtime is not supported by Build 0081 and requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x build. The CSV advertises OCP 4.21 as its maximum compatible minor. OCP 4.22's source/Virtualization alignment envtest case is not manager compatibility evidence.

## Build 0073 envtest coverage

Build 0073 extends the integration test against upstream Kubernetes 1.34 API-server/etcd binaries and canonical CRDs. It verifies aligned OCP 4.21.x and 4.22.x OpenShift Virtualization preflight, cross-minor rejection in both directions, status-subresource writes and requeue after a SecurityProfile change. The test is provisioned by `make test` using setup-envtest v0.24.0. Local Build 0076 execution reached the envtest scenario teardown after a custom-resource watch-type fix; the Windows test process then exited non-zero because upstream cleanup signals are unsupported. The confirmed manual runs [45885046914](https://github.com/0xbogeyman/exit-operator/actions/runs/45885046914) and [45884932478](https://github.com/0xbogeyman/exit-operator/actions/runs/45884932478), plus subsequent push runs [46016351503](https://github.com/0xbogeyman/exit-operator/actions/runs/46016351503), [46016451151](https://github.com/0xbogeyman/exit-operator/actions/runs/46016451151), [46016549230](https://github.com/0xbogeyman/exit-operator/actions/runs/46016549230) and [46027836373](https://github.com/0xbogeyman/exit-operator/actions/runs/46027836373), plus pre-Build 0077 Actions runs [46143625617](https://github.com/0xbogeyman/exit-operator/actions/runs/46143625617), [46143537224](https://github.com/0xbogeyman/exit-operator/actions/runs/46143537224), [46143513589](https://github.com/0xbogeyman/exit-operator/actions/runs/46143513589) and [46143509819](https://github.com/0xbogeyman/exit-operator/actions/runs/46143509819), all ended in startup_failure with zero jobs; no workflow step executed. The runs have no job records; no tests executed. CI verification is temporarily deferred while development continues. Envtest does not include OpenShift operators, HCO/KubeVirt, kubelet, CSI/ODF, NetworkPolicy enforcement or a live OpenShift cluster.

## Next engineering milestones

1. [Temporarily deferred] Restore GitHub Actions execution, run the full Build 0081 envtest suite on a host with supported process cleanup, and complete live OCP 4.21.x qualification for leader election, probes, NetworkPolicy paths and OpenShift-specific API behavior.
2. Add a separate OCP 4.22.x runtime build using controller-runtime v0.23.x and Kubernetes 0.35.x, with an explicit OLM upgrade channel and image/bundle qualification.
3. Implement read-only source discovery for ClusterVersion, OpenShift Virtualization CSV, HyperConverged health, KubeVirt version and served API resources.
4. Establish an evidence-backed OCP minor × OpenShift Virtualization × KubeVirt compatibility matrix, including component health and served API discovery.
5. Implement Proxmox VE adapter first: API-token auth, TLS verification, node/storage/bridge discovery, UPID task polling, disk import, VM configuration and idempotent cleanup.
6. Implement resumable transfer, checksum verification and disk conversion primitives.
7. Implement VMware vCenter adapter: secure session lifecycle, inventory mapping, datastore/network discovery, task polling and idempotent cleanup.
8. Add destination readiness, guest/application health, rollback and source-retirement controls.
9. Complete destination-specific integration/E2E, OLM validation, image signing/scanning/publication and catalog testing.

Release evidence must distinguish parser unit tests, compatibility unit tests, manifest validation, cluster integration tests, provider E2E and production acceptance.


## Build 0073 — Expanded envtest qualification coverage

- [x] Add an aligned OCP 4.22.x / OpenShift Virtualization 4.22.x source-preflight case to Kubernetes 1.34 envtest.
- [x] Add reverse cross-minor rejection (OCP 4.22.x / Virtualization 4.21.x).
- [x] Assert successful 4.22 source-pair preflight does not enable execution or activation.
- [x] Add manual GitHub Actions workflow_dispatch trigger.
- [ ] Execute envtest and repository verification in GitHub Actions.
- [ ] Complete live OCP 4.21.x manager E2E.
- [ ] Build and qualify a separate controller-runtime v0.23.x / Kubernetes 0.35.x manager for OCP 4.22.x.

The 4.22 envtest case validates only the source/virtualization major.minor preflight contract. It does not validate the Build 0073 manager on Kubernetes 1.35; this manager remains restricted to Kubernetes 1.34 / OCP 4.21.x.
