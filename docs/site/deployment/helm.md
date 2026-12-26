---
sidebar_position: 1
sidebar_label: Helm
---

# Deploy with Helm

## 1. Restrict network access

The connector does not authenticate its callers, and the chart creates no NetworkPolicy. Admit only ILM Core before you install it. The network plugin of the cluster must enforce NetworkPolicies.

This example fits a platform that its Helm chart installed in the same namespace. If the Kubernetes Operator installed the platform, replace `platform-core` with `core`:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: x509-compliance-provider
  namespace: ilm
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/name: x509-compliance-provider
  policyTypes: [Ingress]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app.kubernetes.io/name: platform-core
        - podSelector:
            matchLabels:
              app.kubernetes.io/component: test-connection
      ports:
        - port: 8080
```

The second entry admits the pod that `helm test` starts. Check the labels of your Core pods:

```bash
kubectl -n ilm get pods --show-labels
```

Then save the policy as `networkpolicy.yaml` and apply it:

```bash
kubectl apply -f networkpolicy.yaml
```

## 2. Install the chart

The default values are enough. Replace `<VERSION>` with a [released version](https://github.com/OmniTrustILM/x509-compliance-provider/releases) of the connector:

```bash
helm install x509-compliance-provider \
  oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider \
  --version <VERSION> --namespace ilm --wait
```

## 3. Check the deployment

Forward the port in one terminal:

```bash
kubectl -n ilm port-forward service/x509-compliance-provider-service 8080:8080
```

And read the health in another:

```bash
curl -s http://localhost:8080/v1/health
```

The `status` must be `ok`. If the pod does not start, see [Troubleshooting](../troubleshooting.md).

## 4. Register the connector

In the platform, add a connector:

| Field | Value |
|---|---|
| Name | For example `X509-Compliance-Provider` |
| Version | v1 |
| URL | `http://x509-compliance-provider-service.ilm.svc.cluster.local:8080` |
| Authentication type | None |

Continue with the [integration guide](../integration-guide.md).

## Change values

The [configuration reference](configuration.md) lists the settings of the connector. All values of the chart, with their descriptions:

```bash
helm show values oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider --version <VERSION>
```

Save the values that you change as `values.yaml`, and apply them:

```bash
helm upgrade x509-compliance-provider \
  oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider \
  --version <VERSION> --namespace ilm --values values.yaml --wait
```
