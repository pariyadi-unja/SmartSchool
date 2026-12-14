#!/bin/sh
set -e

DATA_DIR="${MINIO_DATA_DIR:-/data}"

if [ "$(id -u)" -eq 0 ]; then
    mkdir -p "$DATA_DIR"
    owner="$(stat -c '%u:%g' "$DATA_DIR")"
    if [ "$owner" != "10001:10001" ]; then
        chown -R 10001:10001 "$DATA_DIR"
    fi
    exec su-exec 10001:10001 minio "$@"
fi

exec minio "$@"
