# syntax=docker/dockerfile
# Install golang

# Build Stage
FROM golang:1.27-alpine3.25 AS builder

ENV WRK_DIR /app

# Copy the contents to /app
COPY . $WRK_DIR

# Set working directory
WORKDIR $WRK_DIR

# Toggle CGO based on your app requirement. CGO_ENABLED=1 for enabling CGO
RUN CGO_ENABLED=0 go build -ldflags '-s -w -extldflags "-static"' -o $WRK_DIR/appbin $WRK_DIR

COPY docker /app/docker

#
# Run Stage
#
FROM alpine:3.25

LABEL org.opencontainers.image.authors="ILM <ilm@omnitrust.com>"

# Pick up Alpine security fixes published after the alpine:3.25 image was built.
# A per-run value stops the build cache replaying an upgrade layer made before those fixes existed.
ARG APK_UPGRADE_RUN
# The connector runs as the non root user x509-compliance-provider.
RUN apk upgrade --no-cache \
    && addgroup --system --gid 10001 x509-compliance-provider \
    && adduser --system --home /opt/x509-compliance-provider --uid 10001 \
        --ingroup x509-compliance-provider x509-compliance-provider

COPY --from=builder /app/docker /
COPY --from=builder /app /opt/x509-compliance-provider

WORKDIR /opt/x509-compliance-provider

ENV SERVER_PORT=8080
ENV LOG_LEVEL=INFO

USER 10001

ENTRYPOINT ["/opt/x509-compliance-provider/entry.sh"]
