-- Create the PCH01 production database on 10.109.10.11
-- Mirrors the proven pch01_downtime setup (same owner, same pch01_dt grants).
-- Run this in psql as the postgres SUPERUSER:
--   psql -U postgres -h localhost -d postgres -f create_pch01_production_db.sql

CREATE DATABASE pch01_production
    OWNER postgres
    ENCODING 'UTF8'
    LC_COLLATE 'English_United States.1252'
    LC_CTYPE 'English_United States.1252'
    TEMPLATE template0;

-- Grant connect to the existing application user
GRANT CONNECT ON DATABASE pch01_production TO pch01_dt;

-- Switch to the new database
\c pch01_production

-- Schema access. pch01_monitor creates its own tables on first run as pch01_dt,
-- so it needs CREATE + USAGE on the public schema.
CREATE SCHEMA IF NOT EXISTS public AUTHORIZATION postgres;
GRANT USAGE, CREATE ON SCHEMA public TO pch01_dt;

-- Default privileges: pch01_dt can read/write all future tables/sequences created by postgres.
-- (pch01_monitor creates its own tables on first run; these grants let it do so.)
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO pch01_dt;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO pch01_dt;

-- Also grant on the tables in case they are created by postgres-owned migrations
GRANT ALL ON ALL TABLES IN SCHEMA public TO pch01_dt;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO pch01_dt;
