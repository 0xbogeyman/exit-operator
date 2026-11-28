# Exit Operator Build 0081 — Test Status

Build 0081 adds keyboard-accessible Overview phase drill-down into the existing TransferSessions filter. It uses already-loaded records and does not change API access or RBAC.

| Check | Result | Evidence |
|---|---|---|
| Go repository tests without envtest assets | Passed | `Remove-Item Env:KUBEBUILDER_ASSETS -ErrorAction SilentlyContinue; go test -mod=mod ./...` |
| `go vet ./...` | Passed | `go vet ./...` |
| Windows manager binary build | Passed | `go build -o $TEMP/exit-operator-build-0081.exe ./cmd/exit-operator`; temporary binary removed |
| Dashboard JavaScript syntax and phase drill-down smoke | Passed | Node syntax check and mock-DOM drill-down smoke for filter selection, clearing search, page reset, focus, and zero API calls |
| Source and embedded dashboard consistency | Passed | SHA-256 equality of `ui/dashboard.html` and `pkg/dashboard/assets/dashboard.html` |
| Build/release/CSV metadata consistency | Passed | Build 0081, one active CSV replacing Build 0080, matching manager image tags, and retained Build 0080 history |
| GitHub Actions | Unverified | Build 0081 push run 46165607648 and pull-request run 46165612404 ended in `startup_failure` with zero jobs; no workflow step ran |
| Kubernetes 1.34 envtest clean teardown | Pending | Windows cleanup previously exited non-zero on unsupported upstream process signals |
| Container image, OLM validation, browser and live OCP 4.21 qualification | Pending | Not run for this change |

OCP 4.22.x is not a supported Build 0081 manager runtime. Its source/Virtualization alignment case in envtest does not qualify a Kubernetes 1.35 manager.
