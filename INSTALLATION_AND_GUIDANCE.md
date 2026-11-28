# Exit Operator — Installation and Guidance

**Release:** v1.0.0-build-0076  
**API group:** `tools.kerketta.org`  
**Runtime namespace:** `exit-operator-system`  
**License:** GNU GPLv3

## 1. Scope and deployment boundary

Build 0076 carries forward the Build 0071 controller-runtime manager and Build 0073 Kubernetes 1.34 envtest suite, and adds the authenticated read-only dashboard, viewer RBAC, and OLM Service packaging. The manager validates source/version contracts, OpenShift Virtualization minor alignment, destination catalog identifiers and SecurityProfile policy, then writes status conditions.

Build 0076 adds a responsive cluster overview with session phase summaries, recent-session details, searchable and filterable TransferSessions, filtered CSV export and safe token clearing on disconnect.

A successful preflight is reported as `status.phase: PreflightPassed`. It does **not** mean a migration is ready or has started. `ExecutionReady` and `ActivationReady` remain false because provider clients, disk transfer, destination provisioning, readiness and activation are not implemented.

## 2. Prerequisites

- OpenShift Container Platform 4.21.x for the Build 0076 manager runtime.
- Cluster-admin access for initial CRD and namespace preparation.
- `oc`, `kubectl`, Podman or Docker, and Git.
- Registry access to publish and pull the manager image.
- Go 1.27.4 for local `make verify`; the module declares a Go 1.24 minimum.
- A tested backup and recovery plan before any future migration work.

### Run the Kubernetes 1.34 envtest suite

Build 0073 adds an integration test using the upstream Kubernetes 1.34 API server and etcd binaries. Run it with:

```bash
make test
make verify
```

`make test` installs `setup-envtest` v0.24.0 and provisions Kubernetes 1.34 assets. The test exercises canonical CRDs, the status subresource, aligned OCP 4.21.x and 4.22.x VM preflight plus cross-minor rejection in both directions, and SecurityProfile watch requeue. It is not live OpenShift qualification. See [Build 0073 envtest notes](docs/envtest-1.0.0-build-0073.md).

The parser accepts numeric OCP `4.x.x` and `5.x.x` strings. Build 0069 has targeted source/OpenShift Virtualization major.minor alignment unit-test evidence for 4.21.x and 4.22.x. That does not make the Build 0073 manager runtime compatible with both streams.

## 3. Runtime compatibility boundary

Build 0076 pins controller-runtime v0.22.5 and Kubernetes API/client libraries v0.34.3. The controller-runtime project tests each minor against a specific client-go/Kubernetes minor and warns that other minors are neither supported nor tested.

- **OCP 4.21.x:** Kubernetes 1.34; this is the Build 0076 manager runtime target. Manager E2E is still pending.
- **OCP 4.22.x:** Kubernetes 1.35; Build 0076 is not a supported manager runtime. A separate controller-runtime v0.23.x / Kubernetes 0.35.x build is planned.
- **OCP 4.16.x–4.20.x and 5.x.x:** parser acceptance only; no manager runtime qualification.

The manager performs a Kubernetes server-version check and exits unless the cluster reports Kubernetes 1.34. The CSV advertises OCP 4.21 as its maximum compatible minor through `olm.maxOpenShiftVersion`. This property is an OLM cluster-upgrade guard; it is not a substitute for verifying the target cluster before installation.

