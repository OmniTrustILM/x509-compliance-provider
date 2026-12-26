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
| Network access | You restrict it with a NetworkPolicy | The operator creates a NetworkPolicy |
| Requires | Helm 3.8 or later | Kubernetes Operator 1.1.0 or later |

With both methods, you register the connector in the platform by hand.

### As part of the platform chart

If you install the platform with its Helm chart, you can deploy the connector with it:

1. If you [restrict the network access](helm.md#1-restrict-network-access), also admit the job that registers the connectors, with this entry under `from`:

   ```yaml
   - podSelector:
       matchLabels:
         batch.kubernetes.io/job-name: <PLATFORM_RELEASE>-register-connectors-job
   ```

   Replace `<PLATFORM_RELEASE>` with the name of the Helm release of the platform.
2. Add this to the values of the platform, and install or upgrade it:

   ```yaml
   x509ComplianceProvider:
     enabled: true
   ```

3. In the platform, approve the connector `X509-Compliance-Provider`. If it does not exist, [register it](helm.md#4-register-the-connector).

## Sizing

<!-- ilm:sizing -->

Neither method sets resource requests by default. If your cluster needs them, request 30m CPU and 40M memory for each replica: with Helm in `image.resources`, with the Kubernetes Operator in `spec.resources`.
