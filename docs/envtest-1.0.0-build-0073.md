# Exit Operator — Expanded Kubernetes 1.34 envtest coverage (Build 0073)

**Release:** 1.0.0  
**Build:** 0073  
**API group:** `tools.kerketta.org`  
**License:** GNU GPLv3

## Scope

Build 0073 extends envtest to verify both aligned OpenShift Virtualization source pairs: OCP 4.21.x / Virtualization 4.21.x and OCP 4.22.x / Virtualization 4.22.x. It rejects cross-minor pairs in both directions and confirms successful preflight does not enable execution or activation.

## Runtime boundary

The envtest control plane uses upstream Kubernetes 1.34 binaries. The 4.22.x case tests only the source-version/Virtualization major.minor preflight contract. It does **not** run the manager against Kubernetes 1.35 and does not establish OCP 4.22 manager compatibility.

Build 0073 retains controller-runtime v0.22.5 and Kubernetes libraries v0.34.3. Its manager runtime target remains OCP 4.21.x / Kubernetes 1.34 only. OCP 4.22.x uses Kubernetes 1.35 and requires a separate controller-runtime v0.23.x / Kubernetes 0.35.x runtime.

## Coverage added

1. OCP 4.22.9 / OpenShift Virtualization 4.22.12 reaches PreflightPassed.
2. The 4.22 case keeps ExecutionReady and ActivationReady false.
3. OCP 4.22.9 / Virtualization 4.21.24 is blocked.
4. Existing OCP 4.21.24 / Virtualization 4.22.9 rejection remains.
5. Existing 4.21 aligned pair, status-subresource and SecurityProfile watch tests remain.

## Execute

```bash
make test
make verify
```

The test requires Kubernetes 1.34 envtest assets provisioned by the Makefile. A passing envtest suite is not live OpenShift qualification and does not exercise OpenShift operators, kubelet, CSI/ODF, NetworkPolicy enforcement, multi-replica leader election or destination provider APIs.

## Execution status

The added cases are committed but execution is temporarily deferred. The confirmed manual runs [45885046914](https://github.com/0xbogeyman/exit-operator/actions/runs/45885046914) and [45884932478](https://github.com/0xbogeyman/exit-operator/actions/runs/45884932478), plus subsequent push runs [46016351503](https://github.com/0xbogeyman/exit-operator/actions/runs/46016351503), [46016451151](https://github.com/0xbogeyman/exit-operator/actions/runs/46016451151), [46016549230](https://github.com/0xbogeyman/exit-operator/actions/runs/46016549230) and [46027836373](https://github.com/0xbogeyman/exit-operator/actions/runs/46027836373), plus latest push run [46047536223](https://github.com/0xbogeyman/exit-operator/actions/runs/46047536223), all ended in `startup_failure` with zero jobs; no workflow step executed. Do not claim the suite passed until a workflow run completes with recorded test results.
