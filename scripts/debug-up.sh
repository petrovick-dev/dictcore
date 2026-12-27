#!/usr/bin/env bash

set -euo pipefail

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
project_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)

cd "$project_dir"

dictcore_version=$(git describe --tags --always --dirty 2>/dev/null || printf 'dev')

# Compose selects the command. Air rebuilds the debug binary and restarts
# Delve whenever a watched source or configuration file changes.
debug_command="air -c .air.toml"
if ! DICTCORE_VERSION="$dictcore_version" DICTCORE_COMMAND="$debug_command" docker compose up -d --wait --wait-timeout 90 dictcore; then
	docker compose logs --tail=30 dictcore >&2
	exit 1
fi

curl --noproxy '*' -fsS --max-time 5 -o /dev/null http://127.0.0.1:8080/cars
