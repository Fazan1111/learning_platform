#!/bin/sh
set -eu

# psql quotes the environment values as SQL literals using :'variable'.
psql --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --set ON_ERROR_STOP=1 <<'SQL'
\getenv app_password DB_PASSWORD
CREATE ROLE aipath_app LOGIN PASSWORD :'app_password';
ALTER DATABASE aipath OWNER TO aipath_app;
REVOKE ALL ON DATABASE aipath FROM PUBLIC;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
ALTER SCHEMA public OWNER TO aipath_app;
SQL
