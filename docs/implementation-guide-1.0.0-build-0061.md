# Exit Operator v1.0.0 Build 0061 — Implementation Guide

Build 0061 establishes security as a mandatory migration preflight. The controller evaluates a `SecurityProfile` before any source fence, destination activation, or provider mutation.

## Security boundary

1. Resolve the dedicated `exit-operator-controller-manager` ServiceAccount.
2. Confirm the session and profile are inside `exit-operator-system`.
3. Canonicalize RBAC rules and reject wildcard verbs/resources.
4. Validate explicit provider Secret references.
5. Require restricted Pod Security and default-deny NetworkPolicy controls.
6. Require credential redaction and auditable events.
7. Block the migration on any finding; continue only when all gates pass.

The package is provider-neutral and intentionally non-mutating. It reports findings and does not grant permissions, modify Secrets, weaken policies, or infer access from a broad wildcard.
