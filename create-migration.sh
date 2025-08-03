#!/bin/bash

MIGRATIONS_DIR="src/config/database/migrations"

mkdir -p $MIGRATIONS_DIR

TIMESTAMP=$(date +%s%3N)

NAME=$1
if [ -z "$NAME" ]; then
  NAME="new_migration"
fi

FILENAME="${TIMESTAMP}_${NAME}.sql"
FILEPATH="${MIGRATIONS_DIR}/${FILENAME}"

touch "$FILEPATH"

echo "Created migration: $FILEPATH"
