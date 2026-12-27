DICTCORE_VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || printf 'dev')

.PHONY: build down setup up debug logs

build:
	DICTCORE_VERSION=$(DICTCORE_VERSION) docker compose build

down:
	docker compose down

setup:
	./scripts/setup.sh

up: down
	docker compose up -d --wait --wait-timeout 90

debug:
	./scripts/debug-up.sh

logs:
	docker compose logs --tail=10 -f dictcore
