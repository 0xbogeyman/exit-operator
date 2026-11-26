# Exit Operator Build 0070 — Release Validation Checklist

## Provider pathway contracts

- [x] Add Proxmox VE destination identifier to TransferSession CRD.
- [x] Add Proxmox VE to deterministic destination acceptance matrix.
- [x] Add provider pathway catalog for Proxmox, VMware, KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP.
- [x] Add Proxmox TransferSession sample.
- [x] Document per-provider control plane, disk/import pathway and lifecycle stages.
- [x] Define the shared provider adapter lifecycle interface.
- [ ] Execute `go test ./...` in CI.
- [ ] Execute `go vet ./...` in CI.
- [ ] Run CRD schema and OLM bundle validation.
- [ ] Implement Proxmox REST API client, token authentication and TLS validation.
- [ ] Implement Proxmox node, storage, bridge and VLAN discovery.
- [ ] Implement asynchronous task/UPID polling, disk import, VM configuration and idempotent reconciliation.
- [ ] Run Proxmox integration tests covering failure, retry, checksum and rollback.
- [ ] Run live migration E2E with guest and application readiness validation.

## Cross-provider release gates

- [ ] Implement provider-specific clients and Secret-backed authentication.
- [ ] Validate disk conversion and integrity for each target format.
- [ ] Validate storage capacity, network mapping, VLAN/MTU and compute constraints.
- [ ] Validate destination boot/readiness and explicit activation approval.
- [ ] Verify cleanup and rollback without premature source retirement.
- [ ] Publish per-provider tested version matrix and evidence artifacts.

## Release decision

Build 0070 adds API/catalog/documentation pathways. Do not mark any destination as production-supported until its adapter, integration tests, live migration E2E and rollback tests have passed.
