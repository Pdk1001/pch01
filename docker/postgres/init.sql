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

-- Seed initial data for testing
INSERT INTO production_metrics 
(status, rate, produced_shift, total_counter, running_seconds, stopped_seconds, efficiency_pct)
VALUES 
('RUNNING', 48.5, 2340, 125000, 480, 20, 92.3),
('RUNNING', 48.5, 2340, 125000, 480, 20, 92.3),
('RUNNING', 48.5, 2340, 125000, 480, 20, 92.3);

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

-- Seed initial data
INSERT INTO production_metrics 
(status, rate, produced_shift, total_counter, running_seconds, stopped_seconds, efficiency_pct)
VALUES 
('RUNNING', 52.1, 2510, 132500, 500, 10, 94.7);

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

-- Seed initial data
INSERT INTO production_metrics 
(status, rate, produced_shift, total_counter, running_seconds, stopped_seconds, efficiency_pct)
VALUES 
('STOPPED', 0.0, 1840, 98700, 420, 60, 75.8);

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

-- Seed VP1 data (pouches/min)
INSERT INTO shift_summaries 
(shift_date, shift_type, machine, started_at, ended_at, produced_count, target_count, running_seconds, stopped_seconds, efficiency_pct)
VALUES 
(CURRENT_DATE, 'DAY', 'vp1', CURRENT_TIMESTAMP - INTERVAL '9 hours', CURRENT_TIMESTAMP, 1695, 2000, 27000, 3000, 85.3),
(CURRENT_DATE, 'DAY', 'vp2', CURRENT_TIMESTAMP - INTERVAL '9 hours', CURRENT_TIMESTAMP, 1620, 2000, 25200, 3600, 80.1);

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
