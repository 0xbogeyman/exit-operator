# Exit Operator

## Controlled migration from Red Hat OpenShift and Kubernetes

![Exit Operator](https://img.shields.io/badge/Exit%20Operator-v1.0.0--build--0074-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Source versions](https://img.shields.io/badge/source-OCP%204.16%E2%80%934.22%20%7C%205.x-0f766e?style=for-the-badge)
![Cluster E2E](https://img.shields.io/badge/cluster%20E2E-pending-f59e0b?style=for-the-badge)

Exit Operator is a provider-neutral Kubernetes/OpenShift workload migration operator. It is designed to coordinate source discovery, compatibility and security preflight, transfer planning, destination handoff, readiness checks, explicit approval and controlled activation.

> **Evidence status:** Build 0073 extends Kubernetes 1.34 envtest coverage to aligned OCP 4.21.x and 4.22.x source/Virtualization pairs, cross-minor rejection in both directions, CRD status updates and SecurityProfile watch requeue. The suite is wired into `make test` through pinned controller-runtime v0.22.5 setup-envtest assets. The new cases are committed but not yet executed. The confirmed manual runs [45885046914](https://github.com/0xbogeyman/exit-operator/actions/runs/45885046914) and [45884932478](https://github.com/0xbogeyman/exit-operator/actions/runs/45884932478), plus subsequent push runs [46016351503](https://github.com/0xbogeyman/exit-operator/actions/runs/46016351503), [46016451151](https://github.com/0xbogeyman/exit-operator/actions/runs/46016451151), [46016549230](https://github.com/0xbogeyman/exit-operator/actions/runs/46016549230) and [46027836373](https://github.com/0xbogeyman/exit-operator/actions/runs/46027836373), plus latest push run [46047536223](https://github.com/0xbogeyman/exit-operator/actions/runs/46047536223), all ended in `startup_failure` with zero jobs; no workflow step executed. CI verification is temporarily deferred while the Actions startup issue is resolved; the manager remains restricted to OCP 4.21.x; OCP 4.22.x still requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x build. Live OCP 4.21 cluster qualification and OCP 4.22 runtime qualification remain pending.
> **Build 0074 status:** Authenticated read-only dashboard, user-scoped Kubernetes RBAC, dashboard Service and viewer Role are implemented in the draft branch. The current draft also repairs dashboard JavaScript asset syntax, adds source/embedded synchronization coverage, and corrects the OLM upgrade edge to Build 0073. The CI workflow targets GitHub-hosted Ubuntu; account billing/Actions authorization must still permit runner provisioning. Dashboard tests, full verification, image build, OLM validation and live cluster qualification have not yet passed.
> At inspected revision `df1199959be1300c47f4b3984a510b038a4607c9`, Build 0074 Actions runs [46112577534](https://github.com/0xbogeyman/exit-operator/actions/runs/46112577534) and [46112555501](https://github.com/0xbogeyman/exit-operator/actions/runs/46112555501) ended in `startup_failure`; both jobs endpoints were empty. No tests ran.
> At inspected revision `b732481985190f67c9fdf2eb48978ef9fc5d3958`, run [46112847141](https://github.com/0xbogeyman/exit-operator/actions/runs/46112847141) also ended in `startup_failure` with zero jobs. No workflow step ran. At revision `842fea550eed0f4a14e264cd86222fdd83ca4a53`, runs [46113349535](https://github.com/0xbogeyman/exit-operator/actions/runs/46113349535) and [46113322599](https://github.com/0xbogeyman/exit-operator/actions/runs/46113322599) had zero jobs and executed no tests.
At inspected revision `3f92789bf7f79d9695c0a9f8a4579e748d95e927`, runs [46113179407](https://github.com/0xbogeyman/exit-operator/actions/runs/46113179407) and [46113182696](https://github.com/0xbogeyman/exit-operator/actions/runs/46113182696) ended in `startup_failure` with zero jobs and a workflow path that did not match the repository CI workflow; no tests ran.

**Release:** `1.0.0` · **Build:** `0074` · **API group:** `tools.kerketta.org` · **Namespace:** `exit-operator-system` · **License:** GNU GPLv3

![Exit Operator architecture](docs/images/architecture.svg)

![Exit Operator envtest validation](docs/images/envtest-validation.svg)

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

| OCP version stream | Accepted input range | Qualification boundary |
|---|---|---|
| `4.16.x` | Any numeric patch/z-stream for minor 4.16 | Parser contract only; cluster E2E not run |
| `4.17.x` | Any numeric patch/z-stream for minor 4.17 | Parser contract only; cluster E2E not run; Red Hat lifecycle lists 4.17 as EOL |
| `4.18.x` | Any numeric patch/z-stream for minor 4.18 | Parser contract only; cluster E2E not run |
| `4.19.x` | Any numeric patch/z-stream for minor 4.19 | Parser contract only; cluster E2E not run |
| `4.20.x` | Any numeric patch/z-stream for minor 4.20 | Parser contract only; cluster E2E not run |
| `4.21.x` | Any numeric patch/z-stream for minor 4.21 | Parser acceptance and 4.21 alignment unit tests; cluster E2E not run |
| `4.22.x` | Any numeric patch/z-stream for minor 4.22 | Parser acceptance and alignment unit tests; Build 0073 envtest case added (execution pending); cluster E2E not run |
| `5.x.x` | Any numeric minor and patch under major 5 | Parser contract only; no OCP 5.x cluster qualification |

**Version notation:** In `4.16.x` through `4.22.x`, the minor component is fixed and `x` is a wildcard for any numeric patch/z-stream value. `5.x.x` accepts all numeric minor and patch values under major version 5. The implementation contract is strict `major.minor.patch`: inputs such as `4.21`, `v4.21.1`, malformed strings and unsupported major families are not accepted.

**Important distinction:** this is a parser/schema acceptance range, not a vendor support matrix and not a claim that every patch has an individual test case. It does not establish that Red Hat currently supports a release, that OpenShift Virtualization is available for it, or that Exit Operator is certified on it. Check the current Red Hat lifecycle policy and documentation for the exact OCP minor and update channel:
- [Red Hat OpenShift Operator Life Cycles](https://access.redhat.com/support/policy/updates/openshift_operators)

## OpenShift Virtualization compatibility

Red Hat documents a matching-minor relationship between OpenShift Container Platform and OpenShift Virtualization. Build 0069 implements a major.minor alignment guard for TransferSessions that include virtual machines.

![OpenShift Virtualization compatibility matrix](docs/images/compatibility-matrix.svg)

| OCP source | OpenShift Virtualization | Expected alignment result | Build 0069 evidence |
|---|---|---|---|
| 4.21.x | 4.21.x | Pass | Targeted alignment unit tests passed |
| 4.22.x | 4.22.x | Pass | Targeted alignment unit tests passed; envtest case added in Build 0073, execution pending |
| 4.21.x | 4.22.x | Reject | Targeted negative test passed |
| 4.22.x | 4.21.x | Reject | Targeted negative test passed |
| Other matching numeric 4.x.x pair | Passes implemented major.minor comparison if both versions parse | Generic code contract; not individually platform-qualified |
| Matching numeric 5.x.x pair | Passes implemented major.minor comparison if both versions parse | Parser/code contract only; no platform qualification |

The gate compares **major.minor**, not patch. This permits different patch/z-stream values on an otherwise aligned pair. It is a guardrail, not a substitute for Red Hat entitlement, release-channel guidance, component compatibility, or patch-level support checks.

Build 0073 retains controller-runtime v0.22.5 and Kubernetes API/client libraries v0.34.3. The controller-runtime project tests the v0.22 line against Kubernetes 1.34; OCP 4.21 uses Kubernetes 1.34, so Build 0073's manager runtime is restricted to OCP 4.21.x. OCP 4.22 uses Kubernetes 1.35 and is **not supported by this build**; it requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x build. Build 0073's OCP 4.21 manager E2E remains pending.

For VM workloads, populate:
- `containsVirtualMachines: true`
- `sourceVersion`: exact numeric OCP version
- `sourceVirtualizationVersion`: exact installed OpenShift Virtualization Operator/CSV version

Preflight blocks VM sessions when the virtualization version is missing, malformed or on a different major.minor line. The activation path rechecks the alignment contract. Container-only sessions do not require a virtualization version.

Official references:
- [OCP 4.21 — Supported cluster versions for OpenShift Virtualization](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/virtualization/about#virt-about-supported-cluster-versions)
- [OCP 4.22 — Supported cluster versions for OpenShift Virtualization](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/virtualization/about#virt-about-supported-cluster-versions)
- [OCP 4.22 — OpenShift Virtualization update guidance](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/observability/virtualization/support)

## Validation status

Build 0069's OCP/OpenShift Virtualization alignment evidence is inherited. Build 0070's provider catalog, destination planner and shared multi-disk adapter interface tests passed in an isolated Go 1.23.2 harness. Build 0073 extends Kubernetes 1.34 envtest integration coverage; the suite, full repository verification and container build have not yet executed.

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
| Targeted `go vet` | Passed in targeted local harness | Build 0069 packages only |
| Build 0070 provider catalog, destination planner and shared adapter interface tests | Passed in isolated Go 1.23.2 harness | Package-level harness; not full repository CI |
| Build 0071 TransferSession reconciler tests | Added | Historical tests; execution status is documented in the Build 0073 envtest report |
| Build 0074 dashboard auth and SecurityProfile filtering tests | Added, not run | Unit test code only; no successful run recorded |
| Build 0074 bundle Service and viewer Role | Added, not validated | OLM bundle validation pending |
| Full `make verify` / repository-wide tests, vet and build | Pending | No successful full-repository run recorded |
| CRD/OLM bundle validation | Pending | Must be run before release sign-off |
| Live OCP 4.21 + Virtualization 4.21 E2E | Not run | Cluster qualification outstanding |
| Live OCP 4.22 + Virtualization 4.22 E2E | Not run | Cluster qualification outstanding |
| OCP 5.x cluster E2E | Not run | Parser acceptance only |
| Proxmox, VMware and other destination migration E2E | Not run | Provider qualification outstanding |

The Build 0069 targeted local harness used Go 1.23.2 and exercised `pkg/ocp`, `pkg/migration`, `controllers` and `pkg/release`. Build 0070's `pkg/providers`, expanded `pkg/e2e` and `pkg/release` package tests passed in an isolated Go 1.23.2 harness. The complete repository `make verify` has not been run successfully. Build 0073's envtest suite and Docker image build remain pending execution. The confirmed manual runs [45885046914](https://github.com/0xbogeyman/exit-operator/actions/runs/45885046914) and [45884932478](https://github.com/0xbogeyman/exit-operator/actions/runs/45884932478), plus subsequent push runs [46016351503](https://github.com/0xbogeyman/exit-operator/actions/runs/46016351503), [46016451151](https://github.com/0xbogeyman/exit-operator/actions/runs/46016451151), [46016549230](https://github.com/0xbogeyman/exit-operator/actions/runs/46016549230) and [46027836373](https://github.com/0xbogeyman/exit-operator/actions/runs/46027836373), all ended in `startup_failure` with zero jobs; no workflow step executed. This is neither a passing CI result nor a test failure. Full CI remains unverified.

Detailed evidence:
- [Build 0069 test status](docs/test-status-1.0.0-build-0069.md)
- [Build 0069 compatibility evidence](docs/compatibility-1.0.0-build-0069.md)
- [Build 0071 release validation checklist](release/validation-checklist-1.0.0-build-0071.md)

## Controller-runtime reconciliation foundation

Build 0071 introduces the first live Kubernetes controller. It watches `TransferSession` and referenced `SecurityProfile` resources, evaluates source/version and policy preflight, and writes explicit status conditions. A passing preflight is **not** a migration-ready state: provider execution, destination readiness and activation remain disabled.

![Exit Operator controller-runtime architecture](docs/images/controller-runtime-architecture.svg)

| Status | Build 0071 behavior |
|---|---|
| `PreflightReady=True` | Source, version, destination catalog and SecurityProfile checks passed |
| `ExecutionReady=False` | No provider adapter or data-transfer engine is implemented |
| `ActivationReady=False` | Destination readiness and explicit activation are not implemented |

The manager uses Kubernetes Lease leader election, restricts its cache to `exit-operator-system`, and exposes `/healthz` and `/readyz`. It has namespaced read permissions for TransferSessions/SecurityProfiles, status-only write permission for TransferSessions, and Lease permissions. See [controller-runtime implementation notes](docs/controller-runtime-1.0.0-build-0071.md).

## Safety model

`inventory → compatibility → security → source fence → transfer → final delta → destination handoff → readiness → explicit approval → activation`

- Activation is gated on explicit approval and successful required safety checks.
- VM workloads are subject to OpenShift/OpenShift Virtualization major.minor alignment validation.
- Security preflight is designed around dedicated service accounts, namespace isolation, named provider Secret references, restricted Pod Security, default-deny network policy, credential redaction and audit controls.
- Source retirement is a separate irreversible decision; rollback eligibility must be checked independently.
- Metrics and logs must not expose credentials, Secret values, tokens or workload payloads.

## Build 0070 changes

- Added a provider pathway catalog and shared adapter lifecycle interface for Proxmox VE, VMware, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP.
- Added Proxmox VE as a TransferSession destination and deterministic acceptance-matrix pathway.
- Added a Proxmox TransferSession example and provider integration design.
- Added provider catalog, destination planner and release-manifest tests; isolated package-level harness passed, full repository CI pending.
- Preserved the Build 0069 OCP/OpenShift Virtualization alignment guard, API group `tools.kerketta.org`, release line `1.0.0` and GNU GPLv3.

## Build 0073 changes

- Added Kubernetes 1.34 envtest integration coverage for CRD-backed reconciliation, status updates, aligned/cross-minor VM preflight and SecurityProfile watch requeue.
- Added pinned setup-envtest v0.22.5 and Kubernetes 1.34 assets to `make test`; CI runs the suite through `make verify`.
- Added a generated validation preview and synchronized release, installation, About, OLM and CI metadata.
- Test execution is pending a successful GitHub Actions run. Envtest is not live OpenShift E2E.

## Build 0071 changes

- Added a controller-runtime manager with namespaced cache, Lease leader election, liveness/readiness probes, scheme registration and a Kubernetes 1.34 server-version guard for the OCP 4.21 runtime target.
- Added a TransferSession reconciler that validates source provider/version, OpenShift Virtualization minor alignment, destination catalog membership and SecurityProfile policy.
- Added SecurityProfile watches so profile changes requeue dependent TransferSessions.
- Added a status subresource with `PreflightReady`, `ExecutionReady` and `ActivationReady` conditions; preflight success does not start a migration.
- Added a non-root manager Deployment, multi-stage Dockerfile, least-privilege RBAC and restricted API/DNS NetworkPolicy paths.
- Retained the Build 0070 Proxmox and multi-platform provider pathway catalog and shared multi-disk adapter interface.
- Preserved API group `tools.kerketta.org`, release line `1.0.0` and GNU GPLv3.

## Quick validation

Requires Go 1.27.4 or later for the CI toolchain. The first `make test` run downloads pinned envtest tooling and Kubernetes 1.34 control-plane binaries.

```bash
make verify
```

The `make test` target provisions envtest v0.22.5 assets for Kubernetes 1.34 and runs `go test ./...`; `make verify` also runs `go vet ./...`, builds `./cmd/exit-operator` and checks release manifests. CI additionally builds the manager container image. A successful execution must be recorded before treating Build 0074 as verified. Envtest does not replace OLM validation, live OCP qualification or migration E2E.

## Dashboard preview (work in progress)

- Added a manager-served dashboard with live Overview, Migration Plans, Providers and Security Profiles views.
- Dashboard API reads use the viewer's bearer token, so Kubernetes RBAC applies to TransferSessions and SecurityProfiles.
- Added a list-only namespaced viewer Role. Manual installs apply the Service and Role; the OLM bundle installs both. An administrator binds the Role to specific users; no broad RoleBinding is created.
- Port-forward access is documented in [dashboard guidance](docs/dashboard-1.0.0-build-0074.md). The dashboard has no public Route, TLS Console integration, or migration mutation endpoints.
- Providers remain marked pathway-only; Mappings are shown as unavailable. VM-level transfer progress, cutover, cancellation and migration execution remain unimplemented.

## Installation and project documentation

- [Installation and operational guidance](INSTALLATION_AND_GUIDANCE.md)
- [Roadmap and support matrix](ROADMAP.md)
- [Changelog](CHANGELOG.md)
- [About Exit Operator](ui/about.html)
- [Build 0070 provider pathways](docs/provider-pathways-1.0.0-build-0070.md)
- [Build 0073 envtest integration](docs/envtest-1.0.0-build-0073.md)
- [Build 0073 test status](docs/test-status-1.0.0-build-0073.md)
- [Build 0073 release manifest](docs/release-manifest-1.0.0-build-0073.md)
- [Build 0073 release validation checklist](release/validation-checklist-1.0.0-build-0073.md)
- [Build 0074 dashboard guidance](docs/dashboard-1.0.0-build-0074.md)
- [Build 0074 test status](docs/test-status-1.0.0-build-0074.md)
- [Build 0074 release manifest](docs/release-manifest-1.0.0-build-0074.md)
- [Build 0074 validation checklist](release/validation-checklist-1.0.0-build-0074.md)
- [Build 0071 controller-runtime implementation](docs/controller-runtime-1.0.0-build-0071.md)
- [Build 0071 release manifest](docs/release-manifest-1.0.0-build-0071.md)
- [Build 0071 test status](docs/test-status-1.0.0-build-0071.md)
- [Build 0069 compatibility evidence](docs/compatibility-1.0.0-build-0069.md)
- [Build 0071 release validation checklist](release/validation-checklist-1.0.0-build-0071.md)

Copyright © 2026 0xbogeyman. Licensed under GNU GPLv3; see [LICENSE](LICENSE).

At inspected Build 0074 revision `62ee0a43120c8c811913986e05ba873d7e3d0b8c`, runs [46113807787](https://github.com/0xbogeyman/exit-operator/actions/runs/46113807787) and [46113764138](https://github.com/0xbogeyman/exit-operator/actions/runs/46113764138) ended in `startup_failure`; both jobs endpoints returned empty lists, so no workflow steps or tests ran. The workflow is configured for the self-hosted runner. Its exact availability cause is unresolved; verify the registered runner is available and Idle. New commits require fresh checks.
