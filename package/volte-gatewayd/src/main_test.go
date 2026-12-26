package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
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

func TestModemInfoIncludesNetworkRegistrationAndVoiceCapability(t *testing.T) {
	path := dbus.ObjectPath("/org/freedesktop/ModemManager1/Modem/0")
	callPath := dbus.ObjectPath("/org/freedesktop/ModemManager1/Call/1")
	ports := []struct {
		Name string
		Type uint32
	}{{Name: "ttyUSB2", Type: 2}}

	interfaces := map[string]map[string]dbus.Variant{
		modemInterface: {
			"Manufacturer":       dbus.MakeVariant("Quectel"),
			"Model":              dbus.MakeVariant("EC20"),
			"State":              dbus.MakeVariant(uint32(9)),
			"PrimaryPort":        dbus.MakeVariant("ttyUSB2"),
			"Ports":              dbus.MakeVariant(ports),
			"AccessTechnologies": dbus.MakeVariant(uint32(8)),
		},
		modem3GPPInterface: {
			"RegistrationState": dbus.MakeVariant(uint32(5)),
			"OperatorCode":      dbus.MakeVariant("46003"),
			"OperatorName":      dbus.MakeVariant("China Telecom"),
		},
		voiceInterface: {
			"Calls":         dbus.MakeVariant([]dbus.ObjectPath{callPath}),
			"EmergencyOnly": dbus.MakeVariant(false),
		},
	}

	got := modemInfoFromInterfaces(path, interfaces)
	if got.Manufacturer != "Quectel" || got.Model != "EC20" {
		t.Fatalf("unexpected modem identity: %+v", got)
	}
	if !got.NetworkRegistrationAvailable || got.NetworkRegistrationName != "roaming" {
		t.Fatalf("network registration not decoded: %+v", got)
	}
	if got.OperatorCode != "46003" || got.OperatorName != "China Telecom" {
		t.Fatalf("operator properties not decoded: %+v", got)
	}
	if !got.VoiceInterfaceAvailable || len(got.VoiceCalls) != 1 || got.VoiceCalls[0] != string(callPath) {
		t.Fatalf("voice capability/calls not decoded: %+v", got)
	}
	if got.EmergencyOnly {
		t.Fatal("unexpected emergency-only flag")
	}
	if len(got.Ports) != 1 || got.Ports[0].Name != "ttyUSB2" {
		t.Fatalf("modem ports not decoded: %+v", got.Ports)
	}
}

func TestRegistrationStateName(t *testing.T) {
	cases := map[uint32]string{
		0: "idle", 1: "home", 2: "searching", 3: "denied",
		4: "unknown", 5: "roaming", 99: "unrecognized",
	}
	for state, want := range cases {
		if got := registrationStateName(state); got != want {
			t.Errorf("registrationStateName(%d) = %q, want %q", state, got, want)
		}
	}
}
