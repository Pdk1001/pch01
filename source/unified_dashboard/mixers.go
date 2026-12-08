package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/danomagnum/gologix"
)

// MixerLine is one production line's mixing-tank water counters.
type MixerLine struct {
	Line      string         `json:"line"`
	PLCIP     string         `json:"plc_ip"`
	Connected bool           `json:"connected"`
	Error     string         `json:"error,omitempty"`
	Total     int32          `json:"total_counts"`
	Usage     int32          `json:"usage"`
	PulseOn   bool           `json:"pulse_on"`
	PumpOn    bool           `json:"pump_on"`
	HasPump   bool           `json:"has_pump"`
	Mixers    []MixerReading `json:"mixers"`
	Tags      []TagView      `json:"tags"`
	Warnings  []string       `json:"warnings"`
}

// MixerReading is one tank's current dose counter.
type MixerReading struct {
	Name    string  `json:"name"`
	Valve   string  `json:"valve"`
	PulseOn bool    `json:"pulse_on"`
	Open    bool    `json:"valve_open"`
	HasOpen bool    `json:"has_valve_open"`
	ACC     int32   `json:"acc"`
	PRE     int32   `json:"pre"`
	Actual  float32 `json:"actual"`
	Target  float32 `json:"target"`
	HasQty  bool    `json:"has_qty"`
}

type ksMixerReader struct {
	mu       sync.Mutex
	client   *gologix.Client
	ip       string
	cached   MixerLine
	cachedAt time.Time
}

var ksMixers = &ksMixerReader{}

func mixingLines() []MixerLine {
	return []MixerLine{waterTags.mainMixers(), ksMixers.snapshot()}
}

func (r *waterReader) mainMixers() MixerLine {
	r.mu.Lock()
	defer r.mu.Unlock()
	line := MixerLine{
		Line:     "Main Line",
		PLCIP:    r.ip,
		Mixers:   []MixerReading{},
		Tags:     []TagView{},
		Warnings: []string{},
	}
	if r.ip == "" {
		r.ip = "10.109.99.100"
		line.PLCIP = r.ip
	}
	if err := r.ensureConnected(); err != nil {
		line.Error = err.Error()
		line.Warnings = append(line.Warnings, "Main Line mixer read failed.")
		return line
	}
	line.Connected = true

	var total, usage int32
	var pulse bool
	if !readInto(r.client, &line, "MixerWaterTotal", "Main Line", &total) ||
		!readInto(r.client, &line, "MixerWaterUsage", "Main Line", &usage) ||
		!readInto(r.client, &line, "Main_Line_Water_Pulse", "Main Line", &pulse) {
		r.dropConnection()
		line.Connected = false
		return line
	}
	line.Total = total
	line.Usage = usage
	line.PulseOn = pulse
	if pulse {
		line.Warnings = append(line.Warnings, "Main Line water pulse is held on, so MixerWaterTotal will not advance until it turns off and back on.")
	}

	for n := 1; n <= 3; n++ {
		mixer := MixerReading{Name: fmt.Sprintf("Mixer %d", n), Valve: fmt.Sprintf("V%d002", 50+n)}
		accName := fmt.Sprintf("Mixer%d_Water_CNT.ACC", n)
		preName := fmt.Sprintf("Mixer%d_Water_CNT.PRE", n)
		actualName := fmt.Sprintf("ABK02_MN02_Mixer%d_Water_Dosing.Actual", n)
		if !readInto(r.client, &line, accName, "Main Line", &mixer.ACC) ||
			!readInto(r.client, &line, preName, "Main Line", &mixer.PRE) ||
			!readInto(r.client, &line, actualName, "Main Line", &mixer.Actual) {
			r.dropConnection()
			line.Connected = false
			return line
		}
		line.Mixers = append(line.Mixers, mixer)
	}
	return line
}

func (r *ksMixerReader) snapshot() MixerLine {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ip == "" {
		r.ip = os.Getenv("KS_PLC_IP")
		if r.ip == "" {
			r.ip = "10.109.99.124"
		}
	}
	if time.Since(r.cachedAt) < 2*time.Second && r.cached.Connected {
		return r.cached
	}
	line := r.readLocked()
	r.cached = line
	r.cachedAt = time.Now()
	return line
}

