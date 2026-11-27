# Exit Operator Dashboard (work in progress)

The dashboard is a read-only MTV-style surface for the currently supported Exit Operator backend:

- **Overview**: live counts of TransferSessions and preflight phases.
- **Migration plans**: live TransferSession metadata, phase, approval flag and conditions.
- **Providers**: the destination pathway catalog, explicitly marked **pathway-only** until an adapter exists.
- **Mappings**: an explicit unavailable state because no Mapping CRD/API exists yet.

The manager serves the page and JSON API on port 8082 when --dashboard-bind-address is enabled. The deployment manifest enables it and exposes the exit-operator-dashboard Service.

## Use in a development cluster

1. Apply the operator manifests and metrics/dashboard Services.
2. Port-forward the dashboard Service:

   kubectl -n exit-operator-system port-forward service/exit-operator-dashboard 8082:8082

3. Open http://localhost:8082/.

The dashboard reads only the manager's same-origin read-only API. It does not accept Kubernetes credentials in the browser, read Secrets, or provide mutation endpoints. If exposed through an OpenShift Console route/plugin, place the Service behind the cluster's normal authentication and authorization boundary; this PR does not create a console dynamic-plugin registration.

## Evidence boundary

This is a functional dashboard for the current preflight/status backend, not feature parity with MTV. It cannot approve a TransferSession, execute a provider adapter, create a destination VM, show per-VM transfer progress, cancel/cut over a migration, retire a source, or establish live migration qualification.

The next MTV-style backend gates are versioned Provider/Mapping resources, provider discovery and connection tests, a migration-plan execution model, per-VM progress/status resources, authenticated console integration, and E2E coverage.
