# Changelog

All notable **Exit Operator** changes are documented here. The API group remains `tools.kerketta.org`; the project is licensed under GNU GPLv3.

## v1.0.0-build-0066 — Exit Operator identity and source compatibility

### Added
- Standardized the project-facing name, Go module, executable, runtime namespace, service account, OperatorHub package and image references as Exit Operator.
- Added strict source-version validation for OpenShift 4.21.x and 4.22.x.
- Added source-provider checks to preflight and activation eligibility.
- Added installation guidance, roadmap, About page, release manifest, test-status record and README preview artwork.
- Added a CI workflow that tests, vets, builds and validates repository metadata.

### Validation boundary
- Version-contract unit tests cover representative 4.21.x and 4.22.x inputs.
- No live OpenShift Virtualization cluster, VM migration, destination boot or rollback E2E result is claimed by this build.
- CI success is reported only after GitHub Actions returns a successful run.

## v1.0.0-build-0065 — OperatorHub and release hardening
- Added release-manifest validation, OLM bundle assets and release-hardening documentation.
- External image publication, signing, scanning, catalog validation and live platform evidence remain separate release gates.

## v1.0.0-build-0064 — Upgrade and rollback contracts
- Added sequential upgrade validation, checkpoints and rollback eligibility guardrails.
- Live in-cluster upgrade and recovery validation remain environment-dependent.

## v1.0.0-build-0063 — Multi-platform migration acceptance matrix
- Added deterministic acceptance planning for KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP.
- Provider execution and live migration remain environment-dependent.

## v1.0.0-build-0062 — Observability
- Added provider-neutral Prometheus metric registry, metrics Service and optional ServiceMonitor.
- Live scraping and alerting remain deployment gates.

## v1.0.0-build-0061 — Security and RBAC contracts
- Added SecurityProfile, least-privilege RBAC checks, Secret-reference boundaries, restricted Pod Security and default-deny network policy expectations.

## v1.0.0-build-0048–0060 — Migration safety and provider contracts
- Added source-fencing, destination-handoff, rollback-compensation, failure-injection, provider-adapter, networking and storage contract work.
