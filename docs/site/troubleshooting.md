---
sidebar_position: 6
---

# Troubleshooting

## The connector does not start

| Symptom | Cause | Solution |
|---|---|---|
| The log ends with `panic: unrecognized level` | `LOG_LEVEL` has a value that the connector does not know, such as `TRACE` | Set one of the [allowed values](deployment/configuration.md) |
| The pod is in `ImagePullBackOff` | The version does not exist, or the cluster does not reach the registry | Check the image tag and the network access to `hub.omnitrustregistry.com` |

## The platform does not reach the connector

| Symptom | Cause | Solution |
|---|---|---|
| The connector is offline in the platform | The URL is wrong, or a NetworkPolicy blocks ILM Core | Check the URL, and admit the pods of ILM Core |
| The registration fails, although the URL is correct | The version `v2` was selected | Select `v1` |

## A certificate has an unexpected status

| Status | Cause | Solution |
|---|---|---|
| `Not checked` | No check ran yet, or the `Compliance Profile` is not associated with the `RA Profile` of the certificate | Check the association, then select **Check Compliance** |
| `Not Applicable` | No rule failed, but at least one rule does not concern this certificate. This is normal with a group | See [Results](rules.md#results) |
| `Not Compliant`, and the rule is `cus_elliptic_curve` | This rule fails for every certificate | [Remove it](rules.md#elliptic-curve) from the `Compliance Profile`, then select **Check Compliance** in the `RA Profile` |
| `Not Compliant`, and the rule is `cus_public_key_algorithm` | More than one algorithm is selected, and the connector uses only the first | [Select one algorithm](rules.md#public-key-algorithm) |
| `Not Compliant` for an ECDSA certificate, and the rule is `cus_key_length` | The key length is meant for RSA | [Use separate profiles](rules.md#key-length) |
| `Not Compliant`, and the rule is `Not Available` | The connector no longer has this rule | Remove it from the `Compliance Profile`, then select **Check Compliance** in the `RA Profile` |
| `Failed` | The platform could not run the check | Read the message in **Compliance Status**, and check that the connector is online |
