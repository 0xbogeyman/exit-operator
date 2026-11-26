# Exit Operator

## Controlled migration exits from Red Hat OpenShift and Kubernetes

![Exit Operator](https://img.shields.io/badge/Exit%20Operator-v1.0.0--build--0068-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Source](https://img.shields.io/badge/source-OpenShift%204.x.x%20%7C%205.x.x-0f766e?style=for-the-badge)
![Status](https://img.shields.io/badge/platform%20E2E-pending-f59e0b?style=for-the-badge)

Exit Operator is a provider-neutral migration and exit-execution operator for workloads leaving Red Hat OpenShift/Kubernetes. It coordinates discovery, compatibility checks, security preflight, transfer planning, destination handoff, readiness validation and explicitly approved activation.

**Release:** `v1.0.0-build-0068` · **API group:** `tools.kerketta.org` · **Runtime namespace:** `exit-operator-system` · **License:** GNU GPLv3

![Exit Operator architecture](docs/images/architecture.svg)

## Migration architecture

![Exit Operator migration workflow](docs/images/migration-workflow.svg)

The required source is OpenShift/Kubernetes, including OpenShift Virtualization/KubeVirt workloads. Destination contracts cover **VMware vSphere/vCenter**, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP. VMware is an explicit destination identifier (`vmware-vsphere`); vCenter is the management endpoint for vSphere.

A listed adapter or accepted API value is not proof of a completed live migration. Destination provider execution, disk conversion, network mapping, guest readiness and rollback require integration and E2E validation.

## OpenShift source-version contract

| Source version | Version parser | OpenShift Virtualization E2E |
|---|---|---|
| OpenShift 4.x.x (all numeric minor/patch versions) | Accepted by unit-tested parser | Not yet verified across the full matrix |
| OpenShift 5.x.x (all numeric minor/patch versions) | Accepted by unit-tested parser | Not yet verified across the full matrix |
| Major versions other than 4 or 5 | Rejected | Not supported |

The validator accepts exact numeric `major.minor.patch` strings for major versions 4 and 5. This is a software version gate, not a claim that every minor release, Kubernetes API level, OpenShift Virtualization release, or KubeVirt version has been tested. Cluster-level compatibility must be qualified against the exact OCP and OpenShift Virtualization versions.

## Destination coverage and evidence

| Destination | API/contract identifier | Live migration E2E |
|---|---|---|
| VMware vSphere / vCenter | `vmware-vsphere` | Not yet verified |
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

## Build 0068

- Expanded source version validation from selected 4.21/4.22 releases to every numeric OpenShift 4.x.x and 5.x.x version.
- Added positive tests across low/high minor and patch values, plus malformed and unsupported-major rejection cases.
- Updated release metadata, CI assertions, About page and support documentation.
- Preserved VMware destination work, API group `tools.kerketta.org`, GNU GPLv3 and release line 1.0.0.

## Quick validation

Requires Go 1.22 or later.

```bash
make verify
```

This runs `go test ./...`, `go vet ./...` and builds `./cmd/exit-operator`. It is repository-level validation only.

## Installation and documentation

- [Installation and operational guidance](INSTALLATION_AND_GUIDANCE.md)
- [Roadmap and support matrix](ROADMAP.md)
- [Changelog](CHANGELOG.md)
- [About Exit Operator](ui/about.html)
- [Build 0068 release manifest](docs/release-manifest-1.0.0-build-0068.md)
- [Build 0068 test status](docs/test-status-1.0.0-build-0068.md)
- [Build 0068 release checklist](release/validation-checklist-1.0.0-build-0068.md)

## Project contract

- Product name: **Exit Operator**
- API group: `tools.kerketta.org` (preserved)
- Release line: `1.0.0`
- Build numbering: monotonically increasing; current build `0068`
- License: GNU GPLv3

Copyright © 2026 Ashish K / 0xbogeyman. Licensed under GNU GPLv3; see [LICENSE](LICENSE).
