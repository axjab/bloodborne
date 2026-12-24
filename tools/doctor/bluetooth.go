package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Observes why a Bluetooth controller stops connecting after a restart. It
// only reports what the system log says: docs/06-bluetooth.md.

const (
	shownStarts  = 5
	bluetoothDoc = "docs/06-bluetooth.md"
)

// adapter is the Bluetooth adapter in use. id and port are for USB ones only.
type adapter struct{ name, id, port string }

// plug is one stay of the adapter in a USB port: from the start of the PC, or
// from being plugged in, until it is unplugged.
type plug struct {
	port    string
	state   string // "old", "fresh", or "" when the log does not tell
	noPatch bool   // Linux has no firmware update for it
	garbled int    // corrupted packets from the adapter
	failed  int    // connections that failed
	at      time.Time
	worked  time.Time // the first controller, zero when there was none
}

type pcStart struct {
	at    time.Time
	plugs []plug
}

func (c config) checkBluetooth() []row {
	a, found := findAdapter()
	if !found {
		return []row{{info, "Adapter", "none found", ""}}
	}
	if a.port == "" {
		return []row{{info, "Adapter", "not on USB · no history", ""}, controllerRow(plug{})}
	}
	rows := []row{{info, "Adapter", a.name + " · USB port " + a.port, ""}}
	starts := bluetoothHistory(a.id)
	if len(starts) == 0 {
		return append(rows, controllerRow(plug{}), row{info, "Last starts", "nothing in the system log", ""})
	}
	latest := starts[len(starts)-1]
	now := latest.plugs[len(latest.plugs)-1]
	switch now.state {
	case "old":
		rows = append(rows, row{info, "Adapter state", "old · the restart did not reset it", ""})
	case "fresh":
		rows = append(rows, row{info, "Adapter state", "fresh · reset by plugging it in or by a cold start", ""})
	}
	if now.noPatch {
		rows = append(rows, row{info, "Firmware", "original · Linux has no update for it", ""})
	}
	rows = append(rows, controllerRow(now), row{info, "Last starts", "port, state, then ✓ worked  ✗ failed  – not tried", ""})
	for i := len(starts) - 1; i >= max(0, len(starts)-shownStarts); i-- {
		rows = append(rows, row{info, starts[i].at.Format("2 Jan 15:04"), starts[i].String(), ""})
	}
	return rows
}

func controllerRow(now plug) row {
	const label = "Controller"
	switch {
	case controllerConnected():
		return row{good, label, "connected", ""}
	case now.worked.IsZero() && now.garbled+now.failed > 0:
		return row{warn, label, fmt.Sprintf("cannot connect · failed tries: %d · garbled packets: %d", now.failed, now.garbled),
			"Before you move the adapter, do the next test in " + bluetoothDoc + "."}
	}
	return row{info, label, "none connected", ""}
}

