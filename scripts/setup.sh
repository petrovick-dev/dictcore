#!/usr/bin/env bash

set -euo pipefail
umask 077

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
project_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)
config_file="$project_dir/config.json"
example_file="$project_dir/config.example.json"

if [ -L "$config_file" ] || { [ -e "$config_file" ] && [ ! -f "$config_file" ]; }; then
	printf 'error: config.json must be a regular file\n' >&2
	exit 1
fi

if [ ! -f "$config_file" ]; then
	cp "$example_file" "$config_file"
	printf 'created config.json from config.example.json; set your local MySQL credentials\n'
else
	printf 'using existing config.json\n'
fi

docker compose -f "$project_dir/docker-compose.yml" config --quiet
if ! docker network inspect shared-network >/dev/null 2>&1; then
	printf 'error: start shared-services to provide the shared-network Docker network\n' >&2
	exit 1
fi
