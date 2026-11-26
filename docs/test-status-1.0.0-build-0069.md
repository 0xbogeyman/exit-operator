# Exit Operator Build 0069 — Test Status

## Source-version range and test scope

The Go parser/CRD contract accepts `4.16.x`, `4.17.x`, `4.18.x`, `4.19.x`, `4.20.x`, `4.21.x`, `4.22.x` (all numeric patch/z-stream values for each listed minor), and `5.x.x` (all numeric minor and patch values). This is generic parser behavior, not proof that each minor/patch combination has an individual test case or is currently supported by Red Hat.

Build 0069's targeted positive OpenShift Virtualization alignment cases are 4.21.x/4.21.x and 4.22.x/4.22.x. Other listed OCP streams have not been cluster-qualified by this build. OCP 4.17 is EOL per Red Hat's lifecycle listing. See the [official lifecycle policy](https://access.redhat.com/support/policy/updates/openshift_operators).

## Repository test coverage

| Test | Status | Execution evidence |
|---|---|---|
| OpenShift 4.x.x / 5.x.x parser acceptance and rejection | Passed | Targeted local Go test harness |
| OCP 4.21.x + OpenShift Virtualization 4.21.x alignment | Passed | Targeted local Go test harness |
| OCP 4.22.x + OpenShift Virtualization 4.22.x alignment | Passed | Targeted local Go test harness |
| OCP 4.21.x + OpenShift Virtualization 4.22.x rejection | Passed | Targeted local Go test harness |
| OCP 4.22.x + OpenShift Virtualization 4.21.x rejection | Passed | Targeted local Go test harness |
| Missing/malformed virtualization version blocks VM session | Passed | Targeted local Go test harness |
| Controller preflight helper alignment behavior | Passed | Targeted local Go test harness |
| Release manifest and VMware destination contract | Source tests retained | Full repository execution pending |
| Full Go tests, vet and build | CI workflow configured | Full repository execution pending |

The targeted local harness ran go test and go vet for pkg/ocp, pkg/migration, controllers and pkg/release using Go 1.23.2. It is not a substitute for the full repository make verify run.

The Build 0069 GitHub Actions run [45860685422](https://github.com/0xbogeyman/exit-operator/actions/runs/45860685422) ended with startup_failure and **zero jobs**. GitHub did not execute the workflow steps; this is neither a test failure nor a successful CI result. Full repository CI remains unverified.

## Platform/provider evidence

| Platform/provider | Status |
|---|---|
| OCP 4.21 + OpenShift Virtualization 4.21 | Red Hat documents matching-minor support; Exit Operator alignment unit tests pass in the targeted harness; real-cluster E2E not run |
| OCP 4.22 + OpenShift Virtualization 4.22 | Red Hat documents matching-minor support; Exit Operator alignment unit tests pass in the targeted harness; real-cluster E2E not run |
| OCP 4.21 + OpenShift Virtualization 4.22 | Red Hat cross-minor rule says unsupported; Exit Operator preflight rejects in the targeted harness |
| OCP 4.22 + OpenShift Virtualization 4.21 | Red Hat cross-minor rule says unsupported; Exit Operator preflight rejects in the targeted harness |
| KubeVirt component compatibility | Not independently discovered or qualified |
| VMware vSphere/vCenter destination | Contract and samples only; provider E2E not yet implemented/verified |
| Other destination providers | Contract coverage only; no live migration E2E evidence |

The test source being present is not the same as a successful full repository test execution. Record the actual go test ./..., go vet ./..., build, CRD validation and cluster E2E outputs before release sign-off.
