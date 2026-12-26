package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	modemManagerService = "org.freedesktop.ModemManager1"
	modemManagerRoot    = dbus.ObjectPath("/org/freedesktop/ModemManager1")
	modemInterface      = "org.freedesktop.ModemManager1.Modem"
	modem3GPPInterface  = "org.freedesktop.ModemManager1.Modem.Modem3gpp"
	voiceInterface      = "org.freedesktop.ModemManager1.Modem.Voice"
	objectManagerIface  = "org.freedesktop.DBus.ObjectManager"
)

type snapshot struct {
	SchemaVersion int                  `json:"schema_version"`
	Daemon        string               `json:"daemon"`
	UpdatedAt     time.Time            `json:"updated_at"`
	ModemManager  modemManagerSnapshot `json:"modemmanager"`
	VoiceReady    bool                 `json:"voice_ready"`
	Warnings      []string             `json:"warnings"`
}

type modemManagerSnapshot struct {
	Available bool        `json:"available"`
	Error     string      `json:"error,omitempty"`
	Modems    []modemInfo `json:"modems"`
}

type modemInfo struct {
	Path                         string      `json:"path"`
	Manufacturer                 string      `json:"manufacturer,omitempty"`
	Model                        string      `json:"model,omitempty"`
	Revision                     string      `json:"revision,omitempty"`
	PrimaryPort                  string      `json:"primary_port,omitempty"`
	State                        uint32      `json:"state"`
	StateName                    string      `json:"state_name"`
	AccessTechnologies           uint32      `json:"access_technologies"`
	Ports                        []modemPort `json:"ports"`
	NetworkRegistrationAvailable bool        `json:"network_registration_available"`
	NetworkRegistrationState     uint32      `json:"network_registration_state"`
	NetworkRegistrationName      string      `json:"network_registration_name"`
	OperatorCode                 string      `json:"operator_code,omitempty"`
	OperatorName                 string      `json:"operator_name,omitempty"`
	VoiceInterfaceAvailable      bool        `json:"voice_interface_available"`
	VoiceCalls                   []string    `json:"voice_calls"`
	EmergencyOnly                bool        `json:"emergency_only"`
}

type modemPort struct {
	Name string `json:"name"`
	Type uint32 `json:"type"`
}

type modemManagerReader interface {
	Read(context.Context) modemManagerSnapshot
}

type dbusModemManagerReader struct{}

func (dbusModemManagerReader) Read(ctx context.Context) modemManagerSnapshot {
	conn, err := dbus.SystemBus()
	if err != nil {
		return unavailableModemManager(fmt.Sprintf("connect to system D-Bus: %v", err))
	}
	defer conn.Close()

	call := conn.Object(modemManagerService, modemManagerRoot).CallWithContext(
		ctx, objectManagerIface+".GetManagedObjects", 0,
	)
	if call.Err != nil {
		return unavailableModemManager(fmt.Sprintf("query ModemManager ObjectManager: %v", call.Err))
	}

	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	if err := call.Store(&objects); err != nil {
		return unavailableModemManager(fmt.Sprintf("decode ModemManager objects: %v", err))
	}

	result := modemManagerSnapshot{Available: true, Modems: make([]modemInfo, 0)}
	for path, interfaces := range objects {
		if _, ok := interfaces[modemInterface]; !ok {
			continue
		}
		info := modemInfoFromInterfaces(path, interfaces)
		result.Modems = append(result.Modems, info)
	}
	sort.Slice(result.Modems, func(i, j int) bool {
		return result.Modems[i].Path < result.Modems[j].Path
	})
	return result
}

func modemInfoFromInterfaces(path dbus.ObjectPath, interfaces map[string]map[string]dbus.Variant) modemInfo {
	modemProperties := interfaces[modemInterface]
	info := modemInfo{
		Path:               string(path),
		Manufacturer:       stringProperty(modemProperties, "Manufacturer"),
		Model:              stringProperty(modemProperties, "Model"),
		Revision:           stringProperty(modemProperties, "Revision"),
		PrimaryPort:        stringProperty(modemProperties, "PrimaryPort"),
		State:              uint32Property(modemProperties, "State"),
		AccessTechnologies: uint32Property(modemProperties, "AccessTechnologies"),
		Ports:              portProperty(modemProperties, "Ports"),
		VoiceCalls:         []string{},
	}
	info.StateName = modemStateName(info.State)

	if properties, ok := interfaces[modem3GPPInterface]; ok {
		info.NetworkRegistrationAvailable = true
		info.NetworkRegistrationState = uint32Property(properties, "RegistrationState")
		info.NetworkRegistrationName = registrationStateName(info.NetworkRegistrationState)
		info.OperatorCode = stringProperty(properties, "OperatorCode")
		info.OperatorName = stringProperty(properties, "OperatorName")
	}

	if properties, ok := interfaces[voiceInterface]; ok {
		info.VoiceInterfaceAvailable = true
		info.VoiceCalls = objectPathProperty(properties, "Calls")
		info.EmergencyOnly = boolProperty(properties, "EmergencyOnly")
	}
	return info
}

