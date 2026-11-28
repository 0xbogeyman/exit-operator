# Exit Operator Dashboard — Build 0081

Build 0081 makes the Overview phase distribution interactive. Each phase count is a native button that opens the TransferSessions view with that phase selected.

## Phase drill-down

Keyboard or pointer activation selects the phase, clears any text search so the full phase result set is shown, returns the table to page one, and moves focus to the phase selector. The chart bars are decorative; each button's accessible name includes the phase and count. The interaction filters data already loaded by the authenticated read-only API and adds no request, Kubernetes permission, or mutation.

## Existing dashboard features

The overview shows visible session and SecurityProfile counts, phase distribution, recent sessions, the evidence boundary, and update time. TransferSessions supports text search, phase filtering, newest/oldest/name/phase sorting, 25/50/100-row pagination, all-match CSV export, and a read-only detail dialog. Security Profiles supports search and CSV export over displayed fields, with CSV quoting and formula neutralization. Provider entries remain pathway descriptions; mappings are unavailable because this release has no Mapping API.

The dashboard does not execute provider operations or expose VM-level transfer progress, cancellation, cutover, activation, or rollback. Browser and live OCP qualification remain pending.

## Access

The manager serves the dashboard on port 8082. The bundle installs an internal Service and a list-only viewer Role; it does not create a RoleBinding. An administrator must grant the viewer Role to selected users. Follow the port-forward steps in [installation guidance](../INSTALLATION_AND_GUIDANCE.md).

Runtime scope remains OCP 4.21.x / Kubernetes 1.34. Build 0081 does not change that boundary.
