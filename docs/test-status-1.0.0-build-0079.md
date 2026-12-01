# Exit Operator Build 0079 — Test Status

Build 0079 adds browser-side search to the authenticated, read-only Security Profiles table. Search covers profile name, namespace, allowed namespaces, and policy requirement labels. It uses loaded data and does not change API access or RBAC.

| Check | Result | Evidence |
|---|---|---|
| Go repository tests without envtest assets | Passed | `Remove-Item Env:KUBEBUILDER_ASSETS -ErrorAction SilentlyContinue; go test -mod=mod ./...` |
| `go vet ./...` | Passed | `go vet ./...` |
| Windows manager binary build | Passed | `go build -o $TEMP/exit-operator-build-0079.exe ./cmd/exit-operator`; temporary binary removed |
| Dashboard JavaScript syntax and Security Profiles interaction smoke | Passed | Node syntax checks and mock-DOM search smoke for profile, namespace, policy, no-match, and disconnect behavior |
| Source and embedded dashboard consistency | Passed | SHA-256 equality of `ui/dashboard.html` and `pkg/dashboard/assets/dashboard.html` |
| Build/release/CSV metadata consistency | Passed | Build 0079, one active CSV replacing Build 0078, matching manager image tags, and retained Build 0078 history |
| GitHub Actions | Unverified | Build 0079 PR runs [46155447048](https://github.com/0xbogeyman/exit-operator/actions/runs/46155447048) and [46155440842](https://github.com/0xbogeyman/exit-operator/actions/runs/46155440842) ended in `startup_failure` with zero jobs; no workflow step ran |
| Kubernetes 1.34 envtest clean teardown | Pending | Windows cleanup previously exited non-zero on unsupported upstream process signals |
| Container image, OLM validation, browser and live OCP 4.21 qualification | Pending | Not run for this change |

OCP 4.22.x is not a supported Build 0079 manager runtime. Its source/Virtualization alignment case in envtest does not qualify a Kubernetes 1.35 manager.