// String is the story of one start: 1-1 old ✗ → 5-1 fresh ✓ 29 s.
func (s pcStart) String() string {
	var parts []string
	for i, p := range s.plugs {
		text := p.port
		if p.state != "" {
			text += " " + p.state
		}
		switch {
		case !p.worked.IsZero():
			text += " ✓"
			if i > 0 { // from the start of the PC it only tells when someone sat down
				text += " " + duration(p.worked.Sub(p.at))
			}
		case p.garbled+p.failed > 0:
			text += " ✗"
		default:
			text += " –"
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, " → ")
}

func duration(d time.Duration) string {
	if d < 2*time.Minute {
		return fmt.Sprintf("%.0f s", d.Seconds())
	}
	return fmt.Sprintf("%.0f min", d.Minutes())
}

func findAdapter() (adapter, bool) {
	links, _ := filepath.Glob("/sys/class/bluetooth/hci*")
	for _, link := range links {
		if strings.Contains(filepath.Base(link), ":") {
			continue // a connection, not an adapter
		}
		dir, err := filepath.EvalSymlinks(filepath.Join(link, "device"))
		if err != nil {
			continue
		}
		dir = filepath.Dir(dir) // from the USB interface to the device
		vendor, product := readLine(filepath.Join(dir, "idVendor")), readLine(filepath.Join(dir, "idProduct"))
		if vendor == "" {
			return adapter{}, true
		}
		a := adapter{name: readLine(filepath.Join(dir, "product")), id: vendor + ":" + product, port: filepath.Base(dir)}
		if a.name == "" {
			a.name = a.id
		}
		return a, true
	}
	return adapter{}, false
}

// controllerConnected looks for a joystick on the Bluetooth bus.
func controllerConnected() bool {
	data, _ := os.ReadFile("/proc/bus/input/devices")
	for device := range strings.SplitSeq(string(data), "\n\n") {
		if strings.Contains(device, "Bus=0005") && joystickRE.MatchString(device) {
			return true
		}
	}
	return false
}

var (
	joystickRE = regexp.MustCompile(`(?m)^H: Handlers=.*\bjs\d`)
	pluggedRE  = regexp.MustCompile(`^usb (\S+): New USB device found.*idVendor=(\w+), idProduct=(\w+)`)
	adapterRE  = regexp.MustCompile(`^Bluetooth: hci\d+: (.*)`)
	broadcomRE = regexp.MustCompile(`^BCM\w* \([\d.]+\) build \d+`)
	failedRE   = regexp.MustCompile(`control_connect_cb\(\) connect to `)
	// Any input device on the Bluetooth bus, 0005.
	inputRE = regexp.MustCompile(`^input: .* as \S*/0005:`)
)

// bluetoothHistory reads every start that is still in the system log.
func bluetoothHistory(id string) []pcStart {
	cmd := exec.Command("journalctl", "--quiet", "--no-pager", "--output=json", "--output-fields=MESSAGE",
		"--grep=New USB device found|Bluetooth: hci|control_connect_cb|^input: ", "_TRANSPORT=kernel", "+", "_COMM=bluetoothd")
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil
	}
	starts := parseHistory(out, id)
	_ = cmd.Wait() // it fails when nothing matches
	return starts
}

func parseHistory(log io.Reader, id string) []pcStart {
	var (
		starts   []pcStart
		boot     string
		previous string // what the adapter said last
	)
	for lines := bufio.NewScanner(log); lines.Scan(); {
		var e struct {
			Message string `json:"MESSAGE"`
			Boot    string `json:"_BOOT_ID"`
			Time    string `json:"__REALTIME_TIMESTAMP"`
		}
		if json.Unmarshal(lines.Bytes(), &e) != nil {
			continue // not text
		}
		us, _ := strconv.ParseInt(e.Time, 10, 64)
		at := time.UnixMicro(us)
		if e.Boot != boot {
			boot = e.Boot
			starts = append(starts, pcStart{at: at})
		}
		s := &starts[len(starts)-1]
		if m := pluggedRE.FindStringSubmatch(e.Message); m != nil {
			if m[2]+":"+m[3] == id {
				s.plugs = append(s.plugs, plug{port: m[1], at: at})
			}
			continue
		}
		if len(s.plugs) == 0 {
			continue
		}
		p := &s.plugs[len(s.plugs)-1]
		if m := adapterRE.FindStringSubmatch(e.Message); m != nil {
			switch said := m[1]; {
			case broadcomRE.MatchString(said):
				// Just before, it said its name: BCM... from the factory, or
				// the one Linux gave it, which it forgets without power.
				if p.state == "" && previous != "" {
					p.state = "old"
					if strings.HasPrefix(previous, "BCM") {
						p.state = "fresh"
					}
				}
			case strings.Contains(said, "firmware Patch file not found"):
				p.noPatch = true
			case said == "corrupted ACL packet":
				p.garbled++
			}
			previous = m[1]
			continue
		}
		switch {
		case failedRE.MatchString(e.Message):
			p.failed++
		case inputRE.MatchString(e.Message) && p.worked.IsZero():
			p.worked = at
		}
	}
	known := starts[:0]
	for _, s := range starts {
		if len(s.plugs) > 0 { // otherwise its beginning is no longer in the log
			known = append(known, s)
		}
	}
	return known
}
