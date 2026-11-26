# Exit Operator

## Controlled migration exits from Red Hat OpenShift and Kubernetes

![Exit Operator](https://img.shields.io/badge/Exit%20Operator-v1.0.0--build--0070-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Source versions](https://img.shields.io/badge/source-OCP%204.16%E2%80%934.22%20%7C%205.x-0f766e?style=for-the-badge)
![Cluster E2E](https://img.shields.io/badge/cluster%20E2E-pending-f59e0b?style=for-the-badge)

Exit Operator is a provider-neutral Kubernetes/OpenShift workload migration operator. It is designed to coordinate source discovery, compatibility and security preflight, transfer planning, destination handoff, readiness checks, explicit approval and controlled activation.

> **Evidence status:** Build 0070 has targeted local unit-test evidence for version parsing and OpenShift Virtualization minor-version alignment. Full repository CI and live-cluster/provider migration E2E are not yet verified. Do not interpret parser acceptance or API contracts as production certification.

**Release:** `1.0.0` · **Build:** `0070` · **API group:** `tools.kerketta.org` · **Namespace:** `exit-operator-system` · **License:** GNU GPLv3

![Exit Operator architecture](docs/images/architecture.svg)

## Architecture and migration flow

![Exit Operator migration workflow](docs/images/migration-workflow.svg)

The source contract is OpenShift/Kubernetes, including OpenShift Virtualization/KubeVirt workloads. Build 0070 adds a provider-pathway catalog and the Proxmox VE destination identifier. These are integration contracts and ordered implementation pathways, not completed provider adapters:

| Destination | API identifier | Evidence boundary |
|---|---|---|
| Proxmox VE | `proxmox` | Provider pathway catalog, CRD enum and sample; REST adapter/E2E pending |
| VMware vSphere / vCenter | `vmware-vsphere` | Provider pathway catalog and samples; adapter/E2E pending |
| KVM / libvirt | `kvm-libvirt` | Provider pathway catalog; adapter/E2E pending |
| OpenStack | `openstack` | Provider pathway catalog; adapter/E2E pending |
| Microsoft Hyper-V | `hyperv` | Provider pathway catalog; adapter/E2E pending |
| Nutanix AHV | `nutanix` | Provider pathway catalog; adapter/E2E pending |
| AWS | `aws` | Provider pathway catalog; adapter/E2E pending |
| Microsoft Azure | `azure` | Provider pathway catalog; adapter/E2E pending |
| Google Cloud | `gcp` | Provider pathway catalog; adapter/E2E pending |

A provider appearing in the API or pathway catalog is not evidence that its adapter can complete disk conversion, network mapping, guest readiness, cutover or rollback in a live environment. See [destination provider pathways](docs/provider-pathways-1.0.0-build-0070.md) for Proxmox stages, disk formats, integration boundaries and implementation order. All live provider adapters and migration E2E remain pending.

## OpenShift version acceptance

The source-version parser and TransferSession CRD schema accept exact numeric OpenShift version strings in these ranges:

| OCP version stream | Accepted input range | Build 0070 platform qualification |
|---|---|---|
| `4.16.x` | Any numeric patch/z-stream for minor 4.16 | Parser contract only; cluster E2E not run |
| `4.17.x` | Any numeric patch/z-stream for minor 4.17 | Parser contract only; cluster E2E not run; Red Hat lifecycle lists 4.17 as EOL |
| `4.18.x` | Any numeric patch/z-stream for minor 4.18 | Parser contract only; cluster E2E not run |
| `4.19.x` | Any numeric patch/z-stream for minor 4.19 | Parser contract only; cluster E2E not run |
| `4.20.x` | Any numeric patch/z-stream for minor 4.20 | Parser contract only; cluster E2E not run |
| `4.21.x` | Any numeric patch/z-stream for minor 4.21 | Parser acceptance and 4.21 alignment unit tests; cluster E2E not run |
| `4.22.x` | Any numeric patch/z-stream for minor 4.22 | Parser acceptance and 4.22 alignment unit tests; cluster E2E not run |
| `5.x.x` | Any numeric minor and patch under major 5 | Parser contract only; no OCP 5.x cluster qualification |

**Version notation:** In `4.16.x` through `4.22.x`, the minor component is fixed and `x` is a wildcard for any numeric patch/z-stream value. `5.x.x` accepts all numeric minor and patch values under major version 5. The implementation contract is strict `major.minor.patch`: inputs such as `4.21`, `v4.21.1`, malformed strings and unsupported major families are not accepted.

**Important distinction:** this is a parser/schema acceptance range, not a vendor support matrix and not a claim that every patch has an individual test case. It does not establish that Red Hat currently supports a release, that OpenShift Virtualization is available for it, or that Exit Operator is certified on it. Check the current Red Hat lifecycle policy and documentation for the exact OCP minor and update channel:
- [Red Hat OpenShift Operator Life Cycles](https://access.redhat.com/support/policy/updates/openshift_operators)

## OpenShift Virtualization compatibility

Red Hat documents a matching-minor relationship between OpenShift Container Platform and OpenShift Virtualization. Build 0070 implements a major.minor alignment guard for TransferSessions that include virtual machines.

![OpenShift Virtualization compatibility matrix](docs/images/compatibility-matrix.svg)

| OCP source | OpenShift Virtualization | Expected alignment result | Build 0070 evidence |
|---|---|---|---|
| 4.21.x | 4.21.x | Pass | Targeted alignment unit tests passed |
| 4.22.x | 4.22.x | Pass | Targeted alignment unit tests passed |
| 4.21.x | 4.22.x | Reject | Targeted negative test passed |
| 4.22.x | 4.21.x | Reject | Targeted negative test passed |
| Other matching numeric 4.x.x pair | Passes implemented major.minor comparison if both versions parse | Generic code contract; not individually platform-qualified |
| Matching numeric 5.x.x pair | Passes implemented major.minor comparison if both versions parse | Parser/code contract only; no platform qualification |

The gate compares **major.minor**, not patch. This permits different patch/z-stream values on an otherwise aligned pair. It is a guardrail, not a substitute for Red Hat entitlement, release-channel guidance, component compatibility, or patch-level support checks.

For VM workloads, populate:
- `containsVirtualMachines: true`
- `sourceVersion`: exact numeric OCP version
- `sourceVirtualizationVersion`: exact installed OpenShift Virtualization Operator/CSV version

Preflight blocks VM sessions when the virtualization version is missing, malformed or on a different major.minor line. The activation path rechecks the alignment contract. Container-only sessions do not require a virtualization version.

Official references:
- [OCP 4.21 — Supported cluster versions for OpenShift Virtualization](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/virtualization/about#virt-about-supported-cluster-versions)
- [OCP 4.22 — Supported cluster versions for OpenShift Virtualization](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/virtualization/about#virt-about-supported-cluster-versions)
- [OCP 4.22 — OpenShift Virtualization update guidance](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/observability/virtualization/support)

## Build 0070 validation report

This section reports the evidence currently recorded for Build 0070. “Passed” below refers to targeted local execution, not a successful full CI pipeline.

| Validation item | Result | Scope / limitation |
|---|---|---|
| Numeric OCP 4.x.x and 5.x.x parser acceptance | Passed in targeted local harness | Generic parser contract; not per-release cluster validation |
| Malformed/incomplete version rejection | Passed in targeted local harness | Strict numeric `major.minor.patch` input |
| OCP 4.21.x + Virtualization 4.21.x | Passed in targeted local harness | Alignment unit tests only |
| OCP 4.22.x + Virtualization 4.22.x | Passed in targeted local harness | Alignment unit tests only |
| 4.21/4.22 cross-minor rejection in both directions | Passed in targeted local harness | Negative alignment tests |
| Patch-version variation on aligned minor | Passed in targeted local harness | Major.minor comparison behavior |
| Missing/malformed virtualization version for VM session | Passed in targeted local harness | Preflight negative tests |
| Controller preflight helper tests | Passed in targeted local harness | Not live-cluster execution |
| Targeted `go vet` | Passed in targeted local harness | Packages listed below |
| Full `make verify` / repository-wide tests, vet and build | Pending | No successful full-repository run recorded |
| CRD/OLM bundle validation | Pending | Must be run before release sign-off |
| Live OCP 4.21 + Virtualization 4.21 E2E | Not run | Cluster qualification outstanding |
| Live OCP 4.22 + Virtualization 4.22 E2E | Not run | Cluster qualification outstanding |
| OCP 5.x cluster E2E | Not run | Parser acceptance only |
| VMware and other destination migration E2E | Not run | Provider qualification outstanding |

The targeted local harness used Go 1.23.2 and exercised `pkg/ocp`, `pkg/migration`, `controllers` and `pkg/release`. GitHub Actions run [45860685422](https://github.com/0xbogeyman/exit-operator/actions/runs/45860685422) ended in `startup_failure` with zero jobs; workflow steps did not execute. This is neither a passing CI result nor a test failure. Full CI remains unverified.

Detailed evidence:
- [Build 0070 test status](docs/test-status-1.0.0-build-0070.md)
- [Build 0070 compatibility evidence](docs/compatibility-1.0.0-build-0070.md)
- [Build 0070 release validation checklist](release/validation-checklist-1.0.0-build-0070.md)

## Safety model

`inventory → compatibility → security → source fence → transfer → final delta → destination handoff → readiness → explicit approval → activation`

- Activation is gated on explicit approval and successful required safety checks.
- VM workloads are subject to OpenShift/OpenShift Virtualization major.minor alignment validation.
- Security preflight is designed around dedicated service accounts, namespace isolation, named provider Secret references, restricted Pod Security, default-deny network policy, credential redaction and audit controls.
- Source retirement is a separate irreversible decision; rollback eligibility must be checked independently.
- Metrics and logs must not expose credentials, Secret values, tokens or workload payloads.

## Build 0070 changes

- Added a provider pathway catalog for Proxmox VE, VMware, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP.\n- Added Proxmox VE as a TransferSession destination and acceptance-matrix pathway.\n- Added a Proxmox TransferSession example and provider integration design.\n- Retained OpenShift Virtualization major.minor alignment validation for VM TransferSessions.
- Added aligned 4.21.x and 4.22.x unit-test cases, cross-minor negative tests and patch-version variation tests.
- Added blocking behavior for missing or malformed virtualization version on VM sessions.
- Updated the TransferSession CRD version pattern to accept the numeric OCP 4.x.x and 5.x.x parser contract.
- Updated compatibility documentation, release metadata and validation records.
- Preserved API group `tools.kerketta.org`, release line `1.0.0` and GNU GPLv3.

## Quick validation

Requires Go 1.22 or later.

```bash
make verify
```

The repository target is intended to run `go test ./...`, `go vet ./...` and build `./cmd/exit-operator`. A successful local execution should be recorded before treating the build as fully verified. It does not replace CRD/OLM validation, cluster integration tests or migration E2E.

## Installation and project documentation

- [Installation and operational guidance](INSTALLATION_AND_GUIDANCE.md)
- [Roadmap and support matrix](ROADMAP.md)
- [Changelog](CHANGELOG.md)
- [About Exit Operator](ui/about.html)
- [Build 0070 provider pathways](docs/provider-pathways-1.0.0-build-0070.md)\n- [Build 0070 release manifest](docs/release-manifest-1.0.0-build-0070.md)
- [Build 0070 test status](docs/test-status-1.0.0-build-0070.md)
- [Build 0070 compatibility evidence](docs/compatibility-1.0.0-build-0070.md)
- [Build 0070 release validation checklist](release/validation-checklist-1.0.0-build-0070.md)

## Project contract

| Property | Value |
|---|---|
| Product name | **Exit Operator** |
| API group | `tools.kerketta.org` |
| Release line | `1.0.0` |
| Current build | `0070` |
| License | GNU GPLv3 |

Copyright © 2026 Ashish K / 0xbogeyman. Licensed under GNU GPLv3; see [LICENSE](LICENSE).
