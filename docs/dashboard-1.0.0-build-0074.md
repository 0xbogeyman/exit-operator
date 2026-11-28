# Exit Operator Dashboard (work in progress)

The manager serves a read-only dashboard at port 8082. Its views are backed by live namespaced Kubernetes API reads:

- **Overview**: TransferSession phases and SecurityProfile count.
- **Migration plans**: TransferSession metadata, phase, approval flag and conditions.
- **Providers**: the destination pathway catalog, marked **pathway-only** until an adapter exists.
- **Security profiles**: allowed namespace scope and selected policy requirements. Secret references and RBAC rule details are omitted.
- **Mappings**: an explicit unavailable state because no Mapping CRD/API exists yet.

## Use in a development cluster

1. Apply the operator CRDs, RBAC and manager as described in the installation guide.
2. For a manual manifest install, apply `config/dashboard/service.yaml` and `config/dashboard/viewer-role.yaml`. OLM installs the Service and Role from the bundle.
3. Bind the viewer Role to a specific user; on OpenShift, run `oc adm policy add-role-to-user exit-operator-dashboard-viewer <username> -n exit-operator-system`. The bundle intentionally creates no RoleBinding.
4. Port-forward the dashboard Service:

   kubectl -n exit-operator-system port-forward service/exit-operator-dashboard 8082:8082

5. Open http://localhost:8082/.
6. Run `oc whoami --show-token` and paste the current token into the dashboard.

The token stays in page memory, is not saved in browser storage, and is sent only to the dashboard API. The backend creates Kubernetes API requests with that user's token. Kubernetes RBAC therefore controls which TransferSessions and SecurityProfiles the viewer can read. The dashboard Service is not exposed through a Route or allowed from other pods by the base NetworkPolicy. Keep access through an authenticated cluster connection such as port-forward. Do not expose the HTTP Service through a public Route.

## API

- GET /api/v1/overview
- GET /api/v1/transfer-sessions
- GET /api/v1/security-profiles
- GET /api/v1/providers

All API endpoints require a Bearer token and support GET only. They do not create or change resources.

## Evidence boundary

This is functional for the current preflight/status backend, not full MTV feature parity. It cannot execute a provider adapter, create a destination VM, show per-VM transfer progress, cancel/cut over a migration, retire a source, or establish live migration qualification.

The next gates are TLS-backed OpenShift Console plugin integration, versioned Provider/Mapping resources, provider discovery and connection tests, a migration-plan execution model, per-VM progress/status resources, and E2E coverage.
