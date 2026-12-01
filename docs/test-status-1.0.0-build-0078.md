# Exit Operator Build 0078 — Test Status

## Result

Build 0078 adds client-side sorting to the authenticated, read-only TransferSessions table. The checks below record local results; environment-backed, browser and cluster qualification remain separate gates.

| Validation | Result | Evidence |
|---|---|---|
| Repository Go tests | Passed | `go test -mod=mod ./...` exited 0 with `KUBEBUILDER_ASSETS` unset; envtest was not provisioned |
| Go vet | Passed | `go vet ./...` exited 0 |
| Manager binary | Passed | Windows amd64 `go build` exited 0; the temporary binary was removed and no image was built |
| Dashboard JavaScript syntax | Passed | Node `--check` accepted the inline scripts in the source UI and preview |
| Sorting/filter/pagination/export smoke | Passed | Five mock sessions exercised all sort modes, missing and invalid dates, combined search/phase filters, page reset, pagination and full ordered CSV export across pages |
| UI embed consistency | Passed | `ui/dashboard.html` and `pkg/dashboard/assets/dashboard.html` have identical SHA-256 hashes |
| Release metadata consistency | Passed | Build number 0078, one active CSV, `replaces: Build 0077`, matching image tags and retained Build 0077 history |
| Explicit Kubernetes envtest | Not rerun for this UI-only change | Previous run reached scenario teardown but exited non-zero because Windows does not support the upstream cleanup signals |
| `make verify` | Not run | GNU make and mingw32-make are unavailable on this host |
| Container image build | Not run | Docker and Podman are unavailable on this host |
| OLM bundle validation | Pending | `operator-sdk` is unavailable; static bundle consistency checks passed |
| Browser/accessibility validation | Pending | The in-app browser blocks local `file:` URLs; the preview remains available as a local HTML file. Keyboard/screen-reader and live API checks remain outstanding |
| Live OCP 4.21 qualification | Pending | Requires a qualified cluster |
| OCP 4.22 manager runtime | Unsupported by this build | Requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x build |

Before Build 0078, the Build 0077 head run [46147034187](https://github.com/0xbogeyman/exit-operator/actions/runs/46147034187) ended in `startup_failure` with zero jobs. Build 0078 PR runs [46151354290](https://github.com/0xbogeyman/exit-operator/actions/runs/46151354290) and [46151753833](https://github.com/0xbogeyman/exit-operator/actions/runs/46151753833) also ended with empty job lists; no workflow step ran. These are unexecuted CI checks, not test failures or passing results.
