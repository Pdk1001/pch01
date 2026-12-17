-- PCH01 Local Development Database Schema
-- Runs automatically on postgres container startup
-- Creates all 5 databases + tables for end-to-end testing

-- ============================================
-- Database 1: filler820_production
-- ============================================
CREATE DATABASE filler820_production;
\c filler820_production

CREATE TABLE IF NOT EXISTS production_metrics (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20) NOT NULL DEFAULT 'UNKNOWN',
    rate FLOAT NOT NULL DEFAULT 0.0,
    produced_shift BIGINT NOT NULL DEFAULT 0,
    total_counter BIGINT NOT NULL DEFAULT 0,
    running_seconds INT DEFAULT 0,
    stopped_seconds INT DEFAULT 0,
    efficiency_pct FLOAT DEFAULT 0.0
);

CREATE TABLE IF NOT EXISTS downtime_events (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_seconds INT,
    reason VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================
-- Database 2: filler_rebuilt_production
-- ============================================
CREATE DATABASE filler_rebuilt_production;
\c filler_rebuilt_production

CREATE TABLE IF NOT EXISTS production_metrics (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20) NOT NULL DEFAULT 'UNKNOWN',
    rate FLOAT NOT NULL DEFAULT 0.0,
    produced_shift BIGINT NOT NULL DEFAULT 0,
    total_counter BIGINT NOT NULL DEFAULT 0,
    running_seconds INT DEFAULT 0,
    stopped_seconds INT DEFAULT 0,
    efficiency_pct FLOAT DEFAULT 0.0
);

CREATE TABLE IF NOT EXISTS downtime_events (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_seconds INT,
    reason VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================
-- Database 3: hmps_production
-- ============================================
CREATE DATABASE hmps_production;
\c hmps_production

CREATE TABLE IF NOT EXISTS production_metrics (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20) NOT NULL DEFAULT 'UNKNOWN',
    rate FLOAT NOT NULL DEFAULT 0.0,
    produced_shift BIGINT NOT NULL DEFAULT 0,
    total_counter BIGINT NOT NULL DEFAULT 0,
    running_seconds INT DEFAULT 0,
    stopped_seconds INT DEFAULT 0,
    efficiency_pct FLOAT DEFAULT 0.0
);

CREATE TABLE IF NOT EXISTS downtime_events (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_seconds INT,
    reason VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================
-- Database 4: pch01_production (VP1/VP2)
-- ============================================
CREATE DATABASE pch01_production;
\c pch01_production

CREATE TABLE IF NOT EXISTS shift_summaries (
    id SERIAL PRIMARY KEY,
    shift_date DATE NOT NULL,
    shift_type VARCHAR(5) NOT NULL DEFAULT 'DAY',
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    produced_count BIGINT DEFAULT 0,
    target_count BIGINT DEFAULT 0,
    uptime_percent FLOAT DEFAULT 0.0,
    downtime_minutes INT DEFAULT 0,
    running_seconds INT DEFAULT 0,
    stopped_seconds INT DEFAULT 0,
    efficiency_pct FLOAT DEFAULT 0.0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(shift_date, shift_type, machine)
);

CREATE TABLE IF NOT EXISTS downtime_events (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_seconds INT,
    reason VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================
-- Database 5: pch01_downtime
-- ============================================
CREATE DATABASE pch01_downtime;
\c pch01_downtime

CREATE TABLE IF NOT EXISTS downtime_log (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    incident_type VARCHAR(50),
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_minutes INT,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================
-- Back to main database for grants
-- ============================================
\c postgres

-- Grant permissions (adjust username if needed)
GRANT ALL PRIVILEGES ON DATABASE filler820_production TO pch01_user;
GRANT ALL PRIVILEGES ON DATABASE filler_rebuilt_production TO pch01_user;
GRANT ALL PRIVILEGES ON DATABASE hmps_production TO pch01_user;
GRANT ALL PRIVILEGES ON DATABASE pch01_production TO pch01_user;
GRANT ALL PRIVILEGES ON DATABASE pch01_downtime TO pch01_user;

-- Grant schema permissions
\c filler820_production
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO pch01_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO pch01_user;

\c filler_rebuilt_production
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO pch01_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO pch01_user;

\c hmps_production
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO pch01_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO pch01_user;

\c pch01_production
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO pch01_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO pch01_user;

\c pch01_downtime
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO pch01_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO pch01_user;
