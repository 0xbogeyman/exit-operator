# Exit Operator Build 0075 — Test Status

## Current result

Build 0075 dashboard UI changes are proposed in draft PR #2. Browser interaction, CSV download behavior, repository verification, container build, OLM validation and live OCP qualification are pending.

| Validation | Status | Scope |
|---|---|---|
| Dashboard plan search and phase filter | Passed in local mock-DOM smoke; browser pending | Client-side filtering of loaded TransferSessions |
| Filtered CSV export | Passed in local mock-DOM smoke | CSV quoting and formula-prefix neutralization |
| Disconnect data clearing | Passed in local mock-DOM smoke | Clears token, counters and rendered resource rows |
| Dashboard API test fixtures | Updated to list custom resources through unstructured objects; rerun pending | fake Kubernetes client setup |
| Dashboard source/embedded asset match | Passed locally | Node syntax check and exact source/embedded comparison |
| Dashboard and release Go package tests | Passed in focused local snapshot | go test ./pkg/dashboard ./pkg/release -count=1 |
| Full Go unit tests and envtest | Pending | make test; Actions jobs did not start |
| make verify | Pending | Tests, vet, build and manifest checks |
| Manager image build | Pending | Build 0075 image tag |
| OLM validation | Pending | Active Build 0075 CSV and retained Build 0074 history |
| OCP 4.21.x installation/runtime | Pending | Kubernetes 1.34 manager target |
| OCP 4.22.x manager runtime | Not supported by this build | Requires controller-runtime v0.23.x / Kubernetes 0.35.x |

The CI workflow targets the self-hosted runner. On UI commit 8327eefc1d95e779ddfe93cc7d77f4ff037a8b22, PR run 46120462517 ended in startup_failure; the jobs list was empty and no workflow step ran. This does not change the focused local package/UI results above. Full repository verification and browser validation remain pending.
