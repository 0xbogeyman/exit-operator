# Changelog

## v1.0.0-build-0081 — Overview phase drill-down

- Made each Overview phase count a keyboard-accessible control that opens the TransferSessions table with the selected phase filter.
- Cleared text search on drill-down and moved focus to the phase selector so the complete phase result set is visible and the active filter is announced by the control.
- Used already-loaded session data; no API calls, Kubernetes permissions, or mutation behavior changed.
- Added Build 0081 dashboard, release manifest, test status, and validation checklist documentation.

## v1.0.0-build-0080 — Security Profiles CSV export

- Added CSV export for all Security Profiles matching the current browser-side search.
- Quoted CSV cells and neutralized formula-like prefixes; exports only fields already displayed by the existing read-only dashboard.
- Kept export disabled while disconnected or with no matches. API access, Kubernetes permissions, runtime compatibility and migration behavior are unchanged.
- Added Build 0080 dashboard, release manifest, test status and validation checklist documentation.

## v1.0.0-build-0079 — Security Profiles search

- Added case-insensitive browser-side search by profile name, namespace, allowed namespace, and policy requirement state.
- Added an accessible live result summary and a no-match empty state; disconnect clears the search and loaded profile data.
- Kept the authenticated read-only API, Kubernetes permissions, OCP 4.21.x / Kubernetes 1.34 runtime boundary, and migration execution scope unchanged.
- Added Build 0079 dashboard, release manifest, test status, and validation checklist documentation.
- Local test outcomes and release gates are recorded in `docs/test-status-1.0.0-build-0079.md`.

## v1.0.0-build-0078 — TransferSession sorting

- Added newest, oldest, name and phase sort modes to the TransferSessions table.
- Applied sorting with the active search and phase filters, reset to page one when the sort changes, and kept CSV export in the selected order across all matching pages.
- Kept sorting in the browser over records already returned by the authenticated, read-only API; viewer RBAC and the OCP 4.21.x / Kubernetes 1.34 runtime boundary are unchanged.
- Added Build 0078 dashboard, release manifest and validation checklist documentation.
- Verification results are recorded in `docs/test-status-1.0.0-build-0078.md`; live cluster qualification and a successful Actions job remain pending.

## v1.0.0-build-0077 — TransferSession pagination

- Added page controls for 25, 50 or 100 TransferSessions while keeping search and phase filters over the complete loaded result set.
- Filter changes return to page one; CSV export includes all matching records across pages.
- Kept the viewer bearer-token access boundary, read-only API behavior and OCP 4.21.x / Kubernetes 1.34 manager scope unchanged.
- Added Build 0077 dashboard, release manifest and validation checklist documentation.
- Passed locally: repository Go tests with envtest unprovisioned, go vet, Windows binary build, JavaScript syntax, embed consistency and pagination interaction smoke. Explicit envtest cleanup, make verify, image build, OLM/browser validation and live cluster qualification remain pending.
## v1.0.0-build-0076 — Dashboard operations workspace

