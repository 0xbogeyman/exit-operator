# Exit Operator

## Controlled migration exits from Red Hat OpenShift and Kubernetes

![Exit Operator](https://img.shields.io/badge/Exit%20Operator-v1.0.0--build--0066-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Source](https://img.shields.io/badge/source-OpenShift%204.21.x%20%7C%204.22.x-0f766e?style=for-the-badge)
![Status](https://img.shields.io/badge/platform%20E2E-pending-f59e0b?style=for-the-badge)

Exit Operator is a provider-neutral migration and exit-execution operator for workloads leaving Red Hat OpenShift/Kubernetes. It coordinates discovery, compatibility checks, security preflight, transfer planning, destination handoff, readiness validation and explicitly approved activation.

**Release:** `v1.0.0-build-0066` · **API group:** `tools.kerketta.org` · **Runtime namespace:** `exit-operator-system` · **License:** GNU GPLv3

![Exit Operator architecture](docs/images/architecture.svg)

## Migration architecture

![Exit Operator migration workflow](docs/images/migration-workflow.svg)

The required source is OpenShift/Kubernetes, including OpenShift Virtualization/KubeVirt workloads. Destination adapter contracts cover KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP. A listed adapter or accepted version string is not proof of a completed live migration.

## OpenShift source compatibility

| Source version | Code-level version contract | OpenShift Virtualization E2E |
|---|---|---|
| 4.21.x | Unit-test coverage for version validation | **Not yet verified** |
| 4.22.x | Unit-test coverage for version validation | **Not yet verified** |
| Other versions | Rejected by current source-version validator | Not supported by this build |

The automated unit tests exercise representative 4.21 and 4.22 version strings and reject malformed or out-of-range versions. They do not validate an actual cluster, KubeVirt API behavior, VM disks, snapshots, networking, live/cold migration, or destination boot. Those remain explicit integration and E2E gates.

## Safety model

`inventory → compatibility → security → source fence → transfer → final delta → destination handoff → readiness → explicit approval → activation`

- No activation unless approval and every required safety gate pass.
- Security preflight requires a dedicated service account, namespace isolation, named provider Secret references, restricted Pod Security, default-deny network policy, credential redaction and audit controls.
- Source retirement is a separate irreversible decision; rollback eligibility is checked independently.
- Metrics must not expose credentials, Secret values, tokens or workload payloads.

## Build 0066

- Standardized the product identity as **Exit Operator** and the Go module as `github.com/0xbogeyman/exit-operator`.
- Added a strict OpenShift 4.21.x / 4.22.x source-version contract.
- Enforced the OpenShift/Kubernetes source boundary in migration preflight and activation eligibility.
- Standardized runtime namespace, service account, OperatorHub package, image naming and CI entry points.
- Added installation guidance, current roadmap, release manifest, test-status record, About page and README architecture previews.

## Quick validation

Requires Go 1.22 or later.

```bash
make verify
```

This runs `go test ./...`, `go vet ./...` and builds `./cmd/exit-operator`. It is a repository-level validation only.

## Installation

See [INSTALLATION_AND_GUIDANCE.md](INSTALLATION_AND_GUIDANCE.md) for prerequisites, CRD/RBAC deployment, network-policy considerations, configuration, validation and uninstall guidance.

A source-only deployment outline:

```bash
oc new-project exit-operator-system
oc apply -f config/crd/bases/
oc apply -f config/rbac/
oc apply -f config/metrics/service.yaml
```

Review cluster security policy and provider connectivity before deploying workloads. The current repository includes API contracts and packaging assets; do not interpret this outline as proof of a production-ready controller deployment or a completed OperatorHub publication.

## Documentation

- [Installation and operational guidance](INSTALLATION_AND_GUIDANCE.md)
- [Roadmap and support matrix](ROADMAP.md)
- [Changelog](CHANGELOG.md)
- [About Exit Operator](ui/about.html)
- [Build 0066 implementation guide](docs/implementation-guide-1.0.0-build-0066.md)
- [Build 0066 release manifest](docs/release-manifest-1.0.0-build-0066.md)
- [Build 0066 test status](docs/test-status-1.0.0-build-0066.md)
- [Release validation checklist](release/validation-checklist-1.0.0-build-0066.md)

## Project contract

- Product name: **Exit Operator**
- API group: `tools.kerketta.org` (preserved)
- Release line: `1.0.0`
- Build numbering: monotonically increasing; current build `0066`
- License: GNU GPLv3

Copyright © 2026 Ashish K / 0xbogeyman. Licensed under GNU GPLv3; see [LICENSE](LICENSE).
