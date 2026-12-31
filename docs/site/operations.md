---
sidebar_position: 5
---

# Operate the connector

## Read the log

This command shows the log of all replicas, with Helm and with the Kubernetes Operator:

```bash
kubectl -n ilm logs --selector app.kubernetes.io/name=x509-compliance-provider --prefix --tail=-1
```

- With the level `INFO`, the connector writes the complete certificate and one line for each rule of every check. A check with all rules writes about 50 KB. Set the [log level](deployment/configuration.md) to `WARN` if you have a large inventory, or if the names in your certificates must not appear in the log.
- Every check also writes lines with the level `error` or `warn` and the message `<nil>`. They mean that no error occurred. Do not set an alert on the level alone.

## Monitor the connector

`/v1/health` answers with the HTTP status 200 and the `status` `ok` while the connector runs. The probes of Kubernetes use the same path.

With the Kubernetes Operator, the column `HEALTHY` shows the result:

```bash
kubectl -n ilm get connector x509-compliance-provider
```

The connector has no metrics.

## Run several replicas

The connector stores nothing, so you can run any number of replicas:

- Helm: `replicaCount: 2`
- Platform chart: `global.replicaCount`. It sets the number for all components and overrides the value of the connector
- Kubernetes Operator: `spec.replicas: 2`

The chart does not support autoscaling.

## Upgrade

There is no data to back up or migrate.

- With the Kubernetes Operator, change `spec.image.tag` and apply the resource.
- With the platform chart, upgrade the platform. It brings its own version of the connector.
- With Helm, first save the values of your installation:

  ```bash
  helm get values x509-compliance-provider --namespace ilm --output yaml > values.yaml
  ```

  If `values.yaml` contains `image.tag` or `image.digest`, remove them. Otherwise the old image keeps running. Then upgrade:

  ```bash
  helm upgrade x509-compliance-provider \
    oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider \
    --version <VERSION> --namespace ilm --reset-values --values values.yaml --wait
  ```

Check that the pods run the new image:

```bash
kubectl -n ilm get pods --selector app.kubernetes.io/name=x509-compliance-provider \
  --output 'custom-columns=POD:.metadata.name,IMAGE:.spec.containers[*].image'
```

The results stored in the platform do not change with the upgrade. To check the certificates with the new version, select **Check Compliance** in the `Compliance Profile`.

### Upgrade to 1.4.0

**Rules.** Certificates with internationalized domain names can get another result:

| Rule | Change |
|---|---|
| `e_international_dns_name_not_unicode` | Fails for a Punycode label that contains only ASCII characters |
| `e_international_dns_name_not_nfc` | Does not apply to such a label. Uses Unicode 17, so it can fail for characters added after Unicode 15 |
| `w_ext_cert_policy_explicit_text_not_nfc` | Uses Unicode 17, so it can fail for characters added after Unicode 15 |

**Image.** The home directory in the image is now `/opt/x509-compliance-provider`. If you mount files below `/opt/czertainly`, change the path.

**Helm chart.**

- `replicaCount` now takes effect. Before, `global.replicaCount` always replaced it.
- The `autoscaling` values are gone. They never created an autoscaler. Remove them: with `autoscaling.enabled: true`, the chart does not set the number of replicas, and `replicaCount` has no effect. Without it, the chart always sets the number, so also remove an autoscaler of your own.
- `nodeSelector`, `tolerations` and `affinity` now take effect. Before, the chart ignored them.
