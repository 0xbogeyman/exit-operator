# Exit Operator — OpenShift Virtualization Compatibility Evidence (Build 0069)

**Evidence date:** 26 November 2026  
**Product release:** 1.0.0  
**Build:** 0069  
**API group:** `tools.kerketta.org`

## Red Hat platform support statement

Red Hat's OpenShift Virtualization 4.21 documentation states that OpenShift Virtualization 4.21 is supported on OpenShift Container Platform 4.21 clusters. The same 4.22 documentation states that OpenShift Virtualization 4.22 is supported on OCP 4.22 clusters. The 4.22 update guidance explicitly states that each OpenShift Virtualization minor is supported only with the corresponding OCP minor.

As of the evidence date, the documentation lists:

- OpenShift Virtualization 4.21 latest stable: **4.21.24**
- OpenShift Virtualization 4.22 latest stable: **4.22.9**

Official references:

1. [Red Hat OpenShift Container Platform 4.21 — Supported cluster versions for OpenShift Virtualization](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/virtualization/about#virt-about-supported-cluster-versions)
2. [Red Hat OpenShift Container Platform 4.22 — Supported cluster versions for OpenShift Virtualization](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/virtualization/about#virt-about-supported-cluster-versions)
3. [Red Hat OpenShift Container Platform 4.22 — Updating OpenShift Virtualization](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/observability/virtualization/support)
4. [Red Hat OpenShift Operator Life Cycles](https://access.redhat.com/support/policy/updates/openshift_operators)

## Compatibility matrix

| OCP source | OpenShift Virtualization version | Red Hat minor alignment | Exit Operator Build 0069 gate |
|---|---|---|---|
| 4.21.x | 4.21.x | Supported matching minor | Passes when both versions are valid numeric versions |
| 4.22.x | 4.22.x | Supported matching minor | Passes when both versions are valid numeric versions |
| 4.21.x | 4.22.x | Unsupported cross-minor pairing | Rejected |
| 4.22.x | 4.21.x | Unsupported cross-minor pairing | Rejected |
| 5.x.x | Matching 5.x.x | Parser contract only; verify current product lifecycle/docs | Not platform-qualified by this evidence |

The software gate compares **major.minor**, not patch. This allows the OCP and OpenShift Virtualization z-streams to differ while preventing a cross-minor combination. It does not certify that every z-stream pair is entitled or supported; use the current Red Hat update channel and product documentation for patch-level decisions.

## Build 0069 implementation

When a TransferSession includes virtual machines:

- Set `containsVirtualMachines: true`.
- Set `sourceVersion` to the source OCP version.
- Set `sourceVirtualizationVersion` to the installed OpenShift Virtualization Operator/CSV version.
- Preflight blocks the session if the virtualization version is missing, malformed or on a different major.minor line.
- Activation rechecks the same alignment contract.

For container-only sessions, `containsVirtualMachines` may remain false and the virtualization version is not required.

## Evidence boundary

**Implemented and covered by repository tests:**

- Numeric version parsing for OCP 4.x.x and 5.x.x.
- Matching major.minor alignment for OCP/OpenShift Virtualization 4.21.x and 4.22.x.
- Rejection of 4.21/4.22 cross-minor combinations.
- Blocking a VM session when the virtualization version is missing or malformed.

**Not established by this build:**

- Live discovery of the installed OpenShift Virtualization CSV, HCO or KubeVirt component version.
- OCP/Kubernetes API compatibility beyond version-string and minor-alignment checks.
- Storage, network, CPU model, live migration or guest OS compatibility.
- Exit Operator deployment/integration tests on real OCP 4.21 or 4.22 clusters.
- VMware or any other destination provider migration E2E.

Do not describe Build 0069 as a certified migration compatibility release. It implements the correct documented minor-alignment guard and unit-level coverage; cluster qualification remains an open release gate.
