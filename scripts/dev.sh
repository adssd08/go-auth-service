#!/bin/sh

set -eu

cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
    cp .env.example .env
    printf '%s\n' 'Created .env from the local development template.'
fi

set -a
. ./.env
set +a

docker compose up -d --wait

exec go run ./cmd/api