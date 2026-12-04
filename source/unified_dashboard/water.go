package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/danomagnum/gologix"
)

// WaterReading is a read-only snapshot of the MN02 water utility tags.
type WaterReading struct {
	PLCIP      string      `json:"plc_ip"`
	ReadAt     time.Time   `json:"read_at"`
	Connected  bool        `json:"connected"`
	Error      string      `json:"error,omitempty"`
	Clock      string      `json:"clock"`
	PulseOn    bool        `json:"pulse_on"`
	RawPulses  int32       `json:"raw_pulses"`
	Daily      Bucket      `json:"daily"`
	Weekly     Bucket      `json:"weekly"`
	Monthly    Bucket      `json:"monthly"`
	Scale      float32     `json:"scale"`
	ElapsedHrs int32       `json:"elapsed_hours"`
	RateLPH    float32     `json:"rate_lph"`
	Warnings   []string    `json:"warnings"`
	Tags       []TagView   `json:"tags"`
	Lines      []MixerLine `json:"lines"`
}

// Bucket is one accumulation period in pulses and liters.
type Bucket struct {
	Pulses int32   `json:"pulses"`
	Last   int32   `json:"last_pulses"`
	Liters float32 `json:"liters"`
	LastL  float32 `json:"last_liters"`
}

// TagView is one controller tag for the detail table.
type TagView struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Group string `json:"group"`
}

type waterReader struct {
	mu       sync.Mutex
	client   *gologix.Client
	ip       string
	cached   WaterReading
	cachedAt time.Time
}

var waterTags = &waterReader{}

func (r *waterReader) snapshot() WaterReading {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.ip == "" {
		r.ip = os.Getenv("WATER_PLC_IP")
		if r.ip == "" {
			r.ip = "10.109.99.100"
		}
	}
	if time.Since(r.cachedAt) < 2*time.Second && r.cached.Connected {
		return r.cached
	}

	reading := r.readLocked()
	r.cached = reading
	r.cachedAt = time.Now()
	return reading
}

