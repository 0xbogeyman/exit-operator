# Exit Operator OLM bundle

The active bundle is Build 0081. It contains one active ClusterServiceVersion, the two owned CRDs, the dashboard Service and a list-only namespaced viewer Role. Historical CSVs are retained under `release/history/`. The Build 0081 CSV replaces Build 0080 in the stable upgrade chain.

Build 0081 uses controller-runtime v0.22.5 and Kubernetes 1.34 libraries. Its manager runtime target is OCP 4.21.x only. The CSV advertises OCP 4.21 as its maximum compatible minor; OCP 4.22 runtime support requires a separate v0.23.x / Kubernetes 0.35.x build.

The CSV exposes the manager dashboard on port 8082. The OLM bundle installs its internal Service and viewer Role but creates no RoleBinding. Administrators grant access to selected users. The dashboard uses each viewer's bearer token for namespaced read requests; provider execution and migration actions are not implemented.

The active CSV references `ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0081`. The image must be built, scanned and published before OLM installation. Build 0081 adds Overview phase drill-down while keeping the authenticated read-only API and Kubernetes permissions unchanged; Build 0080 Security Profiles search and CSV export remain available. Go verification, OLM validation, image signing, registry publication, catalog validation and live platform tests remain release gates.