- Reworked the dashboard into a responsive cluster workspace with phase distribution, recent sessions and read-only TransferSession details.
- Added destination-version data to the namespaced read API and included it in search, details and CSV export.
- Kept refreshes read-only, moved the bearer token out of the input after connect, and guarded against stale results after disconnect.
- Fixed custom-resource watch decoding by registering the unstructured Kubernetes types used by watch events.
- Pinned standalone setup-envtest tooling to v0.24.0; the manager runtime remains controller-runtime v0.22.5 / Kubernetes 1.34.
- Focused dashboard, release and controller tests passed without envtest assets; JavaScript syntax, asset sync and mock-DOM interactions passed. Explicit envtest reached teardown, then exited non-zero because the upstream process cleanup signals are unsupported on Windows.
- The latest observed pre-Build 0076 PR run [46120703691](https://github.com/0xbogeyman/exit-operator/actions/runs/46120703691) ended in `startup_failure` with zero jobs; no workflow steps ran.

## v1.0.0-build-0075 — TransferSession dashboard workspace

- Added client-side search across TransferSession names, namespaces, providers, versions, phases and conditions.
- Added a phase filter and CSV export for the currently visible rows; CSV values are quoted and spreadsheet formula prefixes are neutralized.
- Disconnect now clears the bearer token and displayed cluster data together.
- Corrected dashboard API fake-client fixtures and kept API operations read-only under the OCP 4.21.x runtime boundary.
- Updated the active CSV, manager image tag, release manifest, installation guidance and dashboard documentation to Build 0075.
- Focused Go package tests and UI smoke checks passed locally; full verification remains pending. PR run 46120462517 failed at startup with zero jobs, so no CI step ran.

## v1.0.0-build-0074 — Authenticated dashboard foundation

- Added manager-served Overview, Migration Plans, Providers and Security Profiles views with a live read-only JSON API.
- Dashboard Kubernetes API calls use the viewer's bearer token and are limited to the operator namespace, so Kubernetes RBAC applies per user.
- Added ephemeral browser token handling, the dashboard Service, embedded UI and port-forward guidance.
- Added the dashboard Service and a list-only viewer Role to the OLM bundle; administrators bind access to specific users.
- Removed dashboard ingress from the base NetworkPolicy; the dashboard has no public Route or mutation endpoints.
- Fixed a literal escaped newline that prevented dashboard JavaScript from parsing; added source/embedded asset regression coverage.
- Corrected the Build 0074 OLM upgrade edge to replace Build 0073 and added manifest checks against self-replacement.
- Restored the configured self-hosted runner target; runner availability and assignment remain unresolved.
- Providers remain pathway-only, Mappings are unavailable, and VM execution/progress/cutover/rollback remain unimplemented.

## v1.0.0-build-0073 — Expanded OpenShift Virtualization envtest coverage

- Added aligned OCP 4.22.x / OpenShift Virtualization 4.22.x preflight coverage to the Kubernetes 1.34 envtest suite.
- Added reverse cross-minor rejection coverage for OCP 4.22.x / Virtualization 4.21.x.
- Asserted successful 4.22 preflight does not enable execution or activation.
- Added manual workflow_dispatch support and synchronized active Build 0073 release, CI, OLM, image and documentation metadata.
- Test cases are committed but execution is temporarily deferred; Runs 45885046914 and 45884932478, followed by push runs 46016351503, 46016451151, 46016549230 and 46027836373 and 46047536223, all ended in `startup_failure` with zero jobs.
- The 4.22 envtest case is a source-pair contract test, not OCP 4.22 manager-runtime evidence. The manager remains restricted to OCP 4.21.x / Kubernetes 1.34.

## v1.0.0-build-0072 — Kubernetes 1.34 envtest integration coverage

- Added an envtest integration test using the real Kubernetes API server and etcd with canonical Exit Operator CRDs.
- Exercised aligned OCP/OpenShift Virtualization preflight, cross-minor rejection, status-subresource writes and SecurityProfile watch requeue.
- Pinned controller-runtime v0.22.5 setup-envtest tooling and Kubernetes 1.34 assets in the Makefile test workflow.
- Wired envtest into CI through `make verify`; added a generated README preview and synchronized Build 0072 release and OLM metadata.
- Tests are added but not yet executed because the latest observed Actions runs ended in startup_failure before jobs started.
- No runtime dependency or platform target changed: Build 0072 remains OCP 4.21.x / Kubernetes 1.34 only; OCP 4.22.x requires the separate v0.23.x / Kubernetes 0.35.x runtime line.

## v1.0.0-build-0071 — Controller-runtime reconciliation foundation

- Replaced the contract-only executable with a controller-runtime manager and namespaced Lease-based leader election.
- Added TransferSession reconciliation for source/version, OpenShift Virtualization alignment, destination catalog and SecurityProfile preflight.
- Added SecurityProfile watches, namespace-scoped cache and explicit status conditions; successful preflight does not start a migration.
- Added status subresource schema, health/readiness probes, manager Deployment, Dockerfile and least-privilege RBAC.
- Added a Kubernetes 1.34 startup guard for the OCP 4.21.x runtime target; OCP 4.22.x requires a separate controller-runtime v0.23.x build.
- Corrected OLM bundle manifest/metadata relative paths and synchronized bundled CRD copies with the canonical CRD bases.
- Kept provider execution, destination readiness, activation, rollback and live cluster qualification explicitly pending.

All notable **Exit Operator** changes are documented here. The API group remains `tools.kerketta.org`; the project is licensed under GNU GPLv3.

## v1.0.0-build-0070 — Proxmox VE and multi-platform provider pathways

- Added `proxmox` as a TransferSession destination in the CRD enum.
- Added a Proxmox VE TransferSession sample.
- Added a provider pathway catalog and shared adapter lifecycle interface for Proxmox, VMware vSphere, KVM/libvirt, OpenStack, Hyper-V, Nutanix AHV, AWS, Azure and Google Cloud.
- Expanded the deterministic destination acceptance matrix to include Proxmox and VMware.
- Documented per-provider control planes, disk/image import workflows, lifecycle stages, safety requirements and implementation order.
- Clarified that provider pathway metadata and API identifiers are not completed adapters or live migration support.


## v1.0.0-build-0069 — OpenShift Virtualization compatibility gate

- Added a VM-specific preflight field pair: `containsVirtualMachines` and `sourceVirtualizationVersion`.
- Enforced matching OCP/OpenShift Virtualization major.minor lines before a VM TransferSession can pass preflight or activation.
- Added unit tests for aligned OCP/OpenShift Virtualization 4.21.x and 4.22.x pairs, differing z-stream values, missing versions and cross-minor rejection.
- Corrected the TransferSession CRD pattern to accept the same numeric 4.x.x and 5.x.x source-version contract as the Go parser.
- Added separate OCP 4.21 and 4.22 VMware samples, official compatibility evidence and a README compatibility preview.
- Clarified that these are repository-level tests and alignment checks, not cluster integration or migration E2E certification.

## v1.0.0-build-0068 — OpenShift 4.x.x and 5.x.x source version contract

- Expanded source version validation to accept any numeric `4.minor.patch` and `5.minor.patch` version.
- Added representative lower/upper minor and patch tests and malformed/unsupported-major rejection tests.
- Updated README, installation guidance, roadmap, About page, CI and release metadata.
- Clarified that parser acceptance does not certify all OCP/OpenShift Virtualization/KubeVirt combinations or live migration.

## v1.0.0-build-0067 — VMware vSphere destination contract

- Added `vmware-vsphere` as an explicit destination in the release contract and TransferSession CRD enum.
- Added a VMware TransferSession sample and documented vCenter as the management endpoint for vSphere.
- VMware provider execution, VMDK transfer/conversion, vCenter integration, VM registration, boot and rollback remain unverified E2E work.

## v1.0.0-build-0066 — Exit Operator identity and source compatibility

- Standardized project-facing identity, module, executable, namespace, service account, OperatorHub package and image references.
- Added strict OpenShift source-version validation.
- Added documentation, previews, OLM metadata and CI contract.

## v1.0.0-build-0065 — OperatorHub and release hardening

- Added release-manifest validation, OLM bundle assets and release-hardening documentation.

## v1.0.0-build-0064 — Upgrade and rollback contracts

- Added sequential upgrade validation, checkpoints and rollback eligibility guardrails.

## v1.0.0-build-0063 — Multi-platform migration acceptance matrix

- Added deterministic acceptance planning for KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure and GCP.

## v1.0.0-build-0062 — Observability

- Added provider-neutral Prometheus metric registry, metrics Service and optional ServiceMonitor.

## v1.0.0-build-0061 — Security and RBAC contracts

- Added SecurityProfile, least-privilege RBAC checks, Secret-reference boundaries, restricted Pod Security and default-deny network policy expectations.
