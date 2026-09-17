# UVEO

## Universal Virtualization Environment Orchestrator

![UVEO](https://img.shields.io/badge/UVEO-v1.0.0--build--0061-2563eb?style=for-the-badge)
![License](https://img.shields.io/badge/license-GNU%20GPLv3-22c55e?style=for-the-badge)
![Target](https://img.shields.io/badge/target-OpenShift%20Virtualization%204.21%2F4.22-ef4444?style=for-the-badge)

UVEO is a provider-neutral Kubernetes operator for controlled virtual-machine migration. It separates discovery, preflight validation, data transfer, destination handoff, activation, rollback, and security gates so migration actions are explicit, auditable, and repeatable.

**Release:** `v1.0.0-build-0061`  
**API group:** `tools.kerketta.org`  
**Runtime namespace:** `uveo-system`  
**License:** GNU GPLv3

## Build 0061: Security/RBAC Hardening

This release adds a security preflight boundary around the operator:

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