Official references:
- [OCP 4.21 release notes — Kubernetes 1.34](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/release_notes/ocp-4-21-release-notes)
- [OCP 4.22 release notes — Kubernetes 1.35](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/release_notes/ocp-4-22-release-notes)
- [controller-runtime version compatibility](https://github.com/kubernetes-sigs/controller-runtime#compatibility)
- [Red Hat OLM maximum OpenShift version property](https://docs.redhat.com/en/documentation/openshift_container_platform/4.19/html/extensions/olm-v1)

## 4. Verify OCP and OpenShift Virtualization versions

Run these read-only commands on the source cluster:

```bash
oc get clusterversion version -o jsonpath='{.status.desired.version}{"\n"}'
oc get csv -n openshift-cnv -o custom-columns=NAME:.metadata.name,VERSION:.spec.version,PHASE:.status.phase
oc get hyperconverged -n openshift-cnv
oc get kubevirt -n openshift-cnv
```

For VM workloads, the implemented preflight requires the OpenShift Virtualization major.minor line to match the OCP major.minor line:

- OCP 4.21.x with OpenShift Virtualization 4.21.x.
- OCP 4.22.x with OpenShift Virtualization 4.22.x.
- Cross-minor pairs such as 4.21/4.22 are blocked.

The gate compares major.minor only. It does not validate KubeVirt component health, HCO conditions, storage/network prerequisites, patch-level eligibility or migration behavior. See [Build 0069 compatibility evidence](docs/compatibility-1.0.0-build-0069.md).

## 5. Build and publish the manager image

```bash
git clone https://github.com/0xbogeyman/exit-operator.git
cd exit-operator
podman build -t ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0076 .
podman login ghcr.io
podman push ghcr.io/0xbogeyman/exit-operator:v1.0.0-build-0076
```

Use credentials with permission to publish to the target GHCR package. The Build 0076 image is not considered published or available merely because the Dockerfile and OLM metadata reference its tag. Verify the image exists and that the cluster can pull it before deployment.

## 6. Install CRDs, RBAC and manager

```bash
oc new-project exit-operator-system
oc apply -f config/crd/bases/
oc apply -f config/rbac/
oc apply -f config/manager/manager.yaml
oc apply -f config/dashboard/service.yaml
oc apply -f config/dashboard/viewer-role.yaml
oc rollout status deployment/exit-operator-controller-manager -n exit-operator-system
```

The CRDs preserve API group `tools.kerketta.org`. The Role grants read-only access to TransferSessions and SecurityProfiles, update access only to the TransferSession status subresource, and Lease permissions for leader election. The manager cache is restricted to `exit-operator-system`, matching this namespaced RBAC model.

The base NetworkPolicy allows metrics ingress from `openshift-monitoring` and egress to the OpenShift API server and DNS namespaces. On non-OpenShift Kubernetes distributions, adjust the namespace selectors to the actual control-plane and DNS namespaces before applying the policy.

## 7. Create a SecurityProfile

The sample is scoped to the runtime namespace and explicitly allowlists that namespace:

```bash
oc apply -f config/samples/securityprofile-v1.0.0-build-0061.yaml
oc get securityprofiles -n exit-operator-system
```

The referenced SecurityProfile must exist in the TransferSession namespace, must declare at least one allowed namespace, and must include the TransferSession namespace in that allowlist. The existing security preflight also requires the dedicated Exit Operator service account, provider Secret references, restricted Pod Security, default-deny network policy, credential redaction and audit controls.

Build 0076 validates the Secret reference declarations but does not read provider Secrets or validate destination credentials.

## 8. Create and inspect a TransferSession

For a Proxmox pathway sample:

```bash
oc apply -f config/samples/transfersession-v1.0.0-build-0070-proxmox.yaml
oc get transfersessions -n exit-operator-system
oc get transfersession <name> -n exit-operator-system -o yaml
oc logs deployment/exit-operator-controller-manager -n exit-operator-system
```

For a VM session, include both version fields:

```yaml
spec:
  sourceVersion: "4.21.24"
  containsVirtualMachines: true
  sourceVirtualizationVersion: "4.21.24"
```

Use matching 4.22.x values for source/Virtualization alignment tests, but do not run the Build 0076 manager on an OCP 4.22 cluster. Container-only sessions may omit `sourceVirtualizationVersion` and set `containsVirtualMachines: false`.

## 9. Interpret reconciled status

| Status | Meaning |
|---|---|
| `phase: Blocked` | A source, version, destination or SecurityProfile gate failed |
| `phase: PreflightPassed` | Implemented preflight checks passed; no migration has started |
| `PreflightReady=True` | Source, destination catalog and SecurityProfile checks passed |
| `ExecutionReady=False` | Provider adapter and transfer execution are pending |
| `ActivationReady=False` | Destination readiness and explicit activation are pending |

Setting `spec.approved: true` does not bypass the execution or activation gates. The controller does not transfer data, create VMs, power on workloads, fence sources or retire workloads.

## 10. Destination pathways

The API/catalog currently defines Proxmox VE, VMware vSphere/vCenter, KVM/libvirt, OpenStack, Hyper-V, Nutanix AHV, AWS, Azure and Google Cloud. The shared multi-disk adapter interface is defined, but no provider adapter or live migration E2E is included in Build 0076.

See [Destination Provider Pathways](docs/provider-pathways-1.0.0-build-0070.md). Proxmox VE is the first planned adapter.

## 11. Operational safety

Before any future migration implementation is enabled: inventory workloads, validate storage and network mapping, complete compatibility and security preflight, fence the source, transfer and verify data, validate destination boot, require explicit activation approval, and preserve rollback until source retirement is separately approved.

Never store provider passwords, tokens or private keys in Git, CRDs or ConfigMaps. Use Kubernetes Secrets and enforce TLS certificate verification in future provider adapters.

## 12. Uninstall considerations

Export required custom resources before deleting CRDs. Removing a CRD also removes its custom resources. Stop the manager deployment before removing the CRDs and namespace.


## Build 0073 test evidence

The cited Actions runs ended before any job started. Build 0076 local envtest assertions reached teardown after the watch-type fix; the test command exited non-zero because upstream process cleanup signals are unsupported on this Windows host. The confirmed manual runs [45885046914](https://github.com/0xbogeyman/exit-operator/actions/runs/45885046914) and [45884932478](https://github.com/0xbogeyman/exit-operator/actions/runs/45884932478), plus subsequent push runs [46016351503](https://github.com/0xbogeyman/exit-operator/actions/runs/46016351503), [46016451151](https://github.com/0xbogeyman/exit-operator/actions/runs/46016451151), [46016549230](https://github.com/0xbogeyman/exit-operator/actions/runs/46016549230) and [46027836373](https://github.com/0xbogeyman/exit-operator/actions/runs/46027836373), plus latest push run [46120647250](https://github.com/0xbogeyman/exit-operator/actions/runs/46120647250) and PR run [46120703691](https://github.com/0xbogeyman/exit-operator/actions/runs/46120703691), all ended in `startup_failure` with zero jobs; no workflow step executed. Those Actions runs have no job records, so they contain no test results. Do not treat source coverage or Kubernetes 1.34 dependency alignment as CI success. Live OCP 4.21.x / OpenShift Virtualization 4.21.x validation remains pending; Build 0073 is not compatible with the OCP 4.22.x Kubernetes 1.35 manager runtime.


## Dashboard (work in progress)

The manager serves the dashboard and read-only API on port 8082. The base NetworkPolicy denies pod ingress to that port, and no public Route is created.

For development, connect with a Kubernetes-authorized local tunnel:

    kubectl -n exit-operator-system port-forward service/exit-operator-dashboard 8082:8082

Open http://localhost:8082/, then run oc whoami --show-token and paste the token into the dashboard. The page holds it in memory only. API calls use the viewer token against the Kubernetes API, and the viewer's own RBAC controls TransferSession and SecurityProfile access in the operator namespace. The viewer needs list permission for both resources.

For a manual install, the commands above create a namespaced viewer Role with list-only access to TransferSessions and SecurityProfiles. Bind only intended users; for example, on OpenShift:

```bash
oc adm policy add-role-to-user exit-operator-dashboard-viewer "$(oc whoami)" -n exit-operator-system
```

The OLM bundle installs the dashboard Service and viewer Role, but no RoleBinding, so access is never granted to all authenticated users by default. The current Service uses HTTP for local port-forward access. Do not expose it through a Route or other network path until TLS-backed OpenShift Console proxy integration is implemented. The dashboard has no migration mutation endpoints and does not show VM-level transfer progress.
