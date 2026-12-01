# Exit Operator Build 0080 — Test Status

Build 0080 adds CSV export for the currently matching Security Profiles. It exports only displayed fields, quotes cells, neutralizes formula-like prefixes, and does not change API access or RBAC.

| Check | Result | Evidence |
|---|---|---|
| Go repository tests without envtest assets | Passed | `Remove-Item Env:KUBEBUILDER_ASSETS -ErrorAction SilentlyContinue; go test -mod=mod ./...` |
| `go vet ./...` | Passed | `go vet ./...` |
| Windows manager binary build | Passed | `go build -o $TEMP/exit-operator-build-0080.exe ./cmd/exit-operator`; temporary binary removed |
| Dashboard JavaScript syntax and Security Profiles export smoke | Passed | Node syntax check and mock-DOM smoke for filtered results, quoting, formula neutralization, no matches, disconnect clearing, and zero API calls |
| Source and embedded dashboard consistency | Passed | SHA-256 equality of `ui/dashboard.html` and `pkg/dashboard/assets/dashboard.html` |
| Build/release/CSV metadata consistency | Passed | Build 0080, one active CSV replacing Build 0079, matching manager image tags, and retained Build 0079 history |
| GitHub Actions | Unverified | Build 0080 PR run [46160601428](https://github.com/0xbogeyman/exit-operator/actions/runs/46160601428) ended in `startup_failure` with zero jobs; no workflow step ran |
| Kubernetes 1.34 envtest clean teardown | Pending | Windows cleanup previously exited non-zero on unsupported upstream process signals |
| Container image, OLM validation, browser and live OCP 4.21 qualification | Pending | Not run for this change |

OCP 4.22.x is not a supported Build 0080 manager runtime. Its source/Virtualization alignment case in envtest does not qualify a Kubernetes 1.35 manager.
