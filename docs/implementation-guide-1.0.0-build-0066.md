# Exit Operator Build 0066 — Identity and Source Compatibility

Build 0066 establishes consistent project identity and a narrow OpenShift source-version contract.

## Product and API identity

- Product/display name: Exit Operator
- Go module: `github.com/0xbogeyman/exit-operator`
- Executable: `cmd/exit-operator`
- API group: `tools.kerketta.org` (preserved)
- Runtime namespace: `exit-operator-system`
- Service account: `exit-operator-controller-manager`
- OLM package: `exit-operator`
- Container image reference: `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0066`

## Source compatibility contract

The validator accepts OpenShift 4.21.x and 4.22.x version strings and rejects other minor versions. It is a source-version guardrail only. It does not discover a cluster, inspect installed OpenShift Virtualization CSVs, validate KubeVirt APIs or prove that a VM can be transferred.

## Activation safety

A session must identify the required OpenShift/Kubernetes source, a valid source version, a destination, explicit approval, security readiness, source-fence confirmation and destination readiness before activation is eligible.

## Evidence classification

- Unit tests: code-level parser and contract checks.
- CI: pending until the workflow run is observed green.
- OCP 4.21.x / 4.22.x integration: pending.
- OpenShift Virtualization migration E2E: pending.
- Destination boot, application validation and rollback E2E: pending.
