-- Create the PCH01 downtime database and user on 10.109.10.11
-- Run this in psql as postgres superuser

CREATE DATABASE pch01_downtime
    OWNER postgres
    ENCODING 'UTF8'
    LC_COLLATE 'English_United States.1252'
    LC_CTYPE 'English_United States.1252'
    TEMPLATE template0;

-- Application user
CREATE USER pch01_dt WITH PASSWORD '<SET_STRONG_PASSWORD>' LOGIN;

-- Grant connect
GRANT CONNECT ON DATABASE pch01_downtime TO pch01_dt;

-- Switch to the new database
\c pch01_downtime

-- Create schema and grant usage
CREATE SCHEMA IF NOT EXISTS public AUTHORIZATION postgres;
GRANT USAGE ON SCHEMA public TO pch01_dt;

-- Default privileges: pch01_dt can read/write all future tables/sequences created by postgres
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO pch01_dt;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO pch01_dt;