func boolProperty(properties map[string]dbus.Variant, name string) bool {
	value, ok := properties[name]
	if !ok {
		return false
	}
	result, _ := value.Value().(bool)
	return result
}

func objectPathProperty(properties map[string]dbus.Variant, name string) []string {
	value, ok := properties[name]
	if !ok {
		return []string{}
	}
	raw, ok := value.Value().([]dbus.ObjectPath)
	if !ok {
		return []string{}
	}
	paths := make([]string, 0, len(raw))
	for _, path := range raw {
		paths = append(paths, string(path))
	}
	return paths
}

func registrationStateName(state uint32) string {
	switch state {
	case 0:
		return "idle"
	case 1:
		return "home"
	case 2:
		return "searching"
	case 3:
		return "denied"
	case 4:
		return "unknown"
	case 5:
		return "roaming"
	default:
		return "unrecognized"
	}
}

func unavailableModemManager(message string) modemManagerSnapshot {
	return modemManagerSnapshot{Available: false, Error: message, Modems: []modemInfo{}}
}

func stringProperty(properties map[string]dbus.Variant, name string) string {
	value, ok := properties[name]
	if !ok {
		return ""
	}
	result, _ := value.Value().(string)
	return result
}

func uint32Property(properties map[string]dbus.Variant, name string) uint32 {
	value, ok := properties[name]
	if !ok {
		return 0
	}
	switch result := value.Value().(type) {
	case uint32:
		return result
	case uint64:
		return uint32(result)
	default:
		return 0
	}
}

func portProperty(properties map[string]dbus.Variant, name string) []modemPort {
	value, ok := properties[name]
	if !ok {
		return []modemPort{}
	}
	raw, ok := value.Value().([]struct {
		Name string
		Type uint32
	})
	if !ok {
		return []modemPort{}
	}
	ports := make([]modemPort, 0, len(raw))
	for _, port := range raw {
		ports = append(ports, modemPort{Name: port.Name, Type: port.Type})
	}
	return ports
}

func modemStateName(state uint32) string {
	switch state {
	case 0:
		return "failed"
	case 1:
		return "unknown"
	case 2:
		return "initializing"
	case 3:
		return "locked"
	case 4:
		return "disabled"
	case 5:
		return "disabling"
	case 6:
		return "enabling"
	case 7:
		return "enabled"
	case 8:
		return "searching"
	case 9:
		return "registered"
	case 10:
		return "disconnecting"
	case 11:
		return "connecting"
	case 12:
		return "connected"
	default:
		return "unrecognized"
	}
}

func collectStatus(ctx context.Context, reader modemManagerReader) snapshot {
	modemCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	modemStatus := reader.Read(modemCtx)
	warnings := []string{
		"3GPP network registration is not IMS registration. Voice-interface presence does not prove VoLTE, audio routing, or call functionality.",
		"Voice readiness is not established. AT-port ownership and end-to-end call tests are still required.",
	}
	if !modemStatus.Available {
		warnings = append(warnings, "ModemManager D-Bus status is unavailable; modem state is unknown.")
	}
	return snapshot{
		SchemaVersion: 1,
		Daemon:        "volte-gatewayd",
		UpdatedAt:     time.Now().UTC(),
		ModemManager:  modemStatus,
		VoiceReady:    false,
		Warnings:      warnings,
	}
}

func writeSnapshot(path string, value snapshot) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode status snapshot: %w", err)
	}
	data = append(data, '\n')

	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return fmt.Errorf("create status directory: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".status-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary status file: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)

	if err := temp.Chmod(0640); err != nil {
		temp.Close()
		return fmt.Errorf("set status file permissions: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("write status snapshot: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return fmt.Errorf("sync status snapshot: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close status snapshot: %w", err)
	}
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("publish status snapshot: %w", err)
	}
	return nil
}

func run(ctx context.Context, path string, interval time.Duration, reader modemManagerReader) error {
	if interval <= 0 {
		return errors.New("poll interval must be positive")
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := writeSnapshot(path, collectStatus(ctx, reader)); err != nil {
			log.Printf("publish status: %v", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func main() {
	statusPath := flag.String("status-file", "/var/run/volte-gateway/status.json", "status snapshot path")
	interval := flag.Duration("interval", 10*time.Second, "ModemManager polling interval")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *statusPath, *interval, dbusModemManagerReader{}); err != nil {
		log.Fatal(err)
	}
}
