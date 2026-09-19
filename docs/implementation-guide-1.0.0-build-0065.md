# UVEO Build 0065 — OperatorHub and Release Hardening

Build 0065 hardens the repository-level release contract for the OpenShift/Kubernetes exit-migration operator.

## Included controls

- release manifest validation of required source, destinations, and repository paths;
- OLM bundle metadata and a portable bundle image Dockerfile;
- explicit release-hardening checklist;
- CI-facing release documentation;
- accurate separation of repository-contract validation from external release gates.

## External gates

Creating signed container images, catalog validation, vulnerability scanning, Git tags and GitHub Releases, GitHub Actions execution, and live migration evidence require connected services or target platforms. Build 0065 does not misrepresent those gates as passed.
