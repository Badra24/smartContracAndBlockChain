#!/bin/bash
# Script to setup local database for Blockchain Payment App

DB_NAME="blockchain_payment"
SCHEMA_FILE="../internal/adapters/storage/schema.sql"

# Check if psql is installed
if ! command -v psql &> /dev/null; then
    echo "Error: psql is not installed or not in PATH."
    exit 1
fi

echo "Creating database '$DB_NAME'..."
# Drop if exists to ensure clean slate (Optional, maybe dangerous? Safe for dev)
dropdb --if-exists $DB_NAME
createdb $DB_NAME

echo "Applying schema from $SCHEMA_FILE..."
psql -d $DB_NAME -f $SCHEMA_FILE

echo "Database setup complete!"
