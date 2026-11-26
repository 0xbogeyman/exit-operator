# Exit Operator Build 0063 — Multi-platform Migration E2E Matrix

Build 0063 defines the deterministic acceptance matrix for migrations leaving Red Hat OpenShift/Kubernetes.

## Scope

The sole supported source is `openshift-kubernetes`, including OpenShift Virtualization/KubeVirt workloads. The matrix covers the following destination adapters:

- KVM/libvirt
- OpenStack
- Hyper-V
- Nutanix
- AWS
- Azure
- GCP

Every planned scenario has the same mandatory gates: inventory, security, storage, network, transfer, handoff, readiness, and approved activation. Plans are canonicalized by destination and reject duplicated, unsupported, or non-OpenShift source input.

## Evidence boundary

This contract does not run a migration, authenticate to a cloud provider, create test VMs, move disks, or certify any target. Those actions need isolated source and destination environments, provider credentials, test data, and explicit change control.
