---
sidebar_position: 3
---

# Integration guide

Check the certificates of an `RA Profile` against the rules of the connector.

## Before you begin

You need:

- the connector, [deployed](deployment/index.md) and registered
- an `RA Profile` with at least one issued X.509 certificate

## 1. Create the compliance profile

1. In the platform, open **Compliance Profiles** and create a profile, for example `minimum-key-size`.
2. Open the profile and go to **Available Rules & Groups**.
3. Select **Provider** as the **Rules Source**, then your connector and the kind `x509`.
4. Add the rule `cus_key_length` with these settings:

   | Setting | Value |
   |---|---|
   | Condition | `Greater` |
   | Key Length | `2048` |

Now a certificate whose key has fewer than 2048 bits is not compliant. This value is meant for RSA. For ECDSA certificates, enter `256`.

## 2. Associate it with the RA profile

In **Associations** of the `Compliance Profile`, add your `RA Profile`.

From now on, the platform checks each new certificate of this `RA Profile`.

## 3. Check the existing certificates

Select **Check Compliance** in the `Compliance Profile`. The check runs in the background.

Then open a certificate of the `RA Profile`. **Compliance Status** shows the status of the certificate and the rules that it did not meet. With an RSA key of 2048 bits or more, the status is `Compliant`, if no other `Compliance Profile` applies to the certificate.

If you see another status, read [Troubleshooting](troubleshooting.md#a-certificate-has-an-unexpected-status).

## 4. Add the rules of a standard

Add more rules in the same way. Two things to know before you add a complete group:

- Choose a group that fits your certificates. [Rules and groups](rules.md#groups) lists them.
- With a group, a certificate without any finding usually has the status `Not Applicable`. [Results](rules.md#results) explains why.

## Change the compliance profile later

After you add a rule, select **Check Compliance** in the `Compliance Profile`.

After you remove a rule, select **Check Compliance** in the `RA Profile` or in the certificate instead. A check from the `Compliance Profile` keeps the old results of the removed rule.
