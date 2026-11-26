# Exit Operator v1.0.0 Build 0062 Release Manifest

- Release: `v1.0.0-build-0062`
- Capability: Observability and Prometheus
- Source: Red Hat OpenShift/Kubernetes
- Destinations: KVM/libvirt, OpenStack, Hyper-V, Nutanix, AWS, Azure, GCP
- API group: `tools.kerketta.org`
- Runtime namespace: `exit-operator-system`

## Included

- provider-neutral observability registry;
- Prometheus metric contract and tests;
- metrics Service and optional ServiceMonitor;
- documentation, sample configuration, UI mockup, and CI update.

## Release gates

Source and destination migration validation, live Prometheus scrape, alert delivery, retention, access controls, performance, and failover validation remain environment-dependent.
