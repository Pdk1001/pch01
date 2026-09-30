-- ============================================================================
-- PCH01 Production Monitoring - PostgreSQL Database Creation Script
-- Target: 10.109.10.11:5432
-- Created: 2026-09-28
-- Purpose: Create filler820_production, filler_rebuilt_production, and 
--          hmps_production databases with proper permissions
-- ============================================================================

-- Run as: postgres superuser

-- ============================================================================
-- 1. Create filler820_production database
-- ============================================================================

CREATE DATABASE filler820_production
    WITH
    ENCODING 'UTF8'
    LC_COLLATE 'en_US.UTF-8'
    LC_CTYPE 'en_US.UTF-8'
    TEMPLATE template0
    OWNER postgres;

COMMENT ON DATABASE filler820_production IS 'Filler820 production monitoring - shift summaries and downtime events';

-- Grant connection privileges
GRANT CONNECT ON DATABASE filler820_production TO pch01_dt;
GRANT USAGE ON SCHEMA public TO pch01_dt;
GRANT CREATE ON SCHEMA public TO pch01_dt;

-- Set default privileges so pch01_dt owns new tables
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO pch01_dt;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO pch01_dt;

-- ============================================================================
-- 2. Create filler_rebuilt_production database
-- ============================================================================

CREATE DATABASE filler_rebuilt_production
    WITH
    ENCODING 'UTF8'
    LC_COLLATE 'en_US.UTF-8'
    LC_CTYPE 'en_US.UTF-8'
    TEMPLATE template0
    OWNER postgres;

COMMENT ON DATABASE filler_rebuilt_production IS 'FillerRebuilt production monitoring - shift summaries and downtime events';

-- Grant connection privileges
GRANT CONNECT ON DATABASE filler_rebuilt_production TO pch01_dt;
GRANT USAGE ON SCHEMA public TO pch01_dt;
GRANT CREATE ON SCHEMA public TO pch01_dt;

-- Set default privileges so pch01_dt owns new tables
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO pch01_dt;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO pch01_dt;

-- ============================================================================
-- 3. Create hmps_production database
-- ============================================================================

CREATE DATABASE hmps_production
    WITH
    ENCODING 'UTF8'
    LC_COLLATE 'en_US.UTF-8'
    LC_CTYPE 'en_US.UTF-8'
    TEMPLATE template0
    OWNER postgres;

COMMENT ON DATABASE hmps_production IS 'HMPS production monitoring - shift summaries and downtime events (future monitor service)';

-- Grant connection privileges
GRANT CONNECT ON DATABASE hmps_production TO pch01_dt;
GRANT USAGE ON SCHEMA public TO pch01_dt;
GRANT CREATE ON SCHEMA public TO pch01_dt;

-- Set default privileges so pch01_dt owns new tables
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO pch01_dt;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO pch01_dt;

-- ============================================================================
-- Verification Commands (run after creation)
-- ============================================================================
-- List all databases:
-- \l

-- Connect to filler820_production:
-- \c filler820_production

-- List tables in current database:
-- \dt

-- Verify pch01_dt user permissions:
-- SELECT * FROM information_schema.table_privileges WHERE grantee='pch01_dt';
