#!/usr/bin/env bash

set -euo pipefail

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
project_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)

cd "$project_dir"

# Compose selects the command. Only config.json is passed to the application.
debug_command="dlv debug --headless --listen=:40000 --api-version=2 --accept-multiclient --continue --output=/tmp/dictcore-debug ./cmd/dictcore -- ./config.json"
if ! DICTCORE_COMMAND="$debug_command" docker compose up -d --wait --wait-timeout 90 dictcore; then
	docker compose logs --tail=30 dictcore >&2
	exit 1
fi

curl --noproxy '*' -fsS --max-time 5 -o /dev/null http://127.0.0.1:8080/cars
