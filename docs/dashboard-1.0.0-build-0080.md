# Exit Operator Dashboard — Build 0080

The dashboard exposes authorized `TransferSession` and `SecurityProfile` data through authenticated, namespaced Kubernetes API reads. Build 0080 adds CSV export for Security Profiles matching the current search.

## Security profile export

Search covers profile names, namespaces, allowed namespaces, and displayed policy requirement states. The export includes every row matching that search, with profile name, namespace, allowed namespaces, pod security, network policy, credential redaction, and audit-event requirements. CSV cells are quoted, and values starting with spreadsheet formula characters are neutralized. Export is disabled when disconnected or when no rows match.

The export runs in the browser over data already returned by the read-only API. It adds no API call, Kubernetes permission, or mutation. Disconnect clears the query and loaded profile data.

## Existing dashboard views

Overview shows visible session and profile counts, phase distribution, recent sessions, the evidence boundary, and update time. TransferSessions supports search, phase filtering, newest/oldest/name/phase sorting, 25/50/100-row pagination, all-match CSV export, and a read-only details dialog. Provider entries remain pathway descriptions; mappings are unavailable because this release has no Mapping API.

The dashboard does not execute provider operations or expose VM-level transfer progress, cancellation, cutover, activation, or rollback. Browser and live OCP qualification remain pending.

## Access

The manager serves the dashboard on port 8082. The bundle installs an internal Service and a list-only viewer Role; it does not create a RoleBinding. An administrator must grant the viewer Role to selected users. Follow the port-forward steps in [installation guidance](../INSTALLATION_AND_GUIDANCE.md).

Runtime scope remains OCP 4.21.x / Kubernetes 1.34. Build 0080 does not change that boundary.
