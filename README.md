# kube-slo

A Kubernetes Operator that treats Service Level Objectives (SLOs) as declarative Custom Resources.

Instead of manually updating Prometheus recording rules, alerting rules, and Grafana dashboards, `kube-slo` reconciles a single YAML spec into the required infrastructure.

## Features

- **Declarative SLOs:** Define objectives (e.g., 99.95%) in Git.
- **Auto-Generated Rules:** Automatically creates `PrometheusRule` objects for recording rules and alerts.
- **Multi-Burn Rate Alerts:** (Coming Soon) Implements Google SRE best practices for alerting windows.
- **Clean Up:** Deleting the `ServiceSLO` automatically cleans up the generated Prometheus rules.

## Usage

1. **Install the CRD:**
   ```sh
   make install
