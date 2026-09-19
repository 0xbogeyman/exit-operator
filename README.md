# UVEO

## OpenShift/Kubernetes Exit-Strategy Migration Tool

![UVEO](https://img.shields.io/badge/UVEO-v1.0.0--build--0063-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Target](https://img.shields.io/badge/target-OpenShift%20Virtualization%204.21%2F4.22-ef4444?style=for-the-badge)

UVEO is a migration and exit-execution tool for organizations moving workloads off Red Hat OpenShift/Kubernetes onto another virtualization or cloud platform. Red Hat OpenShift/Kubernetes is the required source environment. UVEO discovers workloads, validates source and destination compatibility, transfers VM data, hands off the destination, and activates workloads only after explicit safety and security gates pass.

UVEO is the migration and execution layer—not a generic strategy-planning product. Its purpose is to make an OpenShift/Kubernetes exit technically repeatable, auditable, and reversible across KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, and GCP destinations.

**Release:** `v1.0.0-build-0063`  
**API group:** `tools.kerketta.org`  
**Runtime namespace:** `uveo-system`  
**License:** GNU GPLv3

## Build 0063: Full Multi-platform Migration E2E Matrix

This release formalizes the full acceptance plan for migrations leaving Red Hat OpenShift/Kubernetes:

- OpenShift/Kubernetes is enforced as the sole source platform;
- destination coverage includes KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, and GCP;
- each scenario has inventory, security, storage, network, transfer, handoff, readiness, and approved-activation gates;
- plans are canonicalized by destination and reject duplicate or unsupported entries;
- the repository includes contract tests, a sample, OperatorHub metadata, release notes, and UI mockup.

```text
OpenShift/Kubernetes → deterministic destination matrix → per-destination gate contract
                             ├─ KVM/libvirt / OpenStack / Hyper-V / Nutanix
                             └─ AWS / Azure / GCP
```

No live migration is certified by the matrix alone. Source fencing, provider authentication, disk transfer, destination boot, data integrity, rollback, and performance validation require isolated target environments.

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

Red Hat OpenShift/Kubernetes is the required source. UVEO uses one provider-neutral migration flow for workloads leaving that source environment, while each destination adapter performs its platform-specific disk, network, identity, and VM handoff.

```text
Red Hat OpenShift/Kubernetes
             │
             ▼
       UVEO discovery
             │
             ▼
 inventory + compatibility + security preflight
             │
             ▼
       quiesce/fence + snapshot or incremental transfer
             │
             ▼
        final delta + destination handoff
             │
             ▼
       readiness checks + approved activation
             │
             ▼
        source retirement or rollback
```

| Required source | Destination platforms |
| --- | --- |
| Red Hat OpenShift/Kubernetes, including OpenShift Virtualization/KubeVirt workloads | KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, GCP |

Destinations are covered by the provider-adapter roadmap. Each source-to-destination migration must pass storage and network compatibility, security policy, data-integrity, destination-readiness, and operator-approval gates. Live platform validation remains environment-dependent.
## Roadmap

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
| 0062 | Observability and Prometheus | Complete* |
| 0063 | Full multi-platform migration E2E matrix | Complete* |
| 0064 | Upgrade and rollback testing | Next |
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
kubectl apply -f config/samples/securityprofile-v1.0.0-build-0063.yaml
```

Review the security profile and cluster policy before enabling a migration. UVEO is intentionally non-mutating during preflight and does not broaden permissions for controller convenience.

## Attribution

Copyright © 2026 Ashish K / 0xbogeyman. Licensed under the GNU General Public License v3.0; see [`LICENSE`](LICENSE).

