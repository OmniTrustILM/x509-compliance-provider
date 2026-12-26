---
sidebar_position: 3
---

# Configuration reference

The connector reads its settings from environment variables when it starts. You select the rules [in the platform](../integration-guide.md), not here.

| Method | Where to set a variable |
|---|---|
| Helm | The chart value in the table |
| Kubernetes Operator | `spec.env` of the `Connector` resource |

If you deployed the connector with the platform chart, put the chart values under `x509ComplianceProvider` in the values of the platform.

<!-- ilm:parameters -->

| Variable | Default | Helm chart value | Description |
|---|---|---|---|
| `LOG_LEVEL` | `INFO` | `logging.level` | Level of the log: `DEBUG`, `INFO`, `WARN`, `ERROR`, `PANIC` or `FATAL`. With an unknown value, such as `TRACE`, the connector does not start |
| `SERVER_PORT` | `8080` | `service.port` | Port the connector listens on. With the Kubernetes Operator, set `spec.service.port` to the same value |

<!-- /ilm:parameters -->
