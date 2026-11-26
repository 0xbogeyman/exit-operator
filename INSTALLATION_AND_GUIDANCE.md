# Exit Operator — Installation and Guidance

**Release:** v1.0.0-build-0066  
**API group:** `tools.kerketta.org`  
**Runtime namespace:** `exit-operator-system`  
**License:** GNU GPLv3

## 1. Scope and deployment status

This guide covers repository-level installation assets and validation. The current repository includes API types, CRDs, RBAC/policy manifests, samples, Go contract packages and OLM bundle metadata. A successful local build does not establish that a complete controller deployment, provider adapter or production migration path is operational.

## 2. Prerequisites

- OpenShift Container Platform 4.21.x or 4.22.x as the intended source platform.
- Cluster-admin access for initial CRD and namespace preparation.
- `oc`, `kubectl`, Go 1.22+, and Git.
- Provider endpoints, credentials and network routes configured separately for the selected destination.
- A tested backup and recovery plan before any production migration.

OpenShift Virtualization/KubeVirt integration must be validated against the exact OCP and OpenShift Virtualization versions installed in the target cluster. This build has unit-level source-version contract coverage only; it does not claim live cluster compatibility.

## 3. Validate the source checkout

```bash
git clone https://github.com/0xbogeyman/exit-operator.git
cd exit-operator
git checkout main
make verify
```

Expected local checks: Go unit tests, static vetting and executable build. If any command fails, stop and resolve it before applying manifests.

## 4. Prepare the namespace and API

```bash
oc new-project exit-operator-system
oc apply -f config/crd/bases/
oc get crd | grep tools.kerketta.org
```

The API group `tools.kerketta.org` is intentionally preserved. Do not rename it as part of the product branding update: it is an API compatibility boundary.

## 5. Apply identity and policy manifests

```bash
oc apply -f config/rbac/serviceaccount.yaml
oc apply -f config/rbac/role.yaml
oc apply -f config/rbac/rolebinding.yaml
oc apply -f config/rbac/networkpolicy.yaml
```

Review the rendered namespace and service-account names before applying. Confirm that required egress is explicitly allowed for the API server, provider endpoints, storage endpoints and telemetry destination. A default-deny policy without required allow rules can prevent operation.

## 6. Configure provider credentials

Create provider credentials as namespace-scoped Kubernetes Secrets. Use the exact Secret references declared by the selected provider profile. Do not place credential values in manifests committed to Git, ConfigMaps, metrics labels, logs, screenshots or support bundles.

The current assets define a Secret-reference boundary; they do not constitute a tested provider-specific credential exchange.

## 7. OpenShift source-version contract

The current validator accepts `4.21.patch` and `4.22.patch` where patch is a non-negative integer. It rejects malformed versions and other minor versions. This check is a software contract, not a substitute for checking the cluster's actual version and operator compatibility.

```bash
oc get clusterversion version
oc get csv -A | grep -i virtualization
oc get hyperconverged -A
```

Review the installed OpenShift Virtualization release notes and support matrix for the exact OCP patch release before testing a migration.

## 8. Operational safety gates

1. Inventory source VMs and dependencies.
2. Validate source version, VM configuration, storage class, network attachment and destination capacity.
3. Complete security preflight and explicit operator approval.
4. Establish a tested source fence and snapshot/transfer plan.
5. Transfer data and validate the final delta.
6. Confirm destination VM definition, disk integrity, network mapping and readiness.
7. Activate only after approval and all gates pass.
8. Retain the source until rollback is no longer required and retirement is explicitly approved.

Never infer successful transfer from a completed API request. Verify data integrity, destination boot and application-level health.

## 9. Metrics

The metrics Service and optional ServiceMonitor are configuration assets. Validate actual scrape success, access control, retention and alert routing in the target cluster. Never add credentials or high-cardinality workload identifiers to metric labels.

## 10. Uninstall considerations

Do not delete CRDs until all Exit Operator custom resources have been exported and are no longer required. Remove workload resources and namespace-scoped policy first. Deleting CRDs removes their custom resources.

## 11. Support and evidence

Record the exact OCP patch, OpenShift Virtualization CSV, Kubernetes version, storage/network configuration, provider adapter version and test results. Report contract tests separately from cluster E2E and production acceptance.
