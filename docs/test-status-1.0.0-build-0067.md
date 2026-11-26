# Exit Operator Build 0067 — Test Status

## Repository tests

| Test | Status | Evidence |
|---|---|---|
| OpenShift 4.21.x and 4.22.x parser cases | Added; CI run pending | `pkg/ocp/version_test.go` |
| VMware destination required in release manifest | Added; CI run pending | `pkg/release/manifest_test.go` |
| CRD destination enum contains VMware | Added; schema validation pending | `config/crd/bases/tools.kerketta.org_transfersessions.yaml` |
| VMware TransferSession example | Added; cluster admission pending | `config/samples/transfersession-v1.0.0-build-0067-vmware.yaml` |
| Go tests, vet, build | CI run pending | GitHub Actions |

## Platform and provider evidence

| Platform/provider | Status |
|---|---|
| OCP 4.21.x source parser | Unit tests only |
| OCP 4.22.x source parser | Unit tests only |
| OpenShift Virtualization on OCP 4.21.x / 4.22.x | Not yet tested on live clusters |
| VMware vSphere/vCenter destination | Contract and sample only; provider E2E not yet implemented/verified |
| Other destination providers | Contract coverage only; no live migration E2E evidence |

Do not describe any platform or destination as certified until cluster-based migration, destination boot, application validation and rollback tests are completed and recorded.
