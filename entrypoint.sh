#!/bin/sh
set -e

DB_URL="postgres://${POSTGRES_USERNAME}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:5432/${POSTGRES_DATABASE}?sslmode=disable"

echo "Waiting for DB at ${POSTGRES_HOST}:5432 ..."
until nc -z ${POSTGRES_HOST} 5432; do
    sleep 1
done

echo "Running migrations"
migrate -path ./migrations -database "${DB_URL}" up || true

./server