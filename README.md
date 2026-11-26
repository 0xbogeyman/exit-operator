# Exit Operator

## Controlled migration exits from Red Hat OpenShift and Kubernetes

![Exit Operator](https://img.shields.io/badge/Exit%20Operator-v1.0.0--build--0069-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Source](https://img.shields.io/badge/source-OpenShift%204.x.x%20%7C%205.x.x-0f766e?style=for-the-badge)
![Status](https://img.shields.io/badge/platform%20E2E-pending-f59e0b?style=for-the-badge)

Exit Operator is a provider-neutral migration and exit-execution operator for workloads leaving Red Hat OpenShift/Kubernetes. It coordinates discovery, compatibility checks, security preflight, transfer planning, destination handoff, readiness validation and explicitly approved activation.

**Release:** `v1.0.0-build-0069` · **API group:** `tools.kerketta.org` · **Runtime namespace:** `exit-operator-system` · **License:** GNU GPLv3

![Exit Operator architecture](docs/images/architecture.svg)

## Migration architecture

![Exit Operator migration workflow](docs/images/migration-workflow.svg)

The required source is OpenShift/Kubernetes, including OpenShift Virtualization/KubeVirt workloads. Destination contracts cover **VMware vSphere/vCenter**, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP. VMware is an explicit destination identifier (`vmware-vsphere`); vCenter is the management endpoint for vSphere.

A listed adapter or accepted API value is not proof of a completed live migration. Destination provider execution, disk conversion, network mapping, guest readiness and rollback require integration and E2E validation.

## OpenShift and OpenShift Virtualization compatibility

Red Hat documents OpenShift Virtualization as platform-aligned: its minor release must match the OpenShift Container Platform minor release. The Build 0069 preflight enforces this major.minor alignment when a TransferSession contains virtual machines.

| OCP source | OpenShift Virtualization | Red Hat platform pairing | Exit Operator evidence |
|---|---|---|---|
| 4.21.x | 4.21.x | Supported aligned minor pairing | Alignment unit tests added; cluster E2E pending |
| 4.22.x | 4.22.x | Supported aligned minor pairing | Alignment unit tests added; cluster E2E pending |
| 4.21.x | 4.22.x | Unsupported cross-minor pairing | Preflight blocks |
| 4.22.x | 4.21.x | Unsupported cross-minor pairing | Preflight blocks |
| 5.x.x | 5.x.x | Parser accepts the version family; exact product pairing must be checked against current Red Hat documentation | Not qualified by this build |

As checked on **26 November 2026**, Red Hat documentation lists OpenShift Virtualization 4.21.24 as the latest stable 4.21 release and 4.22.9 as the latest stable 4.22 release. These are documentation snapshots, not hard-coded patch allowlists. The gate compares major.minor only; it does not certify patch-level eligibility, storage/network prerequisites, KubeVirt component behavior or Exit Operator migration E2E.

![OpenShift Virtualization compatibility matrix](docs/images/compatibility-matrix.svg)

### Source version parser contract

The source parser and CRD schema accept exact numeric `major.minor.patch` strings for every OpenShift 4.x.x and 5.x.x version. This is a syntactic version contract only. It does not mean every OCP minor, OpenShift Virtualization release, Kubernetes API level or KubeVirt combination has been tested.

When migrating VMs, set `containsVirtualMachines: true` and provide `sourceVirtualizationVersion`. Container-only TransferSessions do not require this field.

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
- OpenShift Virtualization major.minor alignment is checked when VM workloads are selected.
- Security preflight requires a dedicated service account, namespace isolation, named provider Secret references, restricted Pod Security, default-deny network policy, credential redaction and audit controls.
- Source retirement is a separate irreversible decision; rollback eligibility is checked independently.
- Metrics must not expose credentials, Secret values, tokens or workload payloads.

## Build 0069

- Added OpenShift Virtualization major.minor alignment validation for VM TransferSessions.
- Added positive tests for aligned OCP/OpenShift Virtualization 4.21.x and 4.22.x pairs, patch-version variation, and negative tests for cross-minor pairs.
- Fixed the TransferSession CRD version pattern so it accepts the same 4.x.x and 5.x.x contract as the Go parser.
- Added separate VMware samples for OCP/OpenShift Virtualization 4.21.x and 4.22.x.
- Updated release metadata, CI assertions, About page, docs and compatibility preview.
- Preserved VMware destination work, API group `tools.kerketta.org`, GNU GPLv3 and release line 1.0.0.

## Quick validation

Requires Go 1.22 or later.

```bash
make verify
```

This runs `go test ./...`, `go vet ./...` and builds `./cmd/exit-operator`. It is repository-level validation only; it does not replace an OpenShift cluster integration or VM migration E2E run.

## Installation and documentation

- [Installation and operational guidance](INSTALLATION_AND_GUIDANCE.md)
- [OpenShift Virtualization compatibility evidence](docs/compatibility-1.0.0-build-0069.md)
- [Roadmap and support matrix](ROADMAP.md)
- [Changelog](CHANGELOG.md)
- [About Exit Operator](ui/about.html)
- [Build 0069 release manifest](docs/release-manifest-1.0.0-build-0069.md)
- [Build 0069 test status](docs/test-status-1.0.0-build-0069.md)
- [Build 0069 release checklist](release/validation-checklist-1.0.0-build-0069.md)

## Project contract

- Product name: **Exit Operator**
- API group: `tools.kerketta.org` (preserved)
- Release line: `1.0.0`
- Build numbering: monotonically increasing; current build `0069`
- License: GNU GPLv3

Copyright © 2026 Ashish K / 0xbogeyman. Licensed under GNU GPLv3; see [LICENSE](LICENSE).
