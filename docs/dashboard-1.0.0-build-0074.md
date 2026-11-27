# Exit Operator Dashboard (work in progress)

The dashboard is a static, read-only HTML surface at `ui/dashboard.html`. It reads the operator's Prometheus text endpoint in the browser and shows observed counters plus the safety boundary.

## Use during development

1. Apply the operator manifests and metrics Service in a test cluster.
2. Port-forward the metrics Service:

   ```bash
   kubectl -n exit-operator-system port-forward service/exit-operator-metrics 8080:8080
   ```

3. Serve `ui/dashboard.html` from an approved local or internal web host.
4. Enter `http://localhost:8080/metrics` in the dashboard and select **Connect**.

The browser must be able to reach the endpoint and the endpoint must permit the page's origin through the organization's normal proxy/CORS policy. The dashboard does not include Kubernetes authentication, does not read Secrets, and does not perform migration actions.

## Evidence boundary

The dashboard is observational only. It cannot approve a TransferSession, execute a provider adapter, create a destination VM, power on a workload, fence a source, retire a source, or establish live migration qualification. Build 0073 still has pending CI execution and live cluster/provider E2E.

The page intentionally displays a disconnected state until a real metrics endpoint is supplied. It does not fabricate migration data.
