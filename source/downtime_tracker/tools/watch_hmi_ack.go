package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

// PLCMessage matches the structure published on plc.{topic}.
type PLCMessage struct {
	Timestamp string                 `json:"timestamp"`
	PLC       string                 `json:"plc"`
	Topic     string                 `json:"topic"`
	Tags      map[string]interface{} `json:"tags"`
}

type hmiState struct {
	running bool
	stopped bool
	popup   bool
	ack     bool
	cat     int
	reason  int
}

// sessionTracker holds runtime state for a single stoppage event.
type sessionTracker struct {
	stoppageStart time.Time
	popupTime     time.Time
	ackTime       time.Time
	tenMinLogged  bool // prevents repeat 10-min milestone log
	popupLogged   bool
	ackReceived   bool
	ackCategory   int
	ackReason     int
}

// ── Category / Reason lookup tables (matching PCH01_alarms.csv codes) ─────────

var categoryNames = map[int]string{
	1: "Pouch Machine",
	2: "Supply to Pouch Machine",
	3: "Post Pouch Machine",
	4: "Support Systems",
}

var reasonNames = map[int]string{
	1:  "Mechanical Breakdown",
	2:  "Electrical/Control Fault",
	3:  "Tooling/Wear Part Failure",
	4:  "Product Changeover",
	5:  "Setup & Adjustment",
	6:  "Cleaning & Sanitation",
	7:  "Reel Change/Breakage",
	8:  "Machine Jam",
	9:  "No Raw Material",
	10: "No Packaging",
	11: "Bad Input Quality",
	12: "Upstream Breakdown",
	13: "Upstream Stoppage",
	14: "Downstream Full",
	15: "Downstream Breakdown",
	16: "Downstream Changeover",
	17: "Downstream Stoppage",
	18: "Utilities Failure",
	19: "No Operator",
	20: "Stock Count",
	21: "Quality Hold",
	22: "Safety Stop",
}

func catName(code int) string {
	if name, ok := categoryNames[code]; ok {
		return name
	}
	if code == 0 {
		return "Not Set"
	}
	return fmt.Sprintf("Unknown(%d)", code)
}

func reasonName(code int) string {
	if name, ok := reasonNames[code]; ok {
		return name
	}
	if code == 0 {
		return "Not Set"
	}
	return fmt.Sprintf("Unknown(%d)", code)
}

func formatDuration(d time.Duration) string {
	total := int(d.Seconds())
	if total < 0 {
		total = 0
	}
	mins := total / 60
	secs := total % 60
	if mins > 0 {
		return fmt.Sprintf("%d min %d sec", mins, secs)
	}
	return fmt.Sprintf("%d sec", secs)
}

