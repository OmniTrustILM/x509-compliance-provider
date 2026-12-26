# Deploying x509-compliance-provider with the ILM operator

`x509-compliance-provider.connector.yaml` is a `Connector` resource for a cluster where the ILM operator 1.1.0 or later runs. From it the operator renders a Deployment, a Service, a ServiceAccount and a NetworkPolicy. Use it instead of the Helm chart in [`deploy/charts/x509-compliance-provider`](../charts/x509-compliance-provider), not together with it.

## Apply the manifest

1. Replace the placeholders:

   | Placeholder | Value |
   |---|---|
   | `<NAMESPACE>` | Namespace of the connector, for example `ilm` |
   | `<IMAGE_TAG>` | Released version of the connector |

2. Apply it, and wait until the phase is `Running`:

   ```bash
   kubectl apply -f x509-compliance-provider.connector.yaml
   kubectl -n <NAMESPACE> get connector x509-compliance-provider
   ```

3. Register the connector in the platform by hand, with the version `v1`. The operator registers v2 connectors only.

[Deploy with the Kubernetes Operator](../../docs/site/deployment/operator.md) describes the registration and the NetworkPolicy.
