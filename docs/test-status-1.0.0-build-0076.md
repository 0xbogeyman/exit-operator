# Exit Operator Build 0076 — Test Status

## Current result

Build 0076 adds the responsive dashboard workspace, safe session details, destination-version API output and correct Kubernetes watch decoding for custom resources. The source changes are proposed in draft PR #2.

| Validation | Result | Scope |
|---|---|---|
| Dashboard, release and controller package tests | Passed | `go test -mod=mod ./pkg/dashboard ./pkg/release ./controllers -count=1`; envtest skipped because assets were not set for this run |
| Kubernetes 1.34 envtest scenarios | Assertions reached teardown; command failed during Windows cleanup | The first run exposed a typed watch-object mismatch. After the unstructured-object fix, reconciliation and status assertions completed; `Environment.Stop()` then reported that Windows does not support the upstream process signals for kube-apiserver and etcd |
| Dashboard JavaScript syntax and asset sync | Passed | Node VM syntax parse and byte-for-byte source/embedded comparison |
| Dashboard interactions | Passed in mock-DOM smoke; browser not tested | Overview, phase distribution, recent-session detail dialog, search, phase filtering, formula-safe CSV, disconnect clearing and stale-refresh guard |
| Full repository Go tests | Passed; envtest skipped | `go test -mod=mod ./...` exited 0 with `KUBEBUILDER_ASSETS` unset |
| `go vet ./...` | Passed | Local static analysis |
| Manager binary build | Passed | `go build -o bin\exit-operator-build0076.exe ./cmd/exit-operator` on Windows; no image was built |
| `make verify` | Pending | `make` is unavailable on this Windows host; image and manifest checks remain pending |
| Manager image build | Pending | Build 0076 image |
| OLM bundle validation | Pending | Build 0076 active CSV and Build 0075 history |
| Browser validation | Pending | Desktop/mobile layout and accessibility checks |
| Live OCP 4.21 qualification | Pending | Kubernetes 1.34 manager target |
| OCP 4.22 manager runtime | Unsupported by this build | Requires controller-runtime v0.23.x / Kubernetes 0.35.x build |

The Makefile now pins the standalone `setup-envtest` tool to v0.24.0 and requests Kubernetes 1.34 assets. The manager dependencies remain controller-runtime v0.22.5 and Kubernetes v0.34.3.

The latest observed pre-Build 0076 PR run [46120703691](https://github.com/0xbogeyman/exit-operator/actions/runs/46120703691), preceding PR run [46120650503](https://github.com/0xbogeyman/exit-operator/actions/runs/46120650503) and push run [46120647250](https://github.com/0xbogeyman/exit-operator/actions/runs/46120647250) ended in `startup_failure`; all had empty jobs lists, so no workflow step ran. Runner startup remains unresolved.