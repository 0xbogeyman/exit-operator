# Exit Operator Roadmap

**Current release:** v1.0.0-build-0066  
**API group:** `tools.kerketta.org`

## Support and validation matrix

| Area | 4.21.x | 4.22.x | Evidence status |
|---|---|---|---|
| Source version parser | Covered | Covered | Go unit tests |
| API/CRD schema acceptance | Pending | Pending | Requires target-cluster validation |
| OpenShift Virtualization/KubeVirt discovery | Planned | Planned | No live E2E evidence |
| VM disk/snapshot transfer | Planned | Planned | No live E2E evidence |
| Network attachment mapping | Planned | Planned | No live E2E evidence |
| Destination boot and application validation | Planned | Planned | No live E2E evidence |

**Important:** 4.21.x and 4.22.x are the current source-version contract targets. They are not yet certified OpenShift Virtualization compatibility claims.

## Completed repository contracts

| Build | Area | Status |
|---|---|---|
| 0048–0051 | Source fencing, handoff, rollback and failure injection | Contract implementation |
| 0052 | OCP 4.21/4.22 E2E harness | Harness contract only |
| 0053–0058 | Provider adapter contracts | Adapter contracts only |
| 0059–0060 | Networking and storage hardening | Policy contracts |
| 0061 | Security and RBAC | Unit-tested policy contract |
| 0062 | Prometheus observability | Unit-tested registry |
| 0063 | Multi-platform acceptance matrix | Unit-tested planning contract |
| 0064 | Upgrade and rollback boundaries | Unit-tested release contract |
| 0065 | OLM and release hardening | Repository metadata |
| 0066 | Exit Operator identity and OCP source-version preflight | Unit-level version tests |

## Next engineering milestones

1. Replace pure helper functions with a controller-runtime manager, reconcilers, status conditions and leader election.
2. Generate and validate CRDs from canonical API types; add schema/defaulting/validation tests.
3. Implement source discovery and read-only inventory against OpenShift Virtualization.
4. Implement provider adapter interfaces with credential loading, retries, idempotency and bounded concurrency.
5. Implement snapshot/incremental transfer, checksums, final-delta synchronization and recovery checkpoints.
6. Add OCP 4.21.x and 4.22.x cluster CI matrices with supported OpenShift Virtualization versions.
7. Add destination-specific integration tests and VM boot/application health checks.
8. Complete OLM bundle validation, image build/sign/scan/publish and catalog testing.

## Release acceptance

A milestone is complete only when its evidence is linked and reproducible. Unit tests, manifest validation, cluster integration tests, provider E2E and production acceptance must remain separate status categories.
