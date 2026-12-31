---
sidebar_position: 2
---

# Deployment

The connector is one container. It needs no database, no Secret and no access to other systems.

## Before you begin

You need:

- the platform in version 2.20.0 or later
- a namespace in Kubernetes; the examples use `ilm`

The image and the chart are public, so you need no registry account.

## Deploy the connector

| | [Helm](helm.md) | [Kubernetes Operator](operator.md) |
|---|---|---|
| Network access | You switch on a NetworkPolicy in the values | The operator creates a NetworkPolicy |
| Requires | Helm 3.8 or later | Kubernetes Operator 1.1.0 or later |

With Helm, you register the connector in the platform by hand, or let the chart do it. With the Kubernetes Operator, you register it by hand.

### As part of the platform chart

If you install the platform with its Helm chart, you can deploy the connector with it:

1. Add this to the values of the platform, with the name of the Helm release of the platform instead of `<PLATFORM_RELEASE>`:

   ```yaml
   x509ComplianceProvider:
     enabled: true
     networkPolicy:
       enabled: true
       ingress:
         - podSelector:
             matchLabels:
               app.kubernetes.io/name: platform-core
         - podSelector:
             matchLabels:
               batch.kubernetes.io/job-name: <PLATFORM_RELEASE>-register-connectors-job
         - podSelector:
             matchLabels:
               app.kubernetes.io/component: test-connection
   ```

   The policy [restricts the network access](helm.md#1-restrict-network-access) to ILM Core, to the job that registers the connectors, and to the pod that `helm test` starts.

   **Platform chart 2.21.0 ignores `networkPolicy`**, because it installs a version of the connector before 1.4.0. With this platform chart, create a NetworkPolicy of your own before you continue. It must select the pods with the label `app.kubernetes.io/name: x509-compliance-provider` and admit only the three sources above, on port 8080.

2. Install or upgrade the platform.
3. In the platform, approve the connector `X509-Compliance-Provider`. If it does not exist, [register it](helm.md#4-register-the-connector).

## Sizing

<!-- ilm:sizing -->

Neither method sets resource requests by default. If your cluster needs them, request 30m CPU and 40M memory for each replica: with Helm in `image.resources`, with the Kubernetes Operator in `spec.resources`.
