#!/usr/bin/env bash

set -euo pipefail

dictcore_version=${DICTCORE_VERSION:-dev}
exec go build \
	-gcflags='all=-N -l' \
	-ldflags="-X main.version=${dictcore_version}" \
	-o /tmp/dictcore-air/dictcore-debug \
	./cmd/dictcore
