# UVEO

## OpenShift/Kubernetes Exit-Strategy Migration Tool

![UVEO](https://img.shields.io/badge/UVEO-v1.0.0--build--0061-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Target](https://img.shields.io/badge/target-OpenShift%20Virtualization%204.21%2F4.22-ef4444?style=for-the-badge)

UVEO is a migration tool for organizations that need a controlled exit from Red Hat OpenShift or upstream Kubernetes to another virtualization or cloud platform. It discovers workloads, validates source and destination compatibility, transfers VM data, hands off the destination, and activates workloads only after explicit safety and security gates pass.

UVEO is the migration and execution layer—not a generic strategy-planning product. Its purpose is to make an OpenShift/Kubernetes exit technically repeatable, auditable, and reversible across supported destination platforms such as OpenShift Virtualization/KubeVirt, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, and GCP.

**Release:** `v1.0.0-build-0061`  
**API group:** `tools.kerketta.org`  
**Runtime namespace:** `uveo-system`  
**License:** GNU GPLv3

## Build 0061: Security/RBAC Hardening

This release adds a security preflight boundary around the migration path:

- dedicated `uveo-operator` ServiceAccount;
- least-privilege RBAC validation with deterministic rule canonicalization;
- explicit provider-Secret access boundary;
- rejection of wildcard RBAC verbs and resources;
- restricted Pod Security baseline;
- default-deny NetworkPolicy baseline;
- credential-redaction and audit/event security gates;
- `SecurityProfile` `v1alpha1` CRD and samples;
- build-specific CI, OperatorHub bundle, docs, UI mockup, and release manifest.

```text
Operator → SecurityProfile → Security Preflight → FAIL/BLOCK or PASS → Migration
                 ├─ RBAC / Secret boundary
                 ├─ namespace isolation
                 ├─ Pod Security: restricted
                 ├─ NetworkPolicy: default deny
                 └─ redaction + audit controls
```

## Migration exit workflow

```text
Red Hat OpenShift / Kubernetes
             │
             ▼
       UVEO discovery
             │
             ▼
 Source compatibility + security preflight
             │
       ┌─────┴─────┐
       ▼           ▼
   BLOCK/REVIEW   PASS
                       │
                       ▼
       Transfer → destination handoff → readiness
                       │
                       ▼
                approved activation
```

UVEO keeps source fencing, final-delta validation, destination readiness, rollback compensation, and operator approval as separate gates. A real cluster is required to validate infrastructure behavior; the repository's contract tests and UI are not live migration evidence.

## Source-to-destination migration flow

UVEO applies the same controlled execution flow to every supported source and destination pair. The exit path is:

```text
Source discovery → inventory → compatibility preflight → security preflight
        → quiesce/fence → snapshot or incremental transfer → final delta
        → destination handoff → readiness checks → approved activation
        → source retirement or rollback
```

All source platforms converge on the same provider-neutral migration model, while each destination adapter performs its platform-specific disk, network, identity, and VM/VMI handoff.

| Source platform | Destination platforms |
| --- | --- |
| Red Hat OpenShift Virtualization / KubeVirt | KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, GCP |
| Red Hat OpenShift application workloads | KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, GCP |
| Upstream Kubernetes / KubeVirt | KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, GCP |
| KVM/libvirt | OpenShift Virtualization/KubeVirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, GCP |
| OpenStack | OpenShift Virtualization/KubeVirt, KVM/libvirt, Hyper-V, Nutanix, AWS, Azure, GCP |
| Hyper-V | OpenShift Virtualization/KubeVirt, KVM/libvirt, OpenStack, Nutanix, AWS, Azure, GCP |
| Nutanix AHV | OpenShift Virtualization/KubeVirt, KVM/libvirt, OpenStack, Hyper-V, AWS, Azure, GCP |
| AWS EC2 | OpenShift Virtualization/KubeVirt, KVM/libvirt, OpenStack, Hyper-V, Nutanix, Azure, GCP |
| Microsoft Azure | OpenShift Virtualization/KubeVirt, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, GCP |
| Google Cloud Platform | OpenShift Virtualization/KubeVirt, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure |

### Complete platform matrix

NaN
NaN
NaN
NaN
NaN
NaN
NaN
NaN
NaN
NaN
0
NaN
0## Roadmap

| Build | Migration capability | Status |
| --- | --- | --- |
| 0048 | Idempotent source fencing | Complete* |
| 0049 | OpenShift VM/VMI destination handoff | Complete* |
| 0050 | Rollback and compensation | Complete* |
| 0051 | Deterministic failure injection | Complete* |
| 0052 | OpenShift Virtualization 4.21/4.22 E2E harness | Complete* |
| 0053 | OpenStack destination adapter | Complete* |
| 0054 | Hyper-V destination adapter | Complete* |
| 0055 | Nutanix destination adapter | Complete* |
| 0056 | AWS EC2 destination adapter | Complete* |
| 0057 | Azure destination adapter | Complete* |
| 0058 | GCP destination adapter | Complete* |
| 0059 | Production networking hardening | Complete* |
| 0060 | Storage hardening | Complete* |
| 0061 | Security/RBAC hardening | Complete* |
| 0062 | Observability and Prometheus | Next |
| 0063 | Full multi-platform migration E2E matrix | Planned |
| 0064 | Upgrade and rollback testing | Planned |
| 0065+ | OperatorHub and release hardening | Planned |

`*` means the implementation and contract layer is complete. Live source-cluster, destination-platform, data-plane, performance, and failover validation remain environment-dependent gates.

## Repository layout

| Path | Purpose |
| --- | --- |
| `api/` | Provider-neutral API models |
| `pkg/security/` | Security policy and RBAC validation |
| `pkg/migration/` | Migration session state and gates |
| `controllers/` | Reconciliation boundary |
| `config/` | CRDs, RBAC, policies, and samples |
| `bundle/` | OperatorHub/OLM bundle |
| `ui/` | Console mockup and preview |
| `docs/` | Implementation, roadmap, release, and test status |
| `release/` | Build manifest and checksums |

## Validate locally

```bash
go test ./...
go vet ./...
go build ./cmd/uveo-operator
```

The automated suite validates security contracts. A live OpenShift/Kubernetes cluster is still required for infrastructure E2E validation; this release does not claim that gate is complete without a cluster.

## Installation outline

```bash
kubectl create namespace uveo-system
kubectl apply -f config/crd/bases/
kubectl apply -f config/rbac/
kubectl apply -f config/samples/securityprofile-v1.0.0-build-0061.yaml
```

Review the security profile and cluster policy before enabling a migration. UVEO is intentionally non-mutating during preflight and does not broaden permissions for controller convenience.

## Attribution

Copyright © 2026 Ashish K / 0xbogeyman. Licensed under the GNU General Public License v3.0; see [`LICENSE`](LICENSE).

