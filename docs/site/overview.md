---
sidebar_position: 1
---

# X.509 Compliance Provider

The X.509 Compliance Provider checks X.509 certificates against rules. The rules come from public standards and policies, and four more rules check your own requirements for algorithms and key sizes. The platform decides from the results whether a certificate is compliant.

## How it works

| Term | Meaning |
|---|---|
| Rule | One condition that a certificate must meet, for example that it has a subject key identifier |
| Group | The rules of one standard or policy, for example RFC 5280 |
| [`Compliance Profile`](https://docs.otilm.com/docs/certificate-key/concept-design/core-components/compliance-profile) | The rules and groups that you select in the platform. You associate it with an `RA Profile` |

For a compliance check, the platform sends the certificate and the selected rules to the connector. The connector evaluates each rule and returns a result for it. The [rules page](rules.md) lists the groups and explains the rules that have settings.

The connector stores nothing and connects to no other system. It evaluates most rules with [ZLint](https://github.com/zmap/zlint), an open source certificate linter.

## What it does not do

- **It does not check certificate requests or keys.** The rules apply to issued X.509 certificates only.
- **It does not validate a certificate.** It does not check the signature, the chain, the revocation status or whether the certificate has expired. The platform does this in the certificate validation.
- **It does not change its rules at runtime.** The rules are part of the connector and change only with a new version. For other conditions, create an internal rule in the platform.

## Interface

The connector implements version 1 of the [Compliance Provider](https://docs.otilm.com/docs/certificate-key/connectors/provider-interfaces/compliance-provider) interface with the kind `x509`.

## Where to start

1. [Deploy the connector](deployment/index.md).
2. [Check a first certificate](integration-guide.md).
