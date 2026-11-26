# Exit Operator Build 0068 — Test Status

## Repository tests

| Test | Status | Evidence |
|---|---|---|
| OpenShift 4.x.x parser acceptance | Added; CI run pending | `pkg/ocp/version_test.go` |
| OpenShift 5.x.x parser acceptance | Added; CI run pending | `pkg/ocp/version_test.go` |
| Unsupported major/malformed version rejection | Added; CI run pending | `pkg/ocp/version_test.go` |
| VMware destination required in release manifest | Retained; CI run pending | `pkg/release/manifest_test.go` |
| Go tests, vet, build | CI run pending | GitHub Actions |

## Platform and provider evidence

| Platform/provider | Status |
|---|---|
| OpenShift 4.x.x version parser | Unit-test contract; representative values only |
| OpenShift 5.x.x version parser | Unit-test contract; representative values only |
| API/CRD acceptance across all OCP minors | Not yet tested |
| OpenShift Virtualization/KubeVirt across 4.x.x and 5.x.x | Not yet tested as a complete matrix |
| VMware vSphere/vCenter destination | Contract and sample only; provider E2E not yet implemented/verified |
| Other destination providers | Contract coverage only; no live migration E2E evidence |

Do not describe every OCP 4/5 release as certified based solely on parser acceptance. Record exact cluster version, OpenShift Virtualization operator version, KubeVirt API, storage/network configuration and test results for each qualification run.
