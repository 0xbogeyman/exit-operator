# Changelog

All notable **Exit Operator** changes are documented here. The API group remains `tools.kerketta.org`; the project is licensed under GNU GPLv3.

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
