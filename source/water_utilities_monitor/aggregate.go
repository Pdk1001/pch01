package main

import (
	"fmt"
	"time"
)

// aggregate rolls PLC snapshots into daily, weekly, and monthly totals.
// liters_since_midnight is a daily accumulator, so a day's consumption is the
// maximum snapshot for that plant-local date, not the sum of samples.
func (s *Service) aggregate() error {
	if err := s.aggregateDaily(); err != nil {
		return err
	}
	if err := s.aggregateWeekly(); err != nil {
		return err
	}
	if err := s.aggregateMonthly(); err != nil {
		return err
	}

	s.mu.Lock()
	s.lastAggregated = time.Now()
	s.lastAggError = ""
	s.mu.Unlock()
	s.logger.Println("Aggregated daily, weekly, and monthly totals")
	return nil
}

func (s *Service) aggregateDaily() error {
	_, err := s.db.Exec(`
		INSERT INTO daily_totals (
			reading_date, total_liters, pulse_count, sample_count,
			min_flow_rate_lph, max_flow_rate_lph, avg_flow_rate_lph,
			water_cost_usd, notes, calculated_at, updated_at
		)
		SELECT
			(read_at AT TIME ZONE 'Africa/Johannesburg')::date,
			MAX(liters_since_midnight),
			GREATEST(MAX(pulse_count) - MIN(pulse_count), 0),
			COUNT(*)::int,
			MIN(flow_rate_lph),
			MAX(flow_rate_lph),
			AVG(flow_rate_lph),
			(MAX(liters_since_midnight) / 1000.0) * COALESCE((
				SELECT NULLIF(config_value, '')::float
				FROM configuration
				WHERE config_key = 'water_cost_per_cubic_meter'
			), 8.50),
			'Rolled up from hourly_samples using max daily liters and pulse delta',
			NOW(),
			NOW()
		FROM hourly_samples
		GROUP BY 1
		ON CONFLICT (reading_date) DO UPDATE SET
			total_liters = EXCLUDED.total_liters,
			pulse_count = EXCLUDED.pulse_count,
			sample_count = EXCLUDED.sample_count,
			min_flow_rate_lph = EXCLUDED.min_flow_rate_lph,
			max_flow_rate_lph = EXCLUDED.max_flow_rate_lph,
			avg_flow_rate_lph = EXCLUDED.avg_flow_rate_lph,
			water_cost_usd = EXCLUDED.water_cost_usd,
			notes = EXCLUDED.notes,
			updated_at = NOW()
	`)
	if err != nil {
		return fmt.Errorf("daily aggregation: %w", err)
	}
	return nil
}

func (s *Service) aggregateWeekly() error {
	_, err := s.db.Exec(`
		INSERT INTO weekly_totals (
			week_start, week_end, total_liters, pulse_count, day_count,
			avg_daily_liters, water_cost_usd, notes, calculated_at, updated_at
		)
		SELECT
			date_trunc('week', reading_date::timestamp)::date,
			(date_trunc('week', reading_date::timestamp)::date + 6),
			SUM(total_liters),
			SUM(pulse_count),
			COUNT(*)::int,
			AVG(total_liters),
			SUM(water_cost_usd),
			'Rolled up from daily_totals',
			NOW(),
			NOW()
		FROM daily_totals
		WHERE sample_count > 0
		GROUP BY 1, 2
		ON CONFLICT (week_start) DO UPDATE SET
			week_end = EXCLUDED.week_end,
			total_liters = EXCLUDED.total_liters,
			pulse_count = EXCLUDED.pulse_count,
			day_count = EXCLUDED.day_count,
			avg_daily_liters = EXCLUDED.avg_daily_liters,
			water_cost_usd = EXCLUDED.water_cost_usd,
			notes = EXCLUDED.notes,
			updated_at = NOW()
	`)
	if err != nil {
		return fmt.Errorf("weekly aggregation: %w", err)
	}
	return nil
}

func (s *Service) aggregateMonthly() error {
	_, err := s.db.Exec(`
		INSERT INTO monthly_totals (
			year_month, month_start, month_end, total_liters, pulse_count, day_count,
			avg_daily_liters, water_cost_usd, notes, calculated_at, updated_at
		)
		SELECT
			date_trunc('month', reading_date::timestamp)::date,
			date_trunc('month', reading_date::timestamp)::date,
			(date_trunc('month', reading_date::timestamp) + INTERVAL '1 month - 1 day')::date,
			SUM(total_liters),
			SUM(pulse_count),
			COUNT(*)::int,
			AVG(total_liters),
			SUM(water_cost_usd),
			'Rolled up from daily_totals',
			NOW(),
			NOW()
		FROM daily_totals
		WHERE sample_count > 0
		GROUP BY 1, 2, 3
		ON CONFLICT (year_month) DO UPDATE SET
			month_start = EXCLUDED.month_start,
			month_end = EXCLUDED.month_end,
			total_liters = EXCLUDED.total_liters,
			pulse_count = EXCLUDED.pulse_count,
			day_count = EXCLUDED.day_count,
			avg_daily_liters = EXCLUDED.avg_daily_liters,
			water_cost_usd = EXCLUDED.water_cost_usd,
			notes = EXCLUDED.notes,
			updated_at = NOW()
	`)
	if err != nil {
		return fmt.Errorf("monthly aggregation: %w", err)
	}
	return nil
}

func (s *Service) aggregationLoop() {
	if err := s.aggregate(); err != nil {
		s.recordAggError(err)
	}

	interval := time.Duration(s.config.Polling.AggregationInterval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	s.logger.Printf("Aggregation loop started (interval: %v)", interval)

	for range ticker.C {
		if err := s.aggregate(); err != nil {
			s.recordAggError(err)
		}
	}
}

func (s *Service) recordAggError(err error) {
	s.mu.Lock()
	s.lastAggError = err.Error()
	s.mu.Unlock()
	s.logger.Printf("ERROR aggregating: %v", err)
}
