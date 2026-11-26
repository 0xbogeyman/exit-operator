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

### Complete version test and validation matrix

Build 0069 separates parser coverage from platform compatibility and live-cluster qualification. This is the complete version-validation scope currently evidenced by the repository test-status and compatibility records.

#### 1. OpenShift source-version parser

| Version family / input | Expected result | Validation evidence |
|---|---|---|
| Numeric OpenShift `4.x.x` (major 4, numeric minor and patch) | Accepted by parser | Parser unit-test coverage |
| Numeric OpenShift `5.x.x` (major 5, numeric minor and patch) | Accepted by parser | Parser unit-test coverage |
| Representative lower/upper minor and patch values in supported 4.x / 5.x families | Accepted when format is valid | Boundary/patch parser tests |
| Malformed version strings (missing components, non-numeric components or invalid format) | Rejected | Negative parser tests |
| Unsupported major-version families | Rejected | Negative parser tests |
| Incomplete/non-exact versions such as `4.21` or `v4.21.1` | Rejected by strict numeric `major.minor.patch` contract | Parser format contract |

The CRD source-version pattern is intended to match the Go parser: exact numeric OpenShift 4.x.x and 5.x.x strings. Parser acceptance does not mean every minor release is supported by Red Hat or qualified by Exit Operator.

#### Explicit OpenShift version ranges

Version notation used below: `x` means any numeric value in that component. For the 4.16–4.22 entries, the minor version is fixed and **all numeric patch/z-stream values** are included. `5.x.x` includes every numeric minor and patch version under major version 5.

| OpenShift Container Platform stream | Parser acceptance | Platform qualification in Exit Operator Build 0069 |
|---|---|---|
| `4.16.x` | Accepted — all numeric patch values | Not individually cluster-qualified |
| `4.17.x` | Accepted — all numeric patch values | Not individually cluster-qualified; Red Hat lifecycle lists 4.17 as EOL |
| `4.18.x` | Accepted — all numeric patch values | Not individually cluster-qualified |
| `4.19.x` | Accepted — all numeric patch values | Not individually cluster-qualified |
| `4.20.x` | Accepted — all numeric patch values | Not individually cluster-qualified |
| `4.21.x` | Accepted — all numeric patch values | Alignment unit tests cover matching OpenShift Virtualization 4.21.x; cluster E2E pending |
| `4.22.x` | Accepted — all numeric patch values | Alignment unit tests cover matching OpenShift Virtualization 4.22.x; cluster E2E pending |
| `5.x.x` | Accepted — all numeric minor and patch values | Parser contract only; no OCP 5.x cluster qualification |

**Important:** parser acceptance is not a statement that a release stream is currently in Red Hat Full Support, Maintenance Support or EUS, nor that OpenShift Virtualization is available for every stream. Check the Red Hat lifecycle page and the matching OpenShift Virtualization documentation for the exact release and update channel. Build 0069's positive compatibility tests are specifically for 4.21.x/4.21.x and 4.22.x/4.22.x; the other listed streams are accepted by the generic parser but are not individually tested or certified.

Official lifecycle reference: [Red Hat OpenShift Container Platform life cycle policy](https://access.redhat.com/support/policy/updates/openshift_operators).

#### 2. OCP and OpenShift Virtualization compatibility tests

| OCP source version | OpenShift Virtualization version | Expected gate result | Build 0069 evidence |
|---|---|---|---|
| 4.21.x | 4.21.x | Pass | Alignment unit tests passed |
| 4.22.x | 4.22.x | Pass | Alignment unit tests passed |
| 4.21.x | 4.22.x | Reject | Cross-minor negative test passed |
| 4.22.x | 4.21.x | Reject | Cross-minor negative test passed |
| Other numeric 4.x.x pair with matching major.minor | Passes implemented alignment comparison | Parser/alignment contract only; not individually platform-qualified |
| 5.x.x | Matching 5.x.x | Passes implemented alignment comparison if both versions parse | Parser contract only; not platform-qualified |

The gate compares **major.minor only**. Differing patch/z-stream values on an otherwise aligned pair are covered by alignment tests. This software check does not independently establish Red Hat patch-level entitlement or support.

#### 3. VM-session preflight and activation validation

| Test condition | Expected result | Build 0069 evidence |
|---|---|---|
| VM session with valid OCP 4.21.x + virtualization 4.21.x | Preflight alignment passes | Targeted unit/helper tests passed |
| VM session with valid OCP 4.22.x + virtualization 4.22.x | Preflight alignment passes | Targeted unit/helper tests passed |
| VM session with cross-minor versions | Block | Targeted unit/helper tests passed |
| VM session with missing virtualization version | Block | Negative unit test passed |
| VM session with malformed virtualization version | Block | Negative unit test passed |
| Activation recheck with misaligned versions | Block | Controller helper test coverage; live-cluster behavior not E2E-tested |
| Container-only session | Virtualization version not required | API/preflight contract |

For VM workloads, set `containsVirtualMachines: true`, `sourceVersion` and `sourceVirtualizationVersion`. The latter must represent the installed OpenShift Virtualization Operator/CSV version. Container-only TransferSessions do not require the virtualization version.

#### 4. Validation execution status

| Validation layer | Current result |
|---|---|
| OpenShift version parser tests | Passed in targeted local Go harness |
| 4.21.x aligned-pair tests | Passed in targeted local Go harness |
| 4.22.x aligned-pair tests | Passed in targeted local Go harness |
| Cross-minor rejection tests | Passed in targeted local Go harness |
| Patch-version variation tests | Passed in targeted local Go harness |
| Missing/malformed virtualization-version rejection | Passed in targeted local Go harness |
| Controller preflight helper tests | Passed in targeted local Go harness |
| Targeted `go vet` for `pkg/ocp`, `pkg/migration`, `controllers`, `pkg/release` | Passed in targeted local Go harness |
| Full `go test ./...`, `go vet ./...` and binary build via `make verify` | Pending successful full-repository execution |
| CRD/OLM bundle validation | Pending |
| Live OCP 4.21 + OpenShift Virtualization 4.21 cluster test | Not run |
| Live OCP 4.22 + OpenShift Virtualization 4.22 cluster test | Not run |
| OCP 5.x cluster test | Not run; parser acceptance only |
| HCO/KubeVirt discovery and component compatibility | Not implemented/qualified by Build 0069 |
| VMware or other destination migration E2E | Not run |

The targeted harness used Go 1.23.2 and covered `pkg/ocp`, `pkg/migration`, `controllers` and `pkg/release`. GitHub Actions run [45860685422](https://github.com/0xbogeyman/exit-operator/actions/runs/45860685422) ended in `startup_failure` with zero jobs, so it did not execute repository CI. A full CI success must not be inferred from targeted local tests.

For detailed execution boundaries and release evidence, see [Build 0069 test status](docs/test-status-1.0.0-build-0069.md), [compatibility evidence](docs/compatibility-1.0.0-build-0069.md) and [release validation checklist](release/validation-checklist-1.0.0-build-0069.md).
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
