# Exit Operator Dashboard — Build 0078

The dashboard exposes TransferSessions through authenticated, namespaced, read-only Kubernetes API reads. Build 0078 adds client-side sorting to the paginated TransferSessions table.

## Sorting and pagination

- Choose newest first, oldest first, name A to Z or phase A to Z.
- Search and phase filters run over all loaded records before sorting and pagination.
- Changing the sort returns to page one. Search and phase changes continue to return to page one as well.
- Records with a missing or invalid creation timestamp appear after dated records in either date order.
- CSV export includes all records matching the active filters across every page, in the selected sort order.
- Session detail buttons continue to open the correct resource after a sort or page change.

Sorting runs in browser memory over the records the API already returned. It does not add API calls, server-side pagination, resource permissions or mutation endpoints. Requests continue to use the viewer bearer token, so Kubernetes RBAC remains the resource access boundary.

## Existing dashboard views

Overview shows the visible session and SecurityProfile counts, phase distribution, recent sessions, evidence boundary and update time. The TransferSessions view includes source/destination data, phase, approval, conditions, search, phase filtering, sorting, pagination, CSV export and the read-only details dialog. Provider entries remain labeled pathway-only. Mappings remain unavailable because this release has no Mapping API.

The dashboard has no provider execution, VM-level transfer progress, cancellation, cutover, activation or rollback controls. Browser and live OCP qualification remain pending.
