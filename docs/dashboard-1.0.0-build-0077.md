# Exit Operator Dashboard — Build 0077

The dashboard exposes TransferSessions through authenticated, namespaced, read-only Kubernetes API reads.

## TransferSession pagination

- Choose 25, 50 or 100 rows per page.
- Search and phase filters apply to the full loaded result set and return the view to page one.
- Previous/next controls show the current page and disable at the range boundaries.
- CSV export includes every record matching the active search and phase filter, even when matching records span multiple pages.
- Session details and recent-session links continue to refer to the selected TransferSession when moving between pages.

The UI paginates the records returned by the API in browser memory. It does not add server-side pagination or broaden the viewer Role. The API request continues to use the viewer bearer token, so Kubernetes RBAC remains the resource access boundary.

## Existing dashboard views

Overview shows the visible session and SecurityProfile counts, phase distribution, recent sessions, evidence boundary and update time. The TransferSessions view includes source/destination data, phase, approval, conditions, search, phase filtering and the read-only details dialog. Provider entries remain labeled pathway-only. Mappings remain unavailable because this release has no Mapping API.

The dashboard has no provider execution, VM-level transfer progress, cancellation, cutover, activation or rollback controls. Browser and live OCP qualification remain pending.