# Postman collection

Try the API of the connector by hand, without the platform: list the rules and groups, and check a certificate.

| File | Content |
|---|---|
| `x509-compliance-provider.postman_collection.json` | The requests, in three folders |
| `x509-compliance-provider.postman_environment.json` | The variables, with a test certificate |

## 1. Start the connector

```sh
docker run -d --rm --name x509-compliance-provider -p 127.0.0.1:8080:8080 \
  hub.omnitrustregistry.com/ilm/x509-compliance-provider:1.3.1
```

To try your own build, use the tag of your image.

## 2. Set the variables

Import both files into Postman and select the environment. The defaults work for the container above.

| Variable | Purpose |
|---|---|
| `connectorUrl` | Address of the connector |
| `certificate` | Certificate to check, in Base64 without line breaks. The default is a self-signed test certificate with an RSA key of 2048 bits. The tests of the collection expect this certificate |

## 3. Run the requests

The folders do not depend on each other. To run everything from the command line, use [newman](https://github.com/postmanlabs/newman):

```sh
npx newman run docs/postman/x509-compliance-provider.postman_collection.json \
  -e docs/postman/x509-compliance-provider.postman_environment.json
```

## 4. Stop the connector

```sh
docker rm -f x509-compliance-provider
```