func main() {
	natsURL := flag.String("nats", "nats://10.109.10.8:4222", "NATS server URL")
	topic := flag.String("topic", "plc.PCH01", "NATS topic to subscribe")
	equip := flag.String("equip", "VP1", "Equipment tag prefix (e.g., VP1, VP2)")
	flag.Parse()

	prefix := strings.TrimSpace(*equip)
	if prefix == "" {
		log.Fatal("equip prefix is required (e.g., -equip VP1)")
	}

	log.Printf("Connecting to NATS at %s...", *natsURL)
	nc, err := nats.Connect(*natsURL)
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	log.Printf("✅ Connected to NATS | Topic: %s | Equipment: %s", *topic, prefix)
	log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Printf("Watching for HMI acknowledgment sequence:")
	log.Printf("  STEP 1  — %s stoppage detected  (must exceed 30 s to be recorded in DB)", prefix)
	log.Printf("  STEP 2  — HMI popup timer fires  (%s_HMI_Popup_Trigger = 1)", prefix)
	log.Printf("  STEP 3a — Operator enters category & reason on HMI panel")
	log.Printf("  STEP 3b — Operator presses Submit (%s_Downtime_Acknowledged = 1)", prefix)
	log.Printf("  STEP 4  — Stoppage cleared        (%s_Stopped = 0) → sequence summary printed", prefix)
	log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Printf("")

	last := hmiState{}
	session := &sessionTracker{}

	_, err = nc.Subscribe(*topic, func(msg *nats.Msg) {
		var plcMsg PLCMessage
		if err := json.Unmarshal(msg.Data, &plcMsg); err != nil {
			log.Printf("⚠️  Failed to parse message: %v", err)
			return
		}

		now := time.Now()
		ts := now.Format("15:04:05")

		cur := hmiState{
			running: getBool(plcMsg.Tags, fmt.Sprintf("%s_Running", prefix)),
			stopped: getBool(plcMsg.Tags, fmt.Sprintf("%s_Stopped", prefix)),
			popup:   getBool(plcMsg.Tags, fmt.Sprintf("%s_HMI_Popup_Trigger", prefix)),
			ack:     getBool(plcMsg.Tags, fmt.Sprintf("%s_Downtime_Acknowledged", prefix)),
			cat:     getInt(plcMsg.Tags, fmt.Sprintf("%s_DownTime_Category", prefix)),
			reason:  getInt(plcMsg.Tags, fmt.Sprintf("%s_Downtime_Reason", prefix)),
		}

		// ── STEP 1: Stoppage detected ────────────────────────────────────────
		if cur.stopped && !last.stopped {
			session = &sessionTracker{stoppageStart: now}
			log.Printf("")
			log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
			log.Printf("[%s] 🛑 STEP 1 — STOPPAGE DETECTED", ts)
			log.Printf("         Equipment : %s", prefix)
			log.Printf("         Tag       : %s_Stopped = 1", prefix)
			log.Printf("         Timer started. Must stay stopped ≥ 30 s for the event to be recorded.")
		}

		// ── While stopped: 10-minute milestone ──────────────────────────────
		if cur.stopped && !session.stoppageStart.IsZero() {
			elapsed := now.Sub(session.stoppageStart)
			if elapsed >= 10*time.Minute && !session.tenMinLogged {
				session.tenMinLogged = true
				log.Printf("[%s] ⏱️  STOPPAGE MILESTONE — %s has now been stopped for 10+ minutes", ts, prefix)
				log.Printf("         Elapsed   : %s", formatDuration(elapsed))
				log.Printf("         Waiting for HMI popup timer to expire so operator can acknowledge...")
			}
		}

		// ── STEP 2: HMI popup triggered ──────────────────────────────────────
		if cur.popup && !last.popup {
			session.popupTime = now
			session.popupLogged = true
			sinceStopped := ""
			if !session.stoppageStart.IsZero() {
				sinceStopped = fmt.Sprintf(" (%s after stoppage start)", formatDuration(now.Sub(session.stoppageStart)))
			}
			log.Printf("[%s] 🔔 STEP 2 — HMI POPUP TRIGGERED%s", ts, sinceStopped)
			log.Printf("         Tag       : %s_HMI_Popup_Trigger = 1", prefix)
			log.Printf("         Action    : Operator should now see the downtime reason popup on the HMI panel.")
		}

		// ── STEP 3a: Operator entering category / reason ─────────────────────
		if cur.stopped && (cur.cat != last.cat || cur.reason != last.reason) && (cur.cat > 0 || cur.reason > 0) {
			log.Printf("[%s] ✏️  STEP 3a — HMI DATA ENTRY in progress:", ts)
			if cur.cat > 0 {
				log.Printf("         Category  : %d — %s", cur.cat, catName(cur.cat))
			} else {
				log.Printf("         Category  : (not yet set)")
			}
			if cur.reason > 0 {
				log.Printf("         Reason    : %d — %s", cur.reason, reasonName(cur.reason))
			} else {
				log.Printf("         Reason    : (not yet set)")
			}
		}

		// ── STEP 3b: Operator pressed Submit (ACK flag raised) ───────────────
		if cur.ack && !last.ack {
			session.ackTime = now
			session.ackReceived = true
			session.ackCategory = cur.cat
			session.ackReason = cur.reason
			runningFor := ""
			if !session.stoppageStart.IsZero() {
				runningFor = fmt.Sprintf(" | Stoppage running for %s", formatDuration(now.Sub(session.stoppageStart)))
			}
			log.Printf("[%s] ✅ STEP 3b — HMI ACKNOWLEDGED (operator pressed Submit)%s", ts, runningFor)
			log.Printf("         Tag       : %s_Downtime_Acknowledged = 1", prefix)
			log.Printf("         Category  : %d — %s", cur.cat, catName(cur.cat))
			log.Printf("         Reason    : %d — %s", cur.reason, reasonName(cur.reason))
			// Guard: warn if data looks incomplete
			if cur.cat == 0 && cur.reason == 0 {
				log.Printf("         ⚠️  WARNING: Both Category and Reason are 0 — HMI may have submitted before entry was complete!")
			} else if cur.cat == 0 {
				log.Printf("         ⚠️  WARNING: Category is 0 — verify HMI write sequence (Category should be written before ACK)")
			} else if cur.reason == 0 {
				log.Printf("         ⚠️  WARNING: Reason is 0 — verify HMI write sequence (Reason should be written before ACK)")
			}
		}

		// ── Machine comes back to running ────────────────────────────────────
		if cur.running && !last.running {
			log.Printf("[%s] ▶️  %s_Running = 1 (machine back in production)", ts, prefix)
		}

		// ── STEP 4: Stoppage cleared ──────────────────────────────────────────
		if !cur.stopped && last.stopped {
			duration := time.Duration(0)
			if !session.stoppageStart.IsZero() {
				duration = now.Sub(session.stoppageStart)
			}
			log.Printf("[%s] 🏁 STEP 4 — STOPPAGE CLEARED", ts)
			log.Printf("         Tag       : %s_Stopped = 0", prefix)
			log.Printf("         Duration  : %s (%.0f seconds)", formatDuration(duration), duration.Seconds())

			// Print sequence summary
			log.Printf("")
			log.Printf("── SEQUENCE SUMMARY ─────────────────────────────────────────────")
			log.Printf("  Equipment        : %s", prefix)
			if !session.stoppageStart.IsZero() {
				log.Printf("  Stoppage started : %s", session.stoppageStart.Format("15:04:05"))
			}
			log.Printf("  Stoppage ended   : %s", now.Format("15:04:05"))
			log.Printf("  Total duration   : %s (%.0f seconds)", formatDuration(duration), duration.Seconds())

			if duration.Seconds() < 30 {
				log.Printf("  DB record        : ⚠️  Event likely DISCARDED — duration under 30 s minimum")
			} else {
				log.Printf("  DB record        : ✅ Duration qualifies for database recording (≥ 30 s)")
			}

			if session.popupLogged {
				log.Printf("  HMI popup fired  : ✅ at %s (after %s of downtime)",
					session.popupTime.Format("15:04:05"),
					formatDuration(session.popupTime.Sub(session.stoppageStart)))
			} else {
				log.Printf("  HMI popup fired  : ❌ NOT OBSERVED — popup trigger never seen in NATS stream")
				log.Printf("                     Check: Is %s_HMI_Popup_Trigger in PCH01.csv? Is popup timer configured?", prefix)
			}

			if session.ackReceived {
				log.Printf("  HMI acknowledged : ✅ at %s (after %s of downtime)",
					session.ackTime.Format("15:04:05"),
					formatDuration(session.ackTime.Sub(session.stoppageStart)))
				log.Printf("  Category         : %d — %s", session.ackCategory, catName(session.ackCategory))
				log.Printf("  Reason           : %d — %s", session.ackReason, reasonName(session.ackReason))
				log.Printf("  Result           : ✅ SEQUENCE COMPLETE — all 4 steps passed")
			} else {
				log.Printf("  HMI acknowledged : ❌ NOT RECEIVED — operator did not submit a downtime reason")
				log.Printf("  Result           : ⚠️  INCOMPLETE — event may be left open/unacknowledged in DB")
				log.Printf("  Next action      : Query downtime_tracker API → /api/downtime/active for open events")
			}
			log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
			log.Printf("")

			// Reset for next stoppage
			session = &sessionTracker{}
		}

		// ── PLC resets popup/ack flags after acknowledging ────────────────────
		if !cur.popup && last.popup {
			log.Printf("[%s]    %s_HMI_Popup_Trigger cleared by PLC", ts, prefix)
		}
		if !cur.ack && last.ack {
			log.Printf("[%s]    %s_Downtime_Acknowledged cleared by PLC", ts, prefix)
		}

		last = cur
	})
	if err != nil {
		log.Fatalf("Failed to subscribe: %v", err)
	}

	// Keep process alive
	select {}
}

func getBool(tags map[string]interface{}, key string) bool {
	v, ok := tags[key]
	if !ok {
		return false
	}
	switch val := v.(type) {
	case bool:
		return val
	case float64:
		return val != 0
	case int:
		return val != 0
	case string:
		lower := strings.ToLower(strings.TrimSpace(val))
		return lower == "true" || lower == "1"
	default:
		return false
	}
}

func getInt(tags map[string]interface{}, key string) int {
	v, ok := tags[key]
	if !ok {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return int(val)
	case int:
		return val
	case int64:
		return int(val)
	case json.Number:
		i, _ := val.Int64()
		return int(i)
	case string:
		var i int
		if _, err := fmt.Sscanf(val, "%d", &i); err == nil {
			return i
		}
		return 0
	default:
		return 0
	}
}
