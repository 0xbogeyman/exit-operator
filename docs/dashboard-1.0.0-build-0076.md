# Exit Operator Dashboard — Build 0076

The manager serves a read-only dashboard at port 8082. Its views use authenticated, namespaced Kubernetes API reads and refresh automatically every 30 seconds.

## Workspace views

- **Overview**: session and SecurityProfile counts, phase distribution, the five newest TransferSessions, the evidence boundary and last update time.
- **TransferSessions**: search by name, namespace, providers, versions, profile, phase, approval and conditions; filter by phase; inspect a read-only details dialog; export the visible rows to CSV.
- **Providers**: pathway catalog entries and stages, explicitly labeled pathway-only.
- **Security profiles**: allowed namespace scope and selected policy requirements. Secret references and RBAC details are omitted.
- **Mappings**: an explicit unavailable state because no Mapping API exists in this release.

The detail dialog includes source/destination metadata, versions, workload type, approval state, creation time and status conditions. The API returns destination version so the view and export can display it. All server-provided text is escaped before insertion into the page.

## Connect to a development cluster

1. Install the CRDs, manager, dashboard Service and viewer Role using [installation guidance](../INSTALLATION_AND_GUIDANCE.md).
2. Bind the list-only viewer Role to the intended user. The OLM bundle creates no RoleBinding.
3. Port-forward the internal Service:

   ```bash
   kubectl -n exit-operator-system port-forward service/exit-operator-dashboard 8082:8082
   ```

4. Open http://localhost:8082/.
5. Run `oc whoami --show-token` and paste the current bearer token into the connection field.

The token is held in page memory, sent only in Authorization headers, and cleared from the input on connect. Disconnect and failed API reads clear the token and displayed cluster data. Requests use the viewer token, so Kubernetes RBAC determines which TransferSessions and SecurityProfiles appear. The Service is not exposed by a public Route, and the base NetworkPolicy blocks pod ingress to the dashboard port.

## API

- `GET /api/v1/overview`
- `GET /api/v1/transfer-sessions`
- `GET /api/v1/security-profiles`
- `GET /api/v1/providers`

All endpoints require a Bearer token and support GET only. They do not create or change resources.

## Evidence boundary

The dashboard supports the current preflight and status backend. It cannot execute a provider adapter, create a destination VM, show per-VM transfer progress, cancel or cut over a migration, retire a source, or establish live migration qualification. Browser and live OCP qualification remain pending.