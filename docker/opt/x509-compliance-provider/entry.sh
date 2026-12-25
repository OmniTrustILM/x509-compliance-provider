#!/bin/sh

appHome="/opt/x509-compliance-provider"
source ${appHome}/static-functions

log "INFO" "Launching X.509 Compliance Provider"
./appbin

#exec "$@"