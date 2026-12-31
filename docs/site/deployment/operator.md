---
sidebar_position: 2
sidebar_label: Kubernetes Operator
---

# Deploy with the Kubernetes Operator

## 1. Create the `Connector` resource

Save this as `x509-compliance-provider.yaml`:

```yaml
apiVersion: otilm.com/v1alpha1
kind: Connector
metadata:
  name: x509-compliance-provider
  namespace: ilm
spec:
  replicas: 1
  image:
    repository: hub.omnitrustregistry.com/ilm/x509-compliance-provider
    tag: "<VERSION>"
  service:
    port: 8080
  securityContext:
    runAsNonRoot: true
    readOnlyRootFilesystem: true
  probes:
    liveness:
      path: /v1/health
    readiness:
      path: /v1/health
    startup:
      path: /v1/health
      failureThreshold: 45
  healthCheck:
    path: /v1/health
```

Replace `<VERSION>` with a [released version](https://github.com/OmniTrustILM/x509-compliance-provider/releases) of the connector, and set `namespace` to the namespace of the platform. If you use another one than `ilm`, also change it in the commands and in the URL below. If the platform runs in another namespace than the connector, see [Network access](#network-access).

Then apply it:

```bash
kubectl apply -f x509-compliance-provider.yaml
```

## 2. Check the deployment

```bash
kubectl -n ilm get connector x509-compliance-provider
```

Wait until `PHASE` is `Running` and `HEALTHY` is `True`. If the pod does not start, see [Troubleshooting](../troubleshooting.md).

## 3. Register the connector

The operator registers only connectors with a v2 interface. Do not add `registration` to the resource. In the platform, add the connector by hand:

| Field | Value |
|---|---|
| Name | For example `X509-Compliance-Provider` |
| Version | v1 |
| URL | `http://x509-compliance-provider.ilm.svc.cluster.local:8080` |
| Authentication type | None |

Continue with the [integration guide](../integration-guide.md).

## Network access

The connector does not authenticate its callers. The operator creates a NetworkPolicy that admits all pods in the namespace of the connector, and the operator itself. If the platform runs in another namespace, also apply this policy:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: x509-compliance-provider-platform    # the operator uses x509-compliance-provider
  namespace: ilm
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/name: x509-compliance-provider
  policyTypes: [Ingress]
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: <PLATFORM_NAMESPACE>
          podSelector:
            matchLabels:
              app.kubernetes.io/name: core    # platform-core if Helm installed the platform
      ports:
        - port: 8080
```

If other workloads share the namespace, set `spec.networkPolicy.enabled` to `false` and apply your own policy first. It must admit ILM Core and the operator, whose pods have the label `app.kubernetes.io/name: ilm-operator`.

## Change or remove the connector

Change the resource and apply it again. The [configuration reference](configuration.md) lists the settings, and [The Connector CR](https://docs.otilm.com/docs/certificate-key/installation-guide/deployment/deployment-operator/custom-resources/connector) describes all fields.

When you delete the resource, the registration in the platform remains. Remove it in the platform by hand.