func (r *ksMixerReader) readLocked() MixerLine {
	line := MixerLine{
		Line:     "KS Line",
		PLCIP:    r.ip,
		HasPump:  true,
		Mixers:   []MixerReading{},
		Tags:     []TagView{},
		Warnings: []string{},
	}
	if r.client == nil {
		client := gologix.NewClient(r.ip)
		client.SocketTimeout = 5 * time.Second
		if err := client.Connect(); err != nil {
			line.Error = err.Error()
			line.Warnings = append(line.Warnings, "KS Line mixer read failed.")
			return line
		}
		r.client = client
	}
	line.Connected = true

	// KS Line has one water meter. Its pulse, VY21007_Pulses (input 14W1), feeds
	// KS_Water on every rising edge and the counter of whichever mixer is
	// selected (KSL01.L5K 2026-12-08, rungs for VY21007/VY21012_Pulses_Counter
	// and KS_Water). VY21012_Pulses (16W1) exists but no logic uses it.
	var total, usage int32
	var pump, pulse bool
	if !readInto(r.client, &line, "ks_water", "KS Line", &total) ||
		!readInto(r.client, &line, "ks_water_usage", "KS Line", &usage) ||
		!readInto(r.client, &line, "pump21019_running", "KS Line", &pump) ||
		!readInto(r.client, &line, "vy21007_pulses", "KS Line", &pulse) {
		r.drop()
		line.Connected = false
		return line
	}
	line.Total = total
	line.Usage = usage
	line.PumpOn = pump
	line.PulseOn = pulse
	if pulse {
		line.Warnings = append(line.Warnings, "KS Line water meter pulse (VY21007_Pulses, 14W1) is held on, so KS_Water and the selected mixer's counter will not advance until it turns off and back on.")
	}

	mixers := []struct {
		name  string
		valve string
		acc   string
		pre   string
		open  string
		pv    string
		sp    string
	}{
		{"Mixer 1", "VY21007", "vy21007_pulses_counter.ACC", "vy21007_pulses_counter.PRE", "vy21007_open", "vy21007_waterqty_actual.PV", "vy21007_waterqty_actual.SP"},
		{"Mixer 2", "VY21012", "vy21012_pulses_counter.ACC", "vy21012_pulses_counter.PRE", "vy21012_open", "vy21012_waterqty_actual.PV", "vy21012_waterqty_actual.SP"},
	}
	for _, spec := range mixers {
		mixer := MixerReading{Name: spec.name, Valve: spec.valve, HasOpen: true, HasQty: true}
		if !readInto(r.client, &line, spec.acc, "KS Line", &mixer.ACC) ||
			!readInto(r.client, &line, spec.pre, "KS Line", &mixer.PRE) ||
			!readInto(r.client, &line, spec.open, "KS Line", &mixer.Open) ||
			!readInto(r.client, &line, spec.pv, "KS Line", &mixer.Actual) ||
			!readInto(r.client, &line, spec.sp, "KS Line", &mixer.Target) {
			r.drop()
			line.Connected = false
			return line
		}
		line.Mixers = append(line.Mixers, mixer)
	}
	return line
}

func (r *ksMixerReader) drop() {
	if r.client != nil {
		r.client.Disconnect()
		r.client = nil
	}
}

func showDest(dest any) string {
	switch v := dest.(type) {
	case *bool:
		return fmt.Sprint(*v)
	case *int32:
		return fmt.Sprint(*v)
	case *float32:
		return fmt.Sprintf("%g", *v)
	default:
		return fmt.Sprint(dest)
	}
}

func readInto(client *gologix.Client, line *MixerLine, name, group string, dest any) bool {
	if err := client.Read(name, dest); err != nil {
		line.Error = err.Error()
		line.Tags = append(line.Tags, TagView{Name: name, Value: "read error", Group: group})
		line.Warnings = append(line.Warnings, name+": "+err.Error())
		return false
	}
	line.Tags = append(line.Tags, TagView{Name: name, Value: showDest(dest), Group: group})
	return true
}
