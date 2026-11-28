# Exit Operator Dashboard — Build 0079

The dashboard exposes authorized `TransferSession` and `SecurityProfile` data through authenticated, namespaced Kubernetes API reads. Build 0079 adds browser-side search to the Security Profiles view.

## Security profile search

The search matches profile names, namespaces, allowed namespaces, and the displayed policy requirement states. Matching is case-insensitive and runs over data already returned to the browser. The live summary reports the result count, and a dedicated empty state appears when nothing matches. Disconnect clears the query and loaded profile data. This feature adds no API request, Kubernetes permission, or mutation.

## Existing dashboard views

Overview shows visible session and profile counts, phase distribution, recent sessions, the evidence boundary, and update time. TransferSessions supports search, phase filtering, newest/oldest/name/phase sorting, 25/50/100-row pagination, all-match CSV export, and a read-only details dialog. Security Profiles can be searched using the fields above. Provider entries remain pathway descriptions; mappings are unavailable because this release has no Mapping API.

The dashboard does not execute provider operations or expose VM-level transfer progress, cancellation, cutover, activation, or rollback. Browser and live OCP qualification remain pending.

## Access

The manager serves the dashboard on port 8082. The bundle installs an internal Service and a list-only viewer Role; it does not create a RoleBinding. An administrator must grant the viewer Role to selected users. Follow the port-forward steps in [installation guidance](../INSTALLATION_AND_GUIDANCE.md). Keep the bearer token in the page session and disconnect when finished.

Runtime scope remains OCP 4.21.x / Kubernetes 1.34. Build 0079 does not change that boundary.
