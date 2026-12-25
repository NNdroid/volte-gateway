package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

type commandResult struct {
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

type status struct {
	Daemon      string        `json:"daemon"`
	Timestamp   time.Time     `json:"timestamp"`
	Modem       commandResult `json:"modem"`
	Asterisk    commandResult `json:"asterisk"`
	Warning     string        `json:"warning"`
	VoiceReady  bool          `json:"voice_ready"`
}

func run(name string, args ...string) commandResult {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	r := commandResult{Output: strings.TrimSpace(string(out))}
	if err != nil {
		r.Error = err.Error()
	}
	return r
}

func main() {
	jsonMode := flag.Bool("json", false, "emit machine-readable status")
	flag.Parse()

	// Read-only probes only. No AT command is sent and no modem state is changed.
	mm := run("mmcli", "-L")
	ast := run("asterisk", "-rx", "core show version")

	s := status{
		Daemon:     "volte-gatewayd",
		Timestamp:  time.Now().UTC(),
		Modem:      mm,
		Asterisk:   ast,
		Warning:    "Voice readiness is not established by process status. IMS, audio, AT ownership and call-path tests are still required.",
		VoiceReady: false,
	}
	if *jsonMode {
		_ = json.NewEncoder(os.Stdout).Encode(s)
		return
	}
	fmt.Printf("%s\nModemManager: %s\nAsterisk: %s\n%s\n",
		s.Daemon, strings.TrimSpace(mm.Output), strings.TrimSpace(ast.Output), s.Warning)
}
