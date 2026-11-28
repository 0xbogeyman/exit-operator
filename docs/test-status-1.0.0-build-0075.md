# Exit Operator Build 0075 — Test Status

## Current result

Build 0075 dashboard UI changes are proposed in draft PR #2. Browser interaction, CSV download behavior, repository verification, container build, OLM validation and live OCP qualification are pending.

| Validation | Status | Scope |
|---|---|---|
| Dashboard plan search and phase filter | Implemented, not browser-tested | Client-side filtering of loaded TransferSessions |
| Filtered CSV export | Implemented, not browser-tested | CSV quoting and formula-prefix neutralization |
| Disconnect data clearing | Implemented, not browser-tested | Clears token, counters and rendered resource rows |
| Dashboard API test fixtures | Updated to list custom resources through unstructured objects; rerun pending | fake Kubernetes client setup |
| Dashboard source/embedded asset match | Updated together; automated check pending | ui/dashboard.html and embedded asset |
| Go unit tests and envtest | Pending | make test; prior Actions jobs never started |
| make verify | Pending | Tests, vet, build and manifest checks |
| Manager image build | Pending | Build 0075 image tag |
| OLM validation | Pending | Active Build 0075 CSV and retained Build 0074 history |
| OCP 4.21.x installation/runtime | Pending | Kubernetes 1.34 manager target |
| OCP 4.22.x manager runtime | Not supported by this build | Requires controller-runtime v0.23.x / Kubernetes 0.35.x |

The CI workflow targets the self-hosted runner. Before this change, the latest PR run on parent revision 67a0e8bcd131fb8551cb026066ad855edbcf60b6, 46113965437, ended in startup_failure; the jobs list was empty and no workflow step ran. No Build 0075 result is claimed here.
