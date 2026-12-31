---
sidebar_position: 1
sidebar_label: Helm
---

# Deploy with Helm

## 1. Restrict network access

The connector does not authenticate its callers. Admit only ILM Core. The network plugin of the cluster must enforce NetworkPolicies.

Save this as `values.yaml`, or add it to the values of your installation if you upgrade. The example fits a platform that its Helm chart installed in the same namespace:

```yaml
networkPolicy:
  enabled: true
  ingress:
    - podSelector:
        matchLabels:
          app.kubernetes.io/name: platform-core
    - podSelector:
        matchLabels:
          app.kubernetes.io/component: test-connection
```

The second entry admits the pod that `helm test` starts. If you leave out `ingress`, the policy admits all pods in the namespace.

If the Kubernetes Operator installed the platform, the label of ILM Core is `app.kubernetes.io/name: core`. Check the labels of your Core pods:

```bash
kubectl -n ilm get pods --show-labels
```

If ILM Core runs in another namespace, name the namespace and the pods in one entry. An entry with only a `namespaceSelector` admits every pod of that namespace:

```yaml
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: <NAMESPACE>
      podSelector:
        matchLabels:
          app.kubernetes.io/name: platform-core
```

### Replace your own NetworkPolicy

If you already created a NetworkPolicy with the name `x509-compliance-provider`, an upgrade with `networkPolicy.enabled: true` fails, because Helm does not take over an object that it did not create. Keep your policy and leave `networkPolicy` out of `values.yaml`, or replace it without a gap in the protection:

1. In the file of your policy, change `metadata.name` to `x509-compliance-provider-old`, and apply the file with `kubectl apply -f networkpolicy.yaml`.
2. Delete the policy with the old name:

   ```bash
   kubectl -n ilm delete networkpolicy x509-compliance-provider
   ```

3. Run the command of step 2 below, with `helm upgrade` instead of `helm install`.
4. Check with `kubectl -n ilm get networkpolicy` that the chart created its policy, and delete the renamed one. Until then, both policies apply, and the connector admits what either of them admits:

   ```bash
   kubectl -n ilm delete networkpolicy x509-compliance-provider-old
   ```

## 2. Install the chart

No other values are necessary. Replace `<VERSION>` with a [released version](https://github.com/OmniTrustILM/x509-compliance-provider/releases) of the connector, 1.4.0 or later:

```bash
helm install x509-compliance-provider \
  oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider \
  --version <VERSION> --namespace ilm --values values.yaml --wait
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

### By hand

In the platform, add a connector:

| Field | Value |
|---|---|
| Name | For example `X509-Compliance-Provider` |
| Version | v1 |
| URL | `http://x509-compliance-provider-service.ilm.svc.cluster.local:8080` |
| Authentication type | None |

### With the chart

The chart can send the registration after each installation and upgrade, unless the number of replicas is 0. Add it to `values.yaml`:

```yaml
registration:
  platformUrl: http://core-service.ilm.svc.cluster.local:8080/api
  versions:
    - version: v1
      name: X509-Compliance-Provider
```

`platformUrl` is the address of ILM Core with `/api` at the end. If the Kubernetes Operator installed the platform, use the service `core` instead of `core-service`. If ILM Core runs in another namespace and has a NetworkPolicy, as with the Kubernetes Operator, this policy must also admit the pod with the label `app.kubernetes.io/component: registration` from the namespace of the connector.

1. Run the command of step 2 again, with `helm upgrade` instead of `helm install`.
2. Check the result. A failed registration does not make the upgrade fail, but Helm waits up to three minutes while the chart tries again:

   ```bash
   kubectl -n ilm logs job/x509-compliance-provider-register
   ```

   The log is available for one hour. It says `Registered` or `Not registered`, with the reason below. `Already registered` means that the platform already has a connector with this name, or with this URL and version.
3. In the platform, open **Connectors** and approve the new connector.

A later change of the name or of the URL does not change a connector that is already registered.

Continue with the [integration guide](../integration-guide.md).

## Change values

The [configuration reference](configuration.md) lists the settings of the connector. All values of the chart, with their descriptions:

```bash
helm show values oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider --version <VERSION>
```

Add the values that you change to `values.yaml`, and apply them:

```bash
helm upgrade x509-compliance-provider \
  oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider \
  --version <VERSION> --namespace ilm --values values.yaml --wait
```
