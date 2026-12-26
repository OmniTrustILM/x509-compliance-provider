---
sidebar_position: 4
---

# Rules and groups

The connector has 291 rules. 287 of them belong to a group, and four have settings and belong to no group.

## Groups

If you add a group to a `Compliance Profile`, all its rules apply. You can also add single rules of a group.

| Group | Rules | Source |
|---|---|---|
| Apple's CT Policy | 3 | https://support.apple.com/en-us/HT205280 |
| Mozilla's PKI Policy | 10 | https://www.mozilla.org/en-US/about/governance/policies/security-group/certs/policy/ |
| ETSI ESI | 11 | https://www.etsi.org/committee/esi |
| CAB - Baseline Requirements | 123 | https://cabforum.org/baseline-requirements-documents/ |
| CAB - Extended Validity Guidelines | 9 | https://cabforum.org/extended-validation/ |
| ZLint Community Guidelines | 21 | https://github.com/zmap/zlint/blob/master/CONTRIBUTING.md |
| RFC 5280 | 108 | https://datatracker.ietf.org/doc/html/rfc5280 |
| RFC 5480 | 1 | https://datatracker.ietf.org/doc/html/rfc5480 |
| RFC 5891 | 1 | https://datatracker.ietf.org/doc/html/rfc5891 |

Choose the groups that fit your certificates. The groups of the CA/Browser Forum (`CAB`), Apple and Mozilla describe publicly trusted certificates. Certificates of a private certificate authority often fail them, for example because of a longer validity.

The platform shows the name and the description of each rule. The first letter of the name tells how serious ZLint considers a finding:

| Name starts with | Meaning |
|---|---|
| `e_` | Error: the certificate breaks a requirement |
| `w_` | Warning: the certificate does not follow a recommendation |
| `n_` | Notice: something to look at |
| `cus_` | A [rule with settings](#rules-with-settings) |

The platform does not make this difference: a warning or a notice also makes the certificate `Not Compliant`.

## Results

| Result of a rule | Meaning |
|---|---|
| `Compliant` | The certificate meets the rule |
| `Not Compliant` | The certificate does not meet the rule, or the connector could not evaluate it |
| `Not Applicable` | The rule does not concern this certificate. For example, a rule for CA certificates does not apply to a server certificate |
| `Not Available` | The connector has no such rule, for example because a new version removed it |

The platform calculates the status of the certificate from all rules, including the rules of other connectors:

1. `Not Compliant`, if at least one rule is `Not Compliant` or `Not Available`.
2. Otherwise `Not Applicable`, if at least one rule is `Not Applicable`.
3. Otherwise `Compliant`.

A group nearly always has rules that do not apply to a certificate. **With a group, a certificate without any finding is therefore usually shown as `Not Applicable`, not as `Compliant`.** To see `Compliant`, add only the single rules that apply to your certificates.

## Rules with settings

You enter the settings when you add the rule to the `Compliance Profile`.

| Rule | Settings | Conditions |
|---|---|---|
| `cus_key_length` | Key length in bits | `Equals`, `NotEquals`, `Greater`, `Lesser` |
| `cus_public_key_algorithm` | Public key algorithm: `RSA`, `DSA` or `ECDSA` | `Equals`, `NotEquals` |
| `cus_signature_algorithm` | Signature algorithm, for example `SHA256WITHRSA` | `Equals`, `NotEquals` |
| `cus_elliptic_curve` | Do not use this rule, see below | |

### Key length

`Greater` and `Lesser` include the value itself. To require at least 2048 bits, select `Greater` and enter `2048`.

The rule does not look at the algorithm. An ECDSA key with 256 bits fails a rule that requires 2048 bits, so use separate `Compliance Profiles` for RSA and ECDSA certificates.

### Public key algorithm

Select exactly one algorithm. The form accepts several, but the connector uses only the first one.

### Signature algorithm

The rule does not recognize signatures with SHA-224, RSA-PSS or Ed25519. With `Equals`, such a certificate always fails, whichever algorithm you select. With `NotEquals`, it always passes.

### Elliptic curve

In this version, `cus_elliptic_curve` fails for every certificate, whichever curve you select. Do not add it to a `Compliance Profile`.
