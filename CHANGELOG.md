# Changelog

## v1.0.0-build-0071 — Controller-runtime reconciliation foundation

- Replaced the contract-only executable with a controller-runtime manager and namespaced Lease-based leader election.
- Added TransferSession reconciliation for source/version, OpenShift Virtualization alignment, destination catalog and SecurityProfile preflight.
- Added SecurityProfile watches, namespace-scoped cache and explicit status conditions; successful preflight does not start a migration.
- Added status subresource schema, health/readiness probes, manager Deployment, Dockerfile and least-privilege RBAC.
- Added a Kubernetes 1.34 startup guard for the OCP 4.21.x runtime target; OCP 4.22.x requires a separate controller-runtime v0.23.x build.
- Corrected OLM bundle manifest/metadata relative paths and synchronized bundled CRD copies with the canonical CRD bases.
- Kept provider execution, destination readiness, activation, rollback and live cluster qualification explicitly pending.

All notable **Exit Operator** changes are documented here. The API group remains `tools.kerketta.org`; the project is licensed under GNU GPLv3.

## v1.0.0-build-0070 — Proxmox VE and multi-platform provider pathways

- Added `proxmox` as a TransferSession destination in the CRD enum.
- Added a Proxmox VE TransferSession sample.
- Added a provider pathway catalog and shared adapter lifecycle interface for Proxmox, VMware vSphere, KVM/libvirt, OpenStack, Hyper-V, Nutanix AHV, AWS, Azure and Google Cloud.
- Expanded the deterministic destination acceptance matrix to include Proxmox and VMware.
- Documented per-provider control planes, disk/image import workflows, lifecycle stages, safety requirements and implementation order.
- Clarified that provider pathway metadata and API identifiers are not completed adapters or live migration support.


## v1.0.0-build-0069 — OpenShift Virtualization compatibility gate

- Added a VM-specific preflight field pair: `containsVirtualMachines` and `sourceVirtualizationVersion`.
- Enforced matching OCP/OpenShift Virtualization major.minor lines before a VM TransferSession can pass preflight or activation.
- Added unit tests for aligned OCP/OpenShift Virtualization 4.21.x and 4.22.x pairs, differing z-stream values, missing versions and cross-minor rejection.
- Corrected the TransferSession CRD pattern to accept the same numeric 4.x.x and 5.x.x source-version contract as the Go parser.
- Added separate OCP 4.21 and 4.22 VMware samples, official compatibility evidence and a README compatibility preview.
- Clarified that these are repository-level tests and alignment checks, not cluster integration or migration E2E certification.

## v1.0.0-build-0068 — OpenShift 4.x.x and 5.x.x source version contract

- Expanded source version validation to accept any numeric `4.minor.patch` and `5.minor.patch` version.
- Added representative lower/upper minor and patch tests and malformed/unsupported-major rejection tests.
- Updated README, installation guidance, roadmap, About page, CI and release metadata.
- Clarified that parser acceptance does not certify all OCP/OpenShift Virtualization/KubeVirt combinations or live migration.

## v1.0.0-build-0067 — VMware vSphere destination contract

- Added `vmware-vsphere` as an explicit destination in the release contract and TransferSession CRD enum.
- Added a VMware TransferSession sample and documented vCenter as the management endpoint for vSphere.
- VMware provider execution, VMDK transfer/conversion, vCenter integration, VM registration, boot and rollback remain unverified E2E work.

## v1.0.0-build-0066 — Exit Operator identity and source compatibility

- Standardized project-facing identity, module, executable, namespace, service account, OperatorHub package and image references.
- Added strict OpenShift source-version validation.
- Added documentation, previews, OLM metadata and CI contract.

## v1.0.0-build-0065 — OperatorHub and release hardening

- Added release-manifest validation, OLM bundle assets and release-hardening documentation.

## v1.0.0-build-0064 — Upgrade and rollback contracts

- Added sequential upgrade validation, checkpoints and rollback eligibility guardrails.

## v1.0.0-build-0063 — Multi-platform migration acceptance matrix

- Added deterministic acceptance planning for KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP.

## v1.0.0-build-0062 — Observability

- Added provider-neutral Prometheus metric registry, metrics Service and optional ServiceMonitor.

## v1.0.0-build-0061 — Security and RBAC contracts

- Added SecurityProfile, least-privilege RBAC checks, Secret-reference boundaries, restricted Pod Security and default-deny network policy expectations.
