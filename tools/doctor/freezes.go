package main

import (
	"bytes"
	"compress/flate"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Checks for the NVIDIA driver bug that freezes the whole PC, and for what is
// needed to find the cause of the next freeze: docs/04-incident-2026-12-24.md.

const (
	modulesDir  = "/usr/lib/modules"
	firmwareDir = "/usr/lib/firmware/nvidia"
	patchedPath = "updates/driver-fix/nvidia.ko.zst" // below modulesDir/<kernel>
	efivarsDir  = "/sys/firmware/efi/efivars"
	crashConfig = "/etc/limine-entry-tool.d/crash-reports.conf" // `just crash on` writes it
	freezeDoc   = "docs/04-incident-2026-12-24.md"
	// The bug is in every version between these. Raise the second one only
	// after checking memdescDestroy in the source of the newer version.
	firstBuggyMajor = 580
	lastBuggyMajor  = 621
)

// module is a patched NVIDIA module: a built one, or one that is installed.
type module struct{ path, kernel, driver string }

// driverState is what the verdict about the driver needs to know.
type driverState struct {
	kernel    string // the running one
	driver    string // the running version, "" when it is not loaded
	runsPatch bool   // the running driver is the patched one for this kernel
	installed []module
	built     []module // ready to install on this PC
	otherSets int      // built for another kernel or driver
}

func (c config) checkFreezes() []row {
	rows := []row{}
	if hasNVIDIA() {
		s := c.driverState()
		rows = append(rows, c.judgeDriver(s))
		if s.runsPatch {
			rows = append(rows, patchAtWork())
		}
	} else {
		rows = append(rows, row{info, "Driver bug", "no NVIDIA card · not affected", ""})
	}
	reports := row{good, "Crash reports", "on · a frozen PC restarts itself and saves one", ""}
	if !crashReportsOn() {
		reports = row{warn, "Crash reports", "off · a freeze would leave no trace", "Turn them on: just crash on"}
		if exists(crashConfig) {
			reports.value, reports.advice = "not ready until a restart", "Restart the PC. If this stays, run just crash on again."
		}
	}
	rows = append(rows, reports)
	if last := lastReport(efivarsDir); last != "" {
		rows = append(rows, row{info, "Last report", last, ""})
	}
	if last := lastFreeze(c.records); last != "" {
		rows = append(rows, row{info, "Last freeze", last, ""})
	}
	recorder := row{good, "Recorder", "on", ""}
	if exec.Command("systemctl", "--user", "--quiet", "is-active", "nightwatch-recorder").Run() != nil {
		recorder = row{warn, "Recorder", "off", "Turn it on, so that a freeze can be examined: just record on"}
	}
	return append(rows, recorder)
}

func (c config) judgeDriver(s driverState) row {
	const label = "Driver bug"
	for _, m := range s.installed {
		if !exists(filepath.Join(firmwareDir, m.driver)) {
			return row{bad, label, "patched driver " + m.driver + " does not match this PC's",
				"The NVIDIA driver was updated. Remove the patch, restart, then build it again (" + freezeDoc + "):\n" + c.fixCommand(s, "remove")}
		}
	}
	if s.runsPatch {
		return row{good, label, "fixed · patched driver " + s.driver + " is running", ""}
	}
	if slices.ContainsFunc(s.installed, func(m module) bool { return m.kernel == s.kernel }) {
		return row{bad, label, "patch installed, but not running yet", "Restart the PC and start the same kernel, " + s.kernel + "."}
	}
	if len(s.installed) > 0 {
		k := s.installed[0].kernel
		return row{bad, label, "patch is for another kernel than this one",
			"Restart the PC and pick " + bootEntry(k) + " in the boot menu. The patch only works on kernel " + k + "."}
	}
	if s.driver == "" {
		return row{bad, label, "NVIDIA driver not running", "After a driver or kernel update, restart the PC."}
	}
	major, _ := strconv.Atoi(strings.Split(s.driver, ".")[0])
	if major < firstBuggyMajor || major > lastBuggyMajor {
		return row{info, label, "driver " + s.driver + " · not checked for the bug", ""}
	}
	r := row{warn, label, "driver " + s.driver + " can freeze the whole PC", ""}
	switch {
	case len(s.built) > 0:
		// Only a warning: the patch is optional, and blocks system updates.
		r.advice = "Optional, worth it if the whole PC freezes again: close the game and the launcher, install the patched driver, then restart with " + bootEntry(s.built[0].kernel) + ":\n" + c.fixCommand(s, "install")
	case s.otherSets > 0:
		r.advice = "The patched driver in " + c.short(c.driverFix) + " is for another kernel or driver. Build it again: " + freezeDoc + "."
	default:
		r.advice = "A patched driver exists, but it is not in " + c.short(c.driverFix) + ". How to build it: " + freezeDoc + "."
	}
	return r
}

// fixCommand is a line to copy, for the set that fits this PC.
func (c config) fixCommand(s driverState, action string) string {
	dir := c.driverFix
	if len(s.built) > 0 {
		dir = filepath.Dir(s.built[0].path)
	} else if sets := c.builtSets(); len(sets) > 0 {
		dir = filepath.Dir(sets[0])
	}
	return "sudo bash " + c.short(filepath.Join(dir, "driver-fix.sh")) + " " + action
}

// bootEntry names a kernel as the boot menu does: linux-cachyos-lts for
// 6.18.68-1-cachyos-lts.
func bootEntry(kernel string) string {
	if m := kernelRE.FindStringSubmatch(kernel); m != nil {
		return "linux-" + m[1]
	}
	return "kernel " + kernel
}

var kernelRE = regexp.MustCompile(`^[\d.]+-\d+-([a-z][a-z0-9-]*)$`)

func (c config) driverState() driverState {
	s := driverState{kernel: readLine("/proc/sys/kernel/osrelease"), driver: readLine("/sys/module/nvidia/version")}
	installed, _ := filepath.Glob(filepath.Join(modulesDir, "*", patchedPath))
	for _, path := range installed {
		m := moduleInfo(path)
		if !exists(filepath.Join(modulesDir, m.kernel, "kernel")) {
			continue // left over from a removed kernel
		}
		s.installed = append(s.installed, m)
		if m.kernel == s.kernel {
			running := runningBuildID()
			s.runsPatch = running != "" && running == fileBuildID(path)
		}
	}
	for _, path := range c.builtSets() {
		m := moduleInfo(path)
		if m.driver != "" && exists(filepath.Join(modulesDir, m.kernel, "kernel")) && exists(filepath.Join(firmwareDir, m.driver)) {
			s.built = append(s.built, m)
		} else {
			s.otherSets++
		}
	}
	return s
}

// builtSets finds the built modules: directly in the folder, or one per PC.
func (c config) builtSets() []string {
	direct, _ := filepath.Glob(filepath.Join(c.driverFix, "nvidia.ko.zst"))
	perPC, _ := filepath.Glob(filepath.Join(c.driverFix, "*", "nvidia.ko.zst"))
	return append(direct, perPC...)
}

func moduleInfo(path string) module {
	field := func(name string) string {
		out, _ := exec.Command("modinfo", "-F", name, path).Output()
		line, _, _ := strings.Cut(string(out), "\n")
		return strings.TrimSpace(line)
	}
	kernel, _, _ := strings.Cut(field("vermagic"), " ")
	return module{path, kernel, field("version")}
}

func hasNVIDIA() bool {
	devices, _ := filepath.Glob("/sys/bus/pci/devices/*")
	return slices.ContainsFunc(devices, func(d string) bool {
		return readLine(filepath.Join(d, "vendor")) == "0x10de" && strings.HasPrefix(readLine(filepath.Join(d, "class")), "0x03")
	})
}

// The build ID tells the patched driver from the normal one, which has the
// same version.
func runningBuildID() string {
	note, _ := os.ReadFile("/sys/module/nvidia/notes/.note.gnu.build-id")
	return noteID(note)
}

func fileBuildID(path string) string {
	data, err := exec.Command("zstd", "-dcq", path).Output()
	if err != nil {
		return ""
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	s := f.Section(".note.gnu.build-id")
	if s == nil {
		return ""
	}
	note, _ := s.Data()
	return noteID(note)
}

// noteID reads the ID from an ELF note: three lengths, "GNU\0", then the ID.
func noteID(note []byte) string {
	if len(note) < 16 {
		return ""
	}
	n := int(binary.LittleEndian.Uint32(note[4:]))
	if n == 0 || len(note) < 16+n {
		return ""
	}
	return fmt.Sprintf("%x", note[16:16+n])
}

var chainRE = regexp.MustCompile(`memdesc-fix: freed a chain of (\d+)`)

// patchAtWork reads the line the patch logs when it frees a long chain, which
// is what crashes the normal driver.
func patchAtWork() row {
	out, _ := exec.Command("journalctl", "-k", "-b", "--no-pager", "-o", "cat", "-g", "memdesc-fix").Output()
	longest := 0
	for _, m := range chainRE.FindAllSubmatch(out, -1) {
		n, _ := strconv.Atoi(string(m[1]))
		longest = max(longest, n)
	}
	if longest == 0 {
		return row{info, "Patch at work", "not needed since this PC started", ""}
	}
	return row{info, "Patch at work", fmt.Sprintf("yes · chain of %d (a crash had 486)", longest), ""}
}

func crashReportsOn() bool {
	return readLine("/proc/sys/kernel/panic_on_oops") == "1" &&
		readLine("/proc/sys/kernel/panic") != "0" &&
		readLine("/proc/sys/kernel/hardlockup_panic") == "1" &&
		readLine("/proc/sys/kernel/watchdog") == "1" &&
		readLine("/sys/module/efi_pstore/parameters/pstore_disable") == "N"
}

var (
	// dump-type0-<part>-<count>-<time>-<C if compressed>-<GUID>
	dumpRE  = regexp.MustCompile(`^dump-type0-\d+-\d+-(\d+)-([A-Z])-`)
	causeRE = regexp.MustCompile(`(?m)^<\d>\[[ \d.]+\] ((?:BUG:|Oops:|watchdog:|Kernel panic).*)$`)
)

// lastReport sums up the newest crash report that Linux saved in the firmware.
func lastReport(dir string) string {
	entries, _ := os.ReadDir(dir)
	newest, text := int64(0), ""
	for _, e := range entries {
		m := dumpRE.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		at, _ := strconv.ParseInt(m[1], 10, 64)
		if at < newest {
			continue
		}
		if at > newest {
			newest, text = at, ""
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil || len(data) < 4 {
			continue
		}
		data = data[4:] // the attributes of the firmware variable
		if m[2] == "C" {
			data, _ = io.ReadAll(flate.NewReader(bytes.NewReader(data)))
		}
		text += string(data) + "\n"
	}
	if newest == 0 {
		return ""
	}
	cause := "unknown cause"
	if strings.Contains(text, "stack guard page was hit") && strings.Contains(text, "Comm: nv_queue") {
		cause = "the known NVIDIA driver bug"
	} else if m := causeRE.FindStringSubmatch(text); m != nil {
		cause = m[1]
	}
	return time.Unix(newest, 0).Format("2 Jan 15:04") + " · " + cause
}

var heartbeatRE = regexp.MustCompile(`^PC FROZE.*Last heartbeat: (\d\d:\d\d:\d\d)`)

// lastFreeze finds the newest recording that ended in a freeze.
func lastFreeze(records string) string {
	results, _ := filepath.Glob(filepath.Join(records, "20*", "RESULT.txt"))
	last, count := "", 0
	for _, path := range results { // sorted, and the folder name is the start
		m := heartbeatRE.FindStringSubmatch(readLine(path))
		start, err := time.Parse("2006-01-02_15-04-05", filepath.Base(filepath.Dir(path)))
		if m == nil || err != nil {
			continue
		}
		count++
		clock, _ := time.Parse(time.TimeOnly, m[1])
		end := time.Date(start.Year(), start.Month(), start.Day(), clock.Hour(), clock.Minute(), clock.Second(), 0, time.UTC)
		if end.Before(start) {
			end = end.AddDate(0, 0, 1) // played past midnight
		}
		last = fmt.Sprintf("%s · %d min into the game", end.Format("2 Jan 15:04"), int(end.Sub(start).Minutes()))
	}
	if count > 1 {
		last += fmt.Sprintf(" · %d recorded", count)
	}
	return last
}
