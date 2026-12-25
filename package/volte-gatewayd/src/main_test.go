package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestStatusJSONContract(t *testing.T) {
	s := status{
		Daemon:     "volte-gatewayd",
		Timestamp:  time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC),
		Modem:      commandResult{Output: "modem list"},
		Asterisk:   commandResult{Error: "asterisk unavailable"},
		Warning:    "Voice readiness has not been established.",
		VoiceReady: false,
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal status: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal status: %v", err)
	}
	if decoded["daemon"] != "volte-gatewayd" {
		t.Fatalf("unexpected daemon field: %#v", decoded["daemon"])
	}
	if decoded["voice_ready"] != false {
		t.Fatalf("voice_ready must remain false until hardware validation")
	}
	if warning, ok := decoded["warning"].(string); !ok || strings.TrimSpace(warning) == "" {
		t.Fatalf("status warning must be present, got %#v", decoded["warning"])
	}
}
