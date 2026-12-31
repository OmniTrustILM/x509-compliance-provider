# X509 Compliance Provider - ILM

> This repository is part of the commercial open-source project ILM. You can find more information about the project at [ILM](https://github.com/OmniTrustILM/ilm) repository, including the contribution guide.

This [Helm](https://helm.sh/) chart installs the X.509 Compliance Provider. [Deploy with Helm](../../../docs/site/deployment/helm.md) shows the complete procedure.

## Prerequisites
- Kubernetes 1.19+, or 1.21+ with `podDisruptionBudget.enabled`
- Helm 3.8.0+

## Using this Chart

### Installation

**Add Helm chart repository**

**Create namespace**

We’ll need to define a Kubernetes namespace where the resources created by the Chart should be installed:
```bash
kubectl create namespace ilm
```

**Create `values.yaml`**

> **Note**
> You can also use `--set` options for the helm to apply configuration for the chart.

Copy the default `values.yaml` of the chart version you install and modify the values accordingly:
```bash
helm show values --version <version> oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider > values.yaml
```
Now edit the `values.yaml` according to your desired state, see [Configurable parameters](#configurable-parameters) for more information.

**Install**

The connector does not authenticate its callers, and the chart creates a NetworkPolicy only if you enable it. [Restrict the network access](../../../docs/site/deployment/helm.md#1-restrict-network-access) before you install it.

For the basic installation, run:
```bash
helm install --namespace ilm --version <version> -f values.yaml ilm-x509-compliance-provider oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider
```

A development chart (`-develop`) defaults to the image of a release that may not exist yet. Add
`--set image.tag=develop-latest --set image.pullPolicy=Always` to run the latest development image with it.

**Save your configuration**

Always make sure you save the `values.yaml` and all `--set` and `--set-file` options you used. You will need to use the same options when you upgrade to new versions with Helm. In case you are changing the configuration, save the new configuration.

### Upgrade

> **Warning**
> Be sure that you always save your previous configuration!

For upgrading the installation, update your configuration and run:
```bash
helm upgrade --namespace ilm --version <version> -f values.yaml ilm-x509-compliance-provider oci://hub.omnitrustregistry.com/ilm-helm/x509-compliance-provider
```

> **Note**
> If the same pull secret is in `global.image.pullSecrets` and in `image.pullSecrets`, the first upgrade from version 1.3 or older can remove it from the Deployment. See [Upgrade from 2.1.0 or older](https://github.com/OmniTrustILM/helm-common#upgrade-from-210-or-older).
>
> The same can happen to an environment variable that is defined twice: in `global.additionalEnv.variables` and in `additionalEnv.variables`, or in one of them and by the chart itself, such as `LOG_LEVEL`. To keep it, run this upgrade with Helm 4 and `--server-side=true`, or run the same upgrade twice.

### Uninstall

You can use the `helm uninstall` command to uninstall the application:
```bash
helm uninstall --namespace ilm ilm-x509-compliance-provider
```

## Configurable parameters

You can find current values in the [values.yaml](values.yaml).
You can also Specify each parameter using the `--set` or `--set-file` argument to `helm install`.

### Global parameters

Global values are used to define common parameters for the chart and all its sub-charts by exactly the same name.

| Parameter                       | Default value | Description                                 |
|---------------------------------|---------------|---------------------------------------------|
| global.replicaCount             | `""`          | Number of replicas; overrides `replicaCount` |
| global.image.registry           | `""`          | Global docker registry name                 |
| global.image.repository         | `""`          | Global docker image repository name         |
| global.image.pullSecrets        | `[]`          | Global array of secret names for image pull |
| global.initContainers           | `[]`          | Global init containers                      |
| global.sidecarContainers        | `[]`          | Global sidecar containers                   |
| global.additionalVolumes        | `[]`          | Global additional volumes                   |
| global.additionalVolumeMounts   | `[]`          | Global additional volume mounts             |
| global.additionalPorts          | `[]`          | Global additional ports                     |
| global.additionalEnv.variables  | `[]`          | Global additional environment variables     |
| global.additionalEnv.secrets    | `[]`          | Global additional environment secrets       |
| global.additionalEnv.configMaps | `[]`          | Global additional environment config maps   |

### Local parameters

The following values may be configured:

| Parameter                                    | Default value                         | Description                                                                                                            |
|----------------------------------------------|---------------------------------------|------------------------------------------------------------------------------------------------------------------------|
| nameOverride                                 | `x509-compliance-provider`                            | Override for the chart name. Used as the `app.kubernetes.io/name` selector label value and as input to the fullname helper. Pinned to keep selectors stable across chart renames; changing this requires manual cleanup of existing Deployments. |
| fullnameOverride                             | `""`                                                  | Override for the fully qualified app name.                                                                             |
| replicaCount                                 | `1`                                   | Number of replicas for the application                                                                                 |
| strategy                                     | `{}`                                  | Update strategy of the Deployment; empty keeps the rolling update of Kubernetes. To change an installed release to `type: Recreate` with Helm 4, run the upgrade with `--server-side=false` |
| image.registry                               | `hub.omnitrustregistry.com`                           | Docker registry name for the image                                                                                     |
| image.repository                             | `ilm`                          | Docker image repository name                                                                                           |
| image.name                                   | `x509-compliance-provider` | Docker image name                                                                                                      |
| image.tag                                    | `""`                                  | Docker image tag; empty selects the chart's `appVersion`                                                               |
| image.digest                                 | `""`                                  | Docker image digest, will override tag if specified                                                                    |
| image.pullPolicy                             | `IfNotPresent`                        | Image pull policy                                                                                                      |
| image.pullSecrets                            | `[]`                                  | Array of secret names for image pull                                                                                   |
| image.command                                | `[]`                                  | Override the default command                                                                                           |
| image.args                                   | `[]`                                  | Override the default args                                                                                              |
| image.securityContext.runAsNonRoot           | `true`                                | Run the container as non-root user                                                                                     |
| image.securityContext.readOnlyRootFilesystem | `true`                                | Run the container with read-only root filesystem                                                                       |
| image.resources                              | `{}`                                  | The resources for the container                                                                                        |
| commonLabels                                 | `{}`                                  | Labels for every object of the chart and for the pod |
| commonAnnotations                            | `{}`                                  | Annotations for every object of the chart and for the pod |
| podLabels                                    | `{}`                                  | Labels to be added to the pod                                                                                          |
| podAnnotations                               | `{}`                                  | Annotations to be added to the pod                                                                                     |
| podSecurityContext                           | `{}`                                  | Pod security context                                                                                                   |
| logging.level                                | `"INFO"`                              | Allowed values are `"DEBUG"`, `"INFO"`, `"WARN"`, `"ERROR"`, `"PANIC"`, `"FATAL"`; with an unknown value, the connector does not start|
| service.type                                 | `"ClusterIP"`                         | Type of the service that is exposed                                                                                    |
| service.port                                 | `8080`                                | Port number of the exposed service                                                                                     |
| serviceAccount.create                        | `true`                                | Specifies whether a service account should be created                                                                  |
| serviceAccount.annotations                   | `{}`                                  | Annotations to add to the service account                                                                              |
| serviceAccount.name                          | `"x509-compliance-provider-sa"`       | The name of the service account to use. If not set and create is true, a name is generated using the fullname template |
| nodeSelector                                 | `{}`                                  | Node labels for the pod |
| tolerations                                  | `[]`                                  | Tolerations of the pod |
| affinity                                     | `{}`                                  | Affinity of the pod |

#### Network, availability and metrics parameters

| Parameter                          | Default value   | Description                                                                                                |
|------------------------------------|-----------------|------------------------------------------------------------------------------------------------------------|
| networkPolicy.enabled              | `false`         | Create a NetworkPolicy for the connector                                                                   |
| networkPolicy.ingress              | `[]`            | Sources that are always admitted; empty admits all pods in the namespace of the release                    |
| networkPolicy.ingressFrom          | `[]`            | Further sources, as NetworkPolicy peers                                                                    |
| networkPolicy.egress               | `null`          | List of egress rules; `null` leaves outbound traffic unrestricted, and an empty list blocks all of it      |
| podDisruptionBudget.enabled        | `false`         | Create a PodDisruptionBudget                                                                               |
| podDisruptionBudget.minAvailable   | `""`            | Pods that must stay available; without this value and `maxUnavailable` it is 1                             |
| podDisruptionBudget.maxUnavailable | `""`            | Pods that may be unavailable; ignored when `minAvailable` is set                                           |
| metrics.enabled                    | `false`         | Allow the ServiceMonitor. The connector has no metrics yet, so keep it off                                  |
| metrics.path                       | `"/v1/metrics"` | Path of the metrics                                                                                        |
| metrics.serviceMonitor.enabled     | `false`         | Create a ServiceMonitor; needs the Prometheus Operator and `metrics.enabled`                               |
| metrics.serviceMonitor.interval    | `""`            | Scrape interval; empty keeps the one of Prometheus                                                         |
| metrics.serviceMonitor.labels      | `{}`            | Labels of the ServiceMonitor                                                                               |

#### Registration parameters

A Job registers the connector in the platform after each installation and upgrade. It runs only if `registration` is set and the number of replicas is not 0. A failed registration does not fail the release; the log of the Job shows the reason. [Register the connector](../../../docs/site/deployment/helm.md#4-register-the-connector) has an example.

| Parameter                       | Default value | Description                                                                     |
|---------------------------------|---------------|---------------------------------------------------------------------------------|
| registration.platformUrl        | none          | Address of ILM Core with `/api` at the end, required                            |
| registration.name               | none          | Name of the connector in the platform; required for a version without a name    |
| registration.versions           | none          | Versions of the interface to register. Set `v1`: an empty list registers `v2`, which this connector does not have |
| registration.versions[].version | none          | `v1`, required for each entry                                                   |
| registration.versions[].name    | none          | Name for this version                                                           |

#### Customization parameters

| Parameter                | Default value | Description                        |
|--------------------------|---------------|------------------------------------|
| initContainers           | `[]`          | Init containers                    |
| sidecarContainers        | `[]`          | Sidecar containers                 |
| additionalVolumes        | `[]`          | Additional volumes                 |
| additionalVolumeMounts   | `[]`          | Additional volume mounts           |
| additionalPorts          | `[]`          | Additional ports                   |
| additionalEnv.variables  | `[]`          | Additional environment variables   |
| additionalEnv.secrets    | `[]`          | Additional environment secrets     |
| additionalEnv.configMaps | `[]`          | Additional environment config maps |

#### Probes parameters

For mode details about probes, see the [Kubernetes documentation](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/).

| Parameter                                  | Default value | Description                                                                        |
|--------------------------------------------|---------------|------------------------------------------------------------------------------------|
| image.probes.liveness.enabled              | `false`       | Enable/disable liveness probe                                                      |
| image.probes.liveness.custom               | `{}`          | Custom liveness probe command. When defined, it will override the default command  |
| image.probes.liveness.initialDelaySeconds  | `20`          | Initial delay seconds for liveness probe                                           |
| image.probes.liveness.timeoutSeconds       | `5`           | Timeout seconds for liveness probe                                                 |
| image.probes.liveness.periodSeconds        | `10`          | Period seconds for liveness probe                                                  |
| image.probes.liveness.successThreshold     | `1`           | Success threshold for liveness probe                                               |
| image.probes.liveness.failureThreshold     | `3`           | Failure threshold for liveness probe                                               |
| image.probes.readiness.enabled             | `true`        | Enable/disable readiness probe                                                     |
| image.probes.readiness.custom              | `{}`          | Custom readiness probe command. When defined, it will override the default command |
| image.probes.readiness.initialDelaySeconds | `20`          | Initial delay seconds for readiness probe                                          |
| image.probes.readiness.timeoutSeconds      | `5`           | Timeout seconds for readiness probe                                                |
| image.probes.readiness.periodSeconds       | `10`          | Period seconds for readiness probe                                                 |
| image.probes.readiness.successThreshold    | `1`           | Success threshold for readiness probe                                              |
| image.probes.readiness.failureThreshold    | `3`           | Failure threshold for readiness probe                                              |
| image.probes.startup.enabled               | `true`        | Enable/disable startup probe                                                       |
| image.probes.startup.custom                | `{}`          | Custom startup probe command. When defined, it will override the default command   |
| image.probes.startup.initialDelaySeconds   | `15`          | Initial delay seconds for startup probe                                            |
| image.probes.startup.timeoutSeconds        | `5`           | Timeout seconds for startup probe                                                  |
| image.probes.startup.periodSeconds         | `10`          | Period seconds for startup probe                                                   |
| image.probes.startup.successThreshold      | `1`           | Success threshold for startup probe                                                |
| image.probes.startup.failureThreshold      | `45`          | Failure threshold for startup probe                                                |

### Additional parameters

Additional parameters may be found in the [values.yaml](values.yaml) and dependencies.
See dependent charts for the description of available parameters.
