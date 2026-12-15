package monitor

import (
	"encoding/json"
	"testing"
)

func TestUnwrapTagValues(t *testing.T) {
	payload := `{"tags":{
		"CYCLE_STOPPED":{"value":true,"quality":"Good","timestamp":"2026-12-15T08:22:45Z"},
		"FAULTS.F[37]":{"value":false,"quality":"good"},
		"HMPS_DS_DOWN_TIME":{"value":840,"quality":"Good"},
		"BAD_TAG":{"value":null,"quality":"Bad"},
		"FLAT_TAG":true
	}}`
	var d PLCData
	if err := json.Unmarshal([]byte(payload), &d); err != nil {
		t.Fatal(err)
	}
	unwrapTagValues(d.Tags)

	if !getBoolFromTags(d.Tags, "CYCLE_STOPPED") {
		t.Error("wrapped CYCLE_STOPPED should read true")
	}
	if getBoolFromTags(d.Tags, "FAULTS.F[37]") {
		t.Error("FAULTS.F[37] should read false")
	}
	if got := getInt64FromTags(d.Tags, "HMPS_DS_DOWN_TIME"); got != 840 {
		t.Errorf("HMPS_DS_DOWN_TIME = %d, want 840", got)
	}
	if _, ok := d.Tags["BAD_TAG"]; ok {
		t.Error("bad-quality tag should be removed")
	}
	if !getBoolFromTags(d.Tags, "FLAT_TAG") {
		t.Error("flat legacy value should still read true")
	}
}
