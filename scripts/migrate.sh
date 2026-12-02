#!/bin/sh

set -eu

cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
    printf '%s\n' 'Missing .env. Copy .env.example to .env first.' >&2
    exit 1
fi

set -a
. ./.env
set +a

: "${DATABASE_URL:?DATABASE_URL must be set and nonempty}"

exec migrate \
    -path ./migrations \
    -database "$DATABASE_URL" \
    "$@"