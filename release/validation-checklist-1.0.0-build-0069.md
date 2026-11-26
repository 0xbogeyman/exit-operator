# Exit Operator Release Validation — Build 0069

- [x] Product name remains Exit Operator.
- [x] API group preserved as `tools.kerketta.org`.
- [x] GNU GPLv3 retained; release line remains 1.0.0.
- [x] Build number incremented monotonically to 0069.
- [x] TransferSession CRD version pattern aligned with the 4.x.x/5.x.x parser contract.
- [x] Added VM workload indicator and source OpenShift Virtualization version.
- [x] Added major.minor alignment validation and cross-minor rejection.
- [x] Added OCP 4.21 and 4.22 VMware samples.
- [x] Added official Red Hat compatibility evidence and README preview.
- [ ] Execute `go test ./...`, `go vet ./...` and build with successful recorded output.
- [ ] Validate CRDs with operator-sdk/OLM tooling.
- [ ] Deploy on OCP 4.21 with OpenShift Virtualization 4.21 and capture cluster test evidence.
- [ ] Deploy on OCP 4.22 with OpenShift Virtualization 4.22 and capture cluster test evidence.
- [ ] Discover and record actual HCO/KubeVirt versions and health.
- [ ] VMware provider integration, VM transfer, destination boot and rollback E2E.
- [ ] Image build, signing, scan, publication and OperatorHub catalog validation.
