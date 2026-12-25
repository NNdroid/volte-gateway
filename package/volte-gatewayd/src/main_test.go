package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type staticReader struct {
	status modemManagerSnapshot
}

func (r staticReader) Read(context.Context) modemManagerSnapshot {
	return r.status
}

func TestCollectStatusNeverClaimsVoiceReady(t *testing.T) {
	got := collectStatus(context.Background(), staticReader{
		status: modemManagerSnapshot{Available: true, Modems: []modemInfo{}},
	})
	if got.VoiceReady {
		t.Fatal("voice_ready must remain false until IMS/audio/call-path validation")
	}
	if got.SchemaVersion != 1 {
		t.Fatalf("schema_version = %d, want 1", got.SchemaVersion)
	}
	if !got.ModemManager.Available {
		t.Fatal("expected available ModemManager status")
	}
}

func TestWriteSnapshotIsValidJSONAndUsesRestrictedMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run", "status.json")
	want := snapshot{
		SchemaVersion: 1,
		Daemon:        "volte-gatewayd",
		UpdatedAt:     time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC),
		ModemManager: modemManagerSnapshot{
			Available: true,
			Modems: []modemInfo{{
				Path:      "/org/freedesktop/ModemManager1/Modem/0",
				State:     9,
				StateName: "registered",
			}},
		},
		VoiceReady: false,
		Warnings:   []string{"not validated"},
	}
	if err := writeSnapshot(path, want); err != nil {
		t.Fatalf("writeSnapshot: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	var got snapshot
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if got.Daemon != want.Daemon || got.VoiceReady {
		t.Fatalf("unexpected snapshot: %+v", got)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat snapshot: %v", err)
	}
	if info.Mode().Perm() != 0640 {
		t.Fatalf("snapshot mode = %o, want 640", info.Mode().Perm())
	}
}

func TestModemStateName(t *testing.T) {
	cases := map[uint32]string{
		0: "failed", 1: "unknown", 2: "initializing", 7: "enabled",
		8: "searching", 9: "registered", 12: "connected", 99: "unrecognized",
	}
	for state, want := range cases {
		if got := modemStateName(state); got != want {
			t.Errorf("modemStateName(%d) = %q, want %q", state, got, want)
		}
	}
}

func TestUnavailableModemManagerIsUnknownNotEmptyModemList(t *testing.T) {
	got := unavailableModemManager("D-Bus unavailable")
	if got.Available {
		t.Fatal("unavailable ModemManager must not be reported available")
	}
	if got.Error == "" {
		t.Fatal("expected diagnostic error")
	}
	if got.Modems == nil {
		t.Fatal("modems must be an empty array, not null")
	}
}
