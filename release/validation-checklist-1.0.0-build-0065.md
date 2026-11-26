# Exit Operator Release-Hardening Checklist — Build 0065

## Repository contract

- [x] GNU GPLv3 LICENSE present.
- [x] README states Red Hat OpenShift/Kubernetes as the required source.
- [x] Destination list is KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, and GCP.
- [x] CHANGELOG and build number match the release.
- [x] CRDs, RBAC, samples, bundle metadata, release docs, and UI assets are present.
- [x] Release manifest validator checks source, destination, and required-path boundaries.

## External gates

- [ ] Git tag and GitHub Release created and verified.
- [ ] GitHub Actions executes repository tests successfully.
- [ ] OLM bundle validation runs against the target catalog tooling.
- [ ] Image is built, signed, scanned, and published.
- [ ] Live OpenShift/Kubernetes and destination-platform E2E evidence is attached.

Unchecked items require external services or target environments and are not asserted as complete.
