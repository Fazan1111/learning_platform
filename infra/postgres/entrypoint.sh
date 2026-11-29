#!/bin/sh
set -eu

# The official image requires an administrator password to initialize an empty volume.
POSTGRES_PASSWORD=$(od -An -N32 -v -tx1 /dev/urandom | tr -d '[:space:]')
if [ "${#POSTGRES_PASSWORD}" -ne 64 ]; then
  echo "Could not generate a PostgreSQL administrator password" >&2
  exit 1
fi
export POSTGRES_PASSWORD

exec docker-entrypoint.sh "$@"
