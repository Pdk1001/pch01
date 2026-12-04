-- Water Utilities History Schema
-- PostgreSQL 15 migration for PCH01 water consumption tracking
-- Created: 2026-11-03
-- Status: Ready for implementation

-- ============================================
-- Database: water_utilities_production
-- ============================================

CREATE DATABASE water_utilities_production;

-- Connect to the new database
\c water_utilities_production

-- ============================================
-- Table 1: hourly_samples
-- Raw readings from PLC, stored every 1-5 minutes
-- ============================================

CREATE TABLE hourly_samples (
    id SERIAL PRIMARY KEY,
    read_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    plc_timestamp TIMESTAMPTZ,
    flow_rate_lph FLOAT NOT NULL DEFAULT 0.0,
    liters_since_midnight FLOAT NOT NULL DEFAULT 0.0,
    pulse_count BIGINT NOT NULL DEFAULT 0,
    pulse_input_state BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Index for time-range queries
    CONSTRAINT unique_plc_timestamp UNIQUE (plc_timestamp)
);

CREATE INDEX idx_hourly_read_at ON hourly_samples(read_at DESC);
CREATE INDEX idx_hourly_plc_timestamp ON hourly_samples(plc_timestamp DESC);
CREATE INDEX idx_hourly_date ON hourly_samples(DATE(read_at));

-- ============================================
-- Table 2: daily_totals
-- Aggregated consumption by calendar day
-- ============================================

CREATE TABLE daily_totals (
    id SERIAL PRIMARY KEY,
    reading_date DATE NOT NULL,
    total_liters FLOAT NOT NULL DEFAULT 0.0,
    pulse_count BIGINT NOT NULL DEFAULT 0,
    sample_count INT NOT NULL DEFAULT 0,
    min_flow_rate_lph FLOAT,
    max_flow_rate_lph FLOAT,
    avg_flow_rate_lph FLOAT,
    water_cost_usd FLOAT DEFAULT 0.0,
    notes TEXT,
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT unique_daily_date UNIQUE (reading_date)
);

CREATE INDEX idx_daily_date ON daily_totals(reading_date DESC);
CREATE INDEX idx_daily_updated_at ON daily_totals(updated_at DESC);

-- ============================================
-- Table 3: weekly_totals
-- Aggregated consumption by ISO week
-- ============================================

CREATE TABLE weekly_totals (
    id SERIAL PRIMARY KEY,
    week_start DATE NOT NULL,
    week_end DATE NOT NULL,
    total_liters FLOAT NOT NULL DEFAULT 0.0,
    pulse_count BIGINT NOT NULL DEFAULT 0,
    day_count INT NOT NULL DEFAULT 0,
    avg_daily_liters FLOAT,
    water_cost_usd FLOAT DEFAULT 0.0,
    notes TEXT,
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT unique_week_start UNIQUE (week_start)
);

CREATE INDEX idx_weekly_start ON weekly_totals(week_start DESC);
CREATE INDEX idx_weekly_updated_at ON weekly_totals(updated_at DESC);

-- ============================================
-- Table 4: monthly_totals
-- Aggregated consumption by calendar month
-- ============================================

CREATE TABLE monthly_totals (
    id SERIAL PRIMARY KEY,
    year_month DATE NOT NULL,
    month_start DATE NOT NULL,
    month_end DATE NOT NULL,
    total_liters FLOAT NOT NULL DEFAULT 0.0,
    pulse_count BIGINT NOT NULL DEFAULT 0,
    day_count INT NOT NULL DEFAULT 0,
    avg_daily_liters FLOAT,
    water_cost_usd FLOAT DEFAULT 0.0,
    notes TEXT,
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT unique_year_month UNIQUE (year_month)
);

CREATE INDEX idx_monthly_date ON monthly_totals(year_month DESC);
CREATE INDEX idx_monthly_updated_at ON monthly_totals(updated_at DESC);

-- ============================================
-- Table 5: anomalies
-- Flags unusual patterns (no flow when expected, spike, etc.)
-- ============================================

CREATE TABLE anomalies (
    id SERIAL PRIMARY KEY,
    detected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    anomaly_type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL DEFAULT 'INFO',
    description TEXT,
    value_observed FLOAT,
    value_expected FLOAT,
    duration_minutes INT,
    resolved BOOLEAN NOT NULL DEFAULT FALSE,
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_anomalies_detected_at ON anomalies(detected_at DESC);
CREATE INDEX idx_anomalies_type ON anomalies(anomaly_type, resolved);

-- ============================================
-- Table 6: calibration_log
-- Records scale factor and pulse-to-liter conversions
-- ============================================

CREATE TABLE calibration_log (
    id SERIAL PRIMARY KEY,
    calibrated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    pulse_to_liter_scale FLOAT NOT NULL,
    description TEXT,
    applied_by VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_calibration_at ON calibration_log(calibrated_at DESC);

-- ============================================
-- Table 7: configuration
-- System settings for water utilities
-- ============================================

CREATE TABLE configuration (
    id SERIAL PRIMARY KEY,
    config_key VARCHAR(100) NOT NULL UNIQUE,
    config_value TEXT NOT NULL,
    description TEXT,
    data_type VARCHAR(20) NOT NULL DEFAULT 'string',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed configuration defaults
INSERT INTO configuration (config_key, config_value, description, data_type)
VALUES 
    ('plc_ip', '10.109.99.100', 'MN02 Water PLC IP address', 'string'),
    ('pulse_to_liter_scale', '1.0', 'Conversion factor: liters per pulse', 'float'),
    ('flow_rate_warning_lph', '500.0', 'Alert if flow rate exceeds this', 'float'),
    ('flow_rate_critical_lph', '1000.0', 'Critical alert if flow rate exceeds this', 'float'),
    ('sampling_interval_seconds', '300', 'How often to store hourly samples', 'integer'),
    ('aggregation_hour_utc', '0', 'Hour (UTC) when daily aggregation runs', 'integer'),
    ('water_cost_per_cubic_meter', '8.50', 'Cost calculation in USD', 'float'),
    ('enable_anomaly_detection', 'true', 'Automatically flag unusual patterns', 'boolean')
ON CONFLICT (config_key) DO UPDATE
SET config_value = EXCLUDED.config_value;

-- ============================================
-- Permissions
-- ============================================

GRANT ALL PRIVILEGES ON DATABASE water_utilities_production TO pch01_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO pch01_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO pch01_user;

-- Allow pch01_user to execute functions
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO pch01_user;

-- ============================================
-- Seed Initial Data
-- ============================================

-- Insert today's baseline (for testing)
INSERT INTO daily_totals (reading_date, total_liters, pulse_count, sample_count, avg_flow_rate_lph)
VALUES (CURRENT_DATE, 0.0, 0, 0, 0.0)
ON CONFLICT (reading_date) DO NOTHING;

-- ============================================
-- End of Schema Migration
-- ============================================
