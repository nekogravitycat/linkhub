#!/bin/bash
set -e

# Runs once, when the Postgres data directory is first initialized.
# The schema itself is NOT created here: the API applies the migrations in
# backend/migrations on startup, and the integration tests apply them to the
# test database in TestMain.

echo "Starting custom database initialization..."

# Create the Test Database if it does not exist
if [ -n "$POSTGRES_TEST_DB" ]; then
  echo "Creating database: $POSTGRES_TEST_DB"
  psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    SELECT 'CREATE DATABASE $POSTGRES_TEST_DB'
    WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = '$POSTGRES_TEST_DB')\gexec
EOSQL
else
  # Warn if POSTGRES_TEST_DB is not set
  # Skip test database creation
  echo "----------------------------------------------------------------"
  echo "WARNING: POSTGRES_TEST_DB environment variable is not set!"
  echo "         Skipping test database creation."
  echo "----------------------------------------------------------------"
fi

echo "Custom database initialization finished."
