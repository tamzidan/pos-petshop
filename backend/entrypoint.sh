#!/bin/sh

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"

echo "Waiting for database at ${DB_HOST}:${DB_PORT}..."
MAX_RETRIES=30
COUNT=0

while ! nc -z "$DB_HOST" "$DB_PORT" 2>/dev/null; do
    COUNT=$((COUNT + 1))
    if [ "$COUNT" -ge "$MAX_RETRIES" ]; then
        echo "ERROR: Cannot reach database at ${DB_HOST}:${DB_PORT} after ${MAX_RETRIES} retries."
        echo "Make sure DB_HOST and DB_PORT environment variables are set correctly."
        exit 1
    fi
    echo "Database not ready (attempt ${COUNT}/${MAX_RETRIES}), retrying in 2s..."
    sleep 2
done

echo "Database is ready! Starting Air hot-reload..."
exec air -c .air.toml
