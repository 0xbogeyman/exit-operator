# Exit Operator Build 0077 — Test Status

## Result

Build 0077 adds client-side pagination to the read-only TransferSessions view. Go checks and the pagination interaction smoke passed locally. The full environment-backed controller test remains a separate qualification item.

| Validation | Result | Evidence |
|---|---|---|
| Repository Go tests | Passed; envtest not provisioned | go test -mod=mod ./... exited 0 with KUBEBUILDER_ASSETS unset |
| Go vet | Passed | go vet ./... |
| Manager binary | Passed | Windows amd64 build with Go 1.27.4; no image was built |
| Dashboard JavaScript syntax | Passed | Extracted inline script accepted by node --check |
| Pagination interaction smoke | Passed | 61 mock sessions; 25/50/100 page sizes, page boundaries, search and phase reset, cross-page filtered CSV, bearer-token headers and disconnect clear |
| UI embed consistency | Passed | ui/dashboard.html and pkg/dashboard/assets/dashboard.html have identical SHA-256 hashes |
| Release metadata consistency | Passed | Build number 0077, one active CSV, replaces Build 0076, Build 0075/0076 retained in release history |
| Explicit Kubernetes envtest | Not rerun for this UI-only change | The previous Build 0076 run reached scenario teardown but exited non-zero when Windows did not support upstream process cleanup signals |
| make verify | Pending | GNU make is unavailable on this Windows host |
| Container image build | Pending | Docker is unavailable on this host |
| OLM bundle validation | Pending | Static active-CSV chain checks passed; operator-sdk validation remains outstanding |
| Browser/accessibility validation | Pending | No browser run was performed |
| Live OCP 4.21 qualification | Pending | Requires a qualified cluster |
| OCP 4.22 manager runtime | Unsupported by this build | Requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x build |

The latest pre-Build 0077 runs on the Build 0076 head were 46143625617, 46143537224, 46143513589 and 46143509819. They ended in startup_failure with zero jobs, so no workflow step ran. These runs are unexecuted CI checks, not test failures or passing results.