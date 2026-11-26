# Exit Operator

## Controlled migration exits from Red Hat OpenShift and Kubernetes

![Exit Operator](https://img.shields.io/badge/Exit%20Operator-v1.0.0--build--0067-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Source](https://img.shields.io/badge/source-OpenShift%204.21.x%20%7C%204.22.x-0f766e?style=for-the-badge)
![Status](https://img.shields.io/badge/platform%20E2E-pending-f59e0b?style=for-the-badge)

Exit Operator is a provider-neutral migration and exit-execution operator for workloads leaving Red Hat OpenShift/Kubernetes. It coordinates discovery, compatibility checks, security preflight, transfer planning, destination handoff, readiness validation and explicitly approved activation.

**Release:** `v1.0.0-build-0067` · **API group:** `tools.kerketta.org` · **Runtime namespace:** `exit-operator-system` · **License:** GNU GPLv3

![Exit Operator architecture](docs/images/architecture.svg)

## Migration architecture

![Exit Operator migration workflow](docs/images/migration-workflow.svg)

The required source is OpenShift/Kubernetes, including OpenShift Virtualization/KubeVirt workloads. Destination contracts cover **VMware vSphere/vCenter**, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP. VMware is an explicit supported destination identifier (`vmware-vsphere`); vCenter is the management/control endpoint for the vSphere destination.

A listed adapter or accepted API value is not proof of a completed live migration. VMware vSphere migration execution, disk conversion, network mapping, guest readiness and rollback require destination integration and E2E validation.

## OpenShift source compatibility

| Source version | Code-level version contract | OpenShift Virtualization E2E |
|---|---|---|
| 4.21.x | Unit-test coverage for version validation | **Not yet verified** |
| 4.22.x | Unit-test coverage for version validation | **Not yet verified** |
| Other versions | Rejected by current source-version validator | Not supported by this build |

The automated unit tests exercise representative 4.21 and 4.22 version strings and reject malformed or out-of-range versions. They do not validate an actual cluster, KubeVirt API behavior, VM disks, snapshots, networking, live/cold migration, or destination boot.

## Destination coverage and evidence

| Destination | API/contract identifier | Live migration E2E |
|---|---|---|
| VMware vSphere / vCenter | `vmware-vsphere` | **Not yet verified** |
| KVM / libvirt | `kvm-libvirt` | Not yet verified |
| OpenStack | `openstack` | Not yet verified |
| Microsoft Hyper-V | `hyperv` | Not yet verified |
| Nutanix | `nutanix` | Not yet verified |
| AWS / Azure / GCP | `aws` / `azure` / `gcp` | Not yet verified |

## Safety model

`inventory → compatibility → security → source fence → transfer → final delta → destination handoff → readiness → explicit approval → activation`

- No activation unless approval and every required safety gate pass.
- Security preflight requires a dedicated service account, namespace isolation, named provider Secret references, restricted Pod Security, default-deny network policy, credential redaction and audit controls.
- Source retirement is a separate irreversible decision; rollback eligibility is checked independently.
- Metrics must not expose credentials, Secret values, tokens or workload payloads.

## Build 0067

- Added VMware vSphere/vCenter as an explicit migration destination (`vmware-vsphere`) in the release destination contract and TransferSession CRD.
- Added VMware sample TransferSession and synchronized the README, installation guidance, roadmap, changelog and release manifest.
- Preserved API group `tools.kerketta.org`, GNU GPLv3 and release line 1.0.0.
- Build numbering remains monotonic; current build is 0067.

## Quick validation

Requires Go 1.22 or later.

```bash
make verify
```

This runs `go test ./...`, `go vet ./...` and builds `./cmd/exit-operator`. It is a repository-level validation only.

## Installation

See [INSTALLATION_AND_GUIDANCE.md](INSTALLATION_AND_GUIDANCE.md) for prerequisites, CRD/RBAC deployment, network-policy considerations, configuration, validation and uninstall guidance.

## Documentation

- [Installation and operational guidance](INSTALLATION_AND_GUIDANCE.md)
- [Roadmap and support matrix](ROADMAP.md)
- [Changelog](CHANGELOG.md)
- [About Exit Operator](ui/about.html)
- [Build 0067 release manifest](docs/release-manifest-1.0.0-build-0067.md)
- [Build 0067 test status](docs/test-status-1.0.0-build-0067.md)
- [Release validation checklist](release/validation-checklist-1.0.0-build-0067.md)

## Project contract

- Product name: **Exit Operator**
- API group: `tools.kerketta.org` (preserved)
- Release line: `1.0.0`
- Build numbering: monotonically increasing; current build `0067`
- License: GNU GPLv3

Copyright © 2026 Ashish K / 0xbogeyman. Licensed under GNU GPLv3; see [LICENSE](LICENSE).