func (r *waterReader) readLocked() WaterReading {
	out := WaterReading{
		PLCIP:    r.ip,
		ReadAt:   time.Now().UTC(),
		Warnings: []string{},
		Tags:     []TagView{},
	}
	if err := r.ensureConnected(); err != nil {
		out.Error = err.Error()
		out.Warnings = append(out.Warnings, "PLC read failed. Values are not live.")
		return out
	}
	out.Connected = true

	var pulse, lastState bool
	var dailyInc, raw, daily, weekly, monthly int32
	var dailyLast, weeklyLast, monthlyLast int32
	var lastDay, lastMonth, lastWeek, elapsed int32
	var year, month, day, hour, minute, second int32
	var scale, dailyL, weeklyL, monthlyL float32
	var lastDayL, lastWeekL, lastMonthL, rate float32

	reads := []struct {
		name  string
		group string
		dest  any
		show  func() string
	}{
		{"Main_Line_Water_Pulse", "Input", &pulse, func() string { return fmt.Sprint(pulse) }},
		{"Water_Last_State", "Input", &lastState, func() string { return fmt.Sprint(lastState) }},
		{"Water_Daily_Increments", "Input", &dailyInc, func() string { return fmt.Sprint(dailyInc) }},
		{"Water_Raw_Pulse_Count", "Accumulators", &raw, func() string { return fmt.Sprint(raw) }},
		{"Water_Usage_Daily", "Accumulators", &daily, func() string { return fmt.Sprint(daily) }},
		{"Water_Usage_Weekly", "Accumulators", &weekly, func() string { return fmt.Sprint(weekly) }},
		{"Water_Usage_Monthly", "Accumulators", &monthly, func() string { return fmt.Sprint(monthly) }},
		{"Water_Usage_Daily_Last", "Snapshots", &dailyLast, func() string { return fmt.Sprint(dailyLast) }},
		{"Water_Usage_Weekly_Last", "Snapshots", &weeklyLast, func() string { return fmt.Sprint(weeklyLast) }},
		{"Water_Usage_Monthly_Last", "Snapshots", &monthlyLast, func() string { return fmt.Sprint(monthlyLast) }},
		{"Last_Day_Snapshot", "Snapshots", &lastDay, func() string { return fmt.Sprint(lastDay) }},
		{"Last_Month_Snapshot", "Snapshots", &lastMonth, func() string { return fmt.Sprint(lastMonth) }},
		{"Last_Week_Snapshot", "Snapshots", &lastWeek, func() string { return fmt.Sprint(lastWeek) }},
		{"Elapsed_Hours_Today", "Rate", &elapsed, func() string { return fmt.Sprint(elapsed) }},
		{"Water_Current_DateTime.Year", "Clock", &year, func() string { return fmt.Sprint(year) }},
		{"Water_Current_DateTime.Month", "Clock", &month, func() string { return fmt.Sprint(month) }},
		{"Water_Current_DateTime.Day", "Clock", &day, func() string { return fmt.Sprint(day) }},
		{"Water_Current_DateTime.Hour", "Clock", &hour, func() string { return fmt.Sprint(hour) }},
		{"Water_Current_DateTime.Minute", "Clock", &minute, func() string { return fmt.Sprint(minute) }},
		{"Water_Current_DateTime.Second", "Clock", &second, func() string { return fmt.Sprint(second) }},
		{"PULSE_TO_LITER_SCALE", "Rate", &scale, func() string { return fmt.Sprintf("%g", scale) }},
		{"Water_Daily_Liters", "Liters", &dailyL, func() string { return fmt.Sprintf("%.3f", dailyL) }},
		{"Water_Weekly_Liters", "Liters", &weeklyL, func() string { return fmt.Sprintf("%.3f", weeklyL) }},
		{"Water_Monthly_Liters", "Liters", &monthlyL, func() string { return fmt.Sprintf("%.3f", monthlyL) }},
		{"Water_Last_Day_Liters", "Liters", &lastDayL, func() string { return fmt.Sprintf("%.3f", lastDayL) }},
		{"Water_Last_Week_Liters", "Liters", &lastWeekL, func() string { return fmt.Sprintf("%.3f", lastWeekL) }},
		{"Water_Last_Month_Liters", "Liters", &lastMonthL, func() string { return fmt.Sprintf("%.3f", lastMonthL) }},
		{"Water_Daily_Rate_LPH", "Rate", &rate, func() string { return fmt.Sprintf("%.3f", rate) }},
	}

	for _, item := range reads {
		if err := r.client.Read(item.name, item.dest); err != nil {
			out.Tags = append(out.Tags, TagView{Name: item.name, Value: "read error", Group: item.group})
			out.Warnings = append(out.Warnings, item.name+": "+err.Error())
			r.dropConnection()
			out.Connected = false
			out.Error = err.Error()
			return out
		}
		out.Tags = append(out.Tags, TagView{Name: item.name, Value: item.show(), Group: item.group})
	}

	out.PulseOn = pulse
	out.RawPulses = raw
	out.Daily = Bucket{Pulses: daily, Last: dailyLast, Liters: dailyL, LastL: lastDayL}
	out.Weekly = Bucket{Pulses: weekly, Last: weeklyLast, Liters: weeklyL, LastL: lastWeekL}
	out.Monthly = Bucket{Pulses: monthly, Last: monthlyLast, Liters: monthlyL, LastL: lastMonthL}
	out.Scale = scale
	out.ElapsedHrs = elapsed
	out.RateLPH = rate
	out.Clock = fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d", year, month, day, hour, minute, second)

	if year < 2020 {
		out.Warnings = append(out.Warnings, "Controller clock year is "+fmt.Sprint(year)+". Day and month boundaries follow that clock, not today's date.")
	}
	if scale == 0 {
		out.Warnings = append(out.Warnings, "PULSE_TO_LITER_SCALE is 0, so liter values stay at 0.")
	}
	if elapsed == 0 {
		out.Warnings = append(out.Warnings, "Elapsed_Hours_Today is 0, so the liters-per-hour rate stays at 0.")
	}
	if pulse && dailyInc == 0 {
		out.Warnings = append(out.Warnings, "Pulse input is held on. Another count needs the input to turn off and back on.")
	}
	return out
}

func (r *waterReader) ensureConnected() error {
	if r.client != nil {
		return nil
	}
	client := gologix.NewClient(r.ip)
	client.SocketTimeout = 5 * time.Second
	if err := client.Connect(); err != nil {
		return err
	}
	r.client = client
	return nil
}

func (r *waterReader) dropConnection() {
	if r.client != nil {
		r.client.Disconnect()
		r.client = nil
	}
}
