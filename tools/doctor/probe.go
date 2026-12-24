package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Read-only lookups behind the checks.

const (
	gib           = 1 << 30
	nightwatchExe = "Nightwatch Co-op.exe"
)

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func readLine(path string) string {
	data, _ := os.ReadFile(path)
	line, _, _ := strings.Cut(string(data), "\n")
	return strings.TrimSpace(line)
}

// short writes a path under the home folder as ~/..., which also keeps the
// user name out of a report that gets shared.
func (c config) short(path string) string {
	if rest, ok := strings.CutPrefix(path, c.home+"/"); ok {
		return "~/" + rest
	}
	return path
}

func size(n uint64) string {
	switch {
	case n >= 10*gib:
		return fmt.Sprintf("%.0f GB", float64(n)/gib)
	case n >= gib:
		return strings.Replace(fmt.Sprintf("%.1f GB", float64(n)/gib), ".0", "", 1)
	case n >= 1<<20:
		return fmt.Sprintf("%.0f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%d KB", (n+1023)>>10)
}

func osName() string {
	data, _ := os.ReadFile("/etc/os-release")
	for line := range strings.Lines(string(data)) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "PRETTY_NAME="); ok {
			return strings.Trim(v, `"'`)
		}
	}
	return "Linux"
}

var cpuNoise = regexp.MustCompile(`\((R|TM)\)| CPU| @.*| \d+-Core Processor`)

func cpuInfo() (name string, avx bool) {
	name = "unknown"
	data, _ := os.ReadFile("/proc/cpuinfo")
	for line := range strings.Lines(string(data)) {
		key, value, _ := strings.Cut(line, ":")
		switch strings.TrimSpace(key) {
		case "model name":
			name = strings.Join(strings.Fields(cpuNoise.ReplaceAllString(value, "")), " ")
		case "flags":
			return name, slices.Contains(strings.Fields(value), "avx")
		}
	}
	return name, false
}

func memTotal() uint64 {
	f := strings.Fields(readLine("/proc/meminfo")) // MemTotal: N kB
	if len(f) < 2 {
		return 0
	}
	kib, _ := strconv.ParseUint(f[1], 10, 64)
	return kib << 10
}

type gpu struct {
	vendor, name, driver string
	vulkan               bool
	vulkanPackage        string
}

var (
	cardRE    = regexp.MustCompile(`^card\d+$`)
	lspciRE   = regexp.MustCompile(`^(\S+) [^:]+: (.+)$`)
	bracketRE = regexp.MustCompile(`\[([^\[\]]+)\]`)
)

// findGPUs lists the graphics cards the kernel drives, dedicated ones first.
func findGPUs() []gpu {
	names := map[string]string{} // PCI address -> marketing name
	if out, err := exec.Command("lspci", "-D").Output(); err == nil {
		for line := range strings.Lines(string(out)) {
			if m := lspciRE.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
				// The name is the last [...]; AMD has "[AMD/ATI]" before it.
				if b := bracketRE.FindAllStringSubmatch(m[2], -1); b != nil {
					names[m[1]] = b[len(b)-1][1]
				}
			}
		}
	}
	var gpus []gpu
	entries, _ := os.ReadDir("/sys/class/drm")
	for _, e := range entries {
		if !cardRE.MatchString(e.Name()) {
			continue
		}
		device, err := filepath.EvalSymlinks(filepath.Join("/sys/class/drm", e.Name(), "device"))
		if err != nil {
			continue
		}
		var g gpu
		var icd string
		switch readLine(filepath.Join(device, "vendor")) {
		case "0x10de":
			g, icd = gpu{vendor: "NVIDIA", vulkanPackage: "nvidia-utils", driver: nvidiaSMI("driver_version")}, "nvidia_icd*.json"
		case "0x1002":
			g, icd = gpu{vendor: "AMD", vulkanPackage: "vulkan-radeon"}, "radeon_icd*.json"
		case "0x8086":
			g, icd = gpu{vendor: "Intel", vulkanPackage: "vulkan-intel"}, "intel_icd*.json"
		default:
			continue
		}
		g.name = g.vendor + " graphics"
		if n := names[filepath.Base(device)]; n != "" && n != "AMD/ATI" {
			g.name = g.vendor + " " + n
		}
		for _, dir := range []string{"/usr/share/vulkan/icd.d", "/etc/vulkan/icd.d"} {
			if found, _ := filepath.Glob(filepath.Join(dir, icd)); len(found) > 0 {
				g.vulkan = true
			}
		}
		gpus = append(gpus, g)
	}
	slices.SortStableFunc(gpus, func(a, b gpu) int {
		rank := map[string]int{"Intel": 1}
		return rank[a.vendor] - rank[b.vendor]
	})
	return gpus
}

// nvidiaSMI asks for one property of the first card; "" when it cannot.
func nvidiaSMI(property string) string {
	out, err := exec.Command("nvidia-smi", "--query-gpu="+property, "--format=csv,noheader,nounits").Output()
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line)
}

// videoMemory is the largest card's dedicated memory, or 0 if unknown.
func videoMemory() uint64 {
	mib, _ := strconv.ParseUint(nvidiaSMI("memory.total"), 10, 64)
	most := mib << 20
	files, _ := filepath.Glob("/sys/class/drm/card*/device/mem_info_vram_total")
	for _, f := range files {
		n, _ := strconv.ParseUint(readLine(f), 10, 64)
		most = max(most, n)
	}
	return most
}

// steamRoots are the existing Steam folders: the normal package, then Flatpak.
func (c config) steamRoots() []string {
	var roots []string
	for _, d := range []string{".local/share/Steam", ".var/app/com.valvesoftware.Steam/.local/share/Steam"} {
		if p := filepath.Join(c.home, d); exists(p) {
			roots = append(roots, p)
		}
	}
	return roots
}

type proton struct {
	major int
	name  string
}

var (
	libraryRE = regexp.MustCompile(`"path"\s+"([^"]+)"`)
	versionRE = regexp.MustCompile(`(\d+)[.-]\d`)
	buildRE   = regexp.MustCompile(`-\d{8}.*$`)
)

// protons lists the installed Proton versions, newest first.
func (c config) protons() []proton {
	globs := []string{"/usr/share/steam/compatibilitytools.d/*/version"}
	for _, root := range c.steamRoots() {
		globs = append(globs, filepath.Join(root, "compatibilitytools.d/*/version"))
		data, _ := os.ReadFile(filepath.Join(root, "steamapps/libraryfolders.vdf"))
		for _, m := range libraryRE.FindAllSubmatch(data, -1) {
			globs = append(globs, filepath.Join(string(m[1]), "steamapps/common/Proton*/version"))
		}
	}
	var all []proton
	for _, g := range globs {
		files, _ := filepath.Glob(g)
		for _, f := range files {
			// "<timestamp> <name>", such as "1796831738 experimental-11.0-20261209-x86_64"
			fields := strings.Fields(readLine(f))
			if len(fields) == 0 {
				continue
			}
			name := buildRE.ReplaceAllString(fields[len(fields)-1], "")
			m := versionRE.FindStringSubmatch(name)
			if m == nil {
				continue
			}
			major, _ := strconv.Atoi(m[1])
			if p := (proton{major, name}); !slices.Contains(all, p) {
				all = append(all, p)
			}
		}
	}
	slices.SortStableFunc(all, func(a, b proton) int { return b.major - a.major })
	return all
}

// localIPs lists the IPv4 addresses of real network cards, which leaves out
// VPNs, containers and virtual machines.
func localIPs() string {
	var found []string
	cards, _ := net.Interfaces()
	for _, card := range cards {
		if !exists(filepath.Join("/sys/class/net", card.Name, "device")) {
			continue
		}
		addrs, _ := card.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				found = append(found, fmt.Sprintf("%s (%s)", n.IP, card.Name))
			}
		}
	}
	if found == nil {
		return "none · not connected"
	}
	return strings.Join(found, " · ")
}

// ufwState reads whether UFW is on, and whether it accepts what no rule covers.
func ufwState(etc string) (enabled, accepts bool) {
	conf, _ := os.ReadFile(filepath.Join(etc, "ufw/ufw.conf"))
	defaults, _ := os.ReadFile(filepath.Join(etc, "default/ufw"))
	return ufwOnRE.Match(conf), ufwAcceptRE.Match(defaults)
}

var (
	ufwOnRE     = regexp.MustCompile(`(?mi)^ENABLED="?yes`)
	ufwAcceptRE = regexp.MustCompile(`(?m)^DEFAULT_INPUT_POLICY="?ACCEPT`)
)

// ufwSources lists who may reach the port, per protocol. It reads the comment
// UFW writes above each rule: "### tuple ### allow any 9307 0.0.0.0/0 any
// 192.168.0.0/24 in", which is action, protocol, port, destination, source
// port, source and direction. It does not weigh deny rules against them.
func ufwSources(rules string, port int) (tcp, udp []string) {
	for line := range strings.Lines(rules) {
		tuple, ok := strings.CutPrefix(line, "### tuple ### ")
		if !ok {
			continue
		}
		tuple, _, _ = strings.Cut(tuple, " comment=")
		f := strings.Fields(tuple)
		if len(f) < 7 || !strings.HasPrefix(f[0], "allow") || f[4] != "any" || !coversPort(f[2], port) {
			continue
		}
		direction, card, _ := strings.Cut(f[len(f)-1], "_")
		if direction != "in" {
			continue
		}
		from := f[5]
		if from == "0.0.0.0/0" {
			from = "anywhere"
		}
		if card != "" {
			from += " on " + card
		}
		if f[1] != "udp" && !slices.Contains(tcp, from) {
			tcp = append(tcp, from)
		}
		if f[1] != "tcp" && !slices.Contains(udp, from) {
			udp = append(udp, from)
		}
	}
	return tcp, udp
}

// coversPort understands UFW's "any", "9307", "80,9307" and "9300:9400".
func coversPort(spec string, port int) bool {
	if spec == "any" {
		return true
	}
	for part := range strings.SplitSeq(spec, ",") {
		first, last, ranged := strings.Cut(part, ":")
		if !ranged {
			last = first
		}
		from, err1 := strconv.Atoi(first)
		to, err2 := strconv.Atoi(last)
		if err1 == nil && err2 == nil && from <= port && port <= to {
			return true
		}
	}
	return false
}

func (c config) nightwatchVersion() string {
	data, _ := os.ReadFile(filepath.Join(c.nightwatch, "package.json"))
	var p struct{ Version string }
	// PowerShell can write a byte order mark, which JSON does not allow.
	json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &p)
	return p.Version
}

var guestInPlaceRE = regexp.MustCompile(`(?:^|[\s;,])BB_GUEST_IN_PLACE=([^\s;,]+)`)

// extraVariables reads "Extra variables" from the launcher's settings. They
// are in the Proton folder of its Steam shortcut; adding it to Steam again
// makes a new folder, so the newest settings count.
func (c config) extraVariables() (env string, ok bool) {
	var newest time.Time
	for _, root := range c.steamRoots() {
		files, _ := filepath.Glob(filepath.Join(root, "steamapps/compatdata/*/pfx/drive_c/users/steamuser/AppData/Roaming/nightwatch/settings.json"))
		for _, f := range files {
			st, err := os.Stat(f)
			if err != nil || !st.ModTime().After(newest) {
				continue
			}
			data, _ := os.ReadFile(f)
			var s struct {
				ExtraEnv string `json:"extra_env"`
			}
			if json.Unmarshal(data, &s) == nil {
				newest, env, ok = st.ModTime(), s.ExtraEnv, true
			}
		}
	}
	return env, ok
}

// lastGuestInPlace tells which value the latest game started with. The game
// logs a line only for 1, always before the line about its arenas.
func (c config) lastGuestInPlace() string {
	f, err := os.Open(filepath.Join(c.nightwatch, "logs/last_session.log"))
	if err != nil {
		return ""
	}
	defer f.Close()
	for lines := bufio.NewScanner(f); lines.Scan(); {
		switch line := lines.Text(); {
		case strings.Contains(line, "(BB_GUEST_IN_PLACE=1)"):
			return "1"
		case strings.HasPrefix(line, "Guest memory: GPU arenas of"):
			return "0"
		}
	}
	return ""
}

func (c config) inSteam() bool {
	for _, root := range c.steamRoots() {
		files, _ := filepath.Glob(filepath.Join(root, "userdata/*/config/shortcuts.vdf"))
		for _, f := range files {
			if data, _ := os.ReadFile(f); bytes.Contains(data, []byte(nightwatchExe)) {
				return true
			}
		}
	}
	return false
}

var (
	// TITLE_ID is the last CUSA value but for user-defined ones: values are in
	// key order, and INSTALL_DIR_SAVEDATA, the save folder, comes before it.
	editionRE = regexp.MustCompile(`\x00(CUSA\d{5})\x00`)
	appVerRE  = regexp.MustCompile(`\x00(\d\d\.\d\d)\x00`)
)

// gameInfo reads the edition and update version from param.sfo. The file
// stores its values in key order, so APP_VER, the update, is the first value
// of the form 01.09; VERSION, the disc's, comes later.
func (c config) gameInfo() (edition, version string) {
	data, _ := os.ReadFile(filepath.Join(c.game, "sce_sys/param.sfo"))
	if all := editionRE.FindAllSubmatch(data, -1); all != nil {
		edition = string(all[len(all)-1][1])
	}
	if m := appVerRE.FindSubmatch(data); m != nil {
		version = string(m[1])
	}
	return edition, version
}

type tree struct {
	files  int
	bytes  uint64
	newest time.Time
}

// scan adds up the files below dir, which may itself be a link.
func scan(dir string) tree {
	var t tree
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return t
	}
	filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if st, err := d.Info(); err == nil {
			t.files++
			t.bytes += uint64(st.Size())
			if st.ModTime().After(t.newest) {
				t.newest = st.ModTime()
			}
		}
		return nil
	})
	return t
}

// freeSpace is what the disk that holds, or would hold, path has left.
func freeSpace(path string) uint64 {
	for !exists(path) && path != filepath.Dir(path) {
		path = filepath.Dir(path)
	}
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) != nil {
		return 0
	}
	return st.Bavail * uint64(st.Bsize)
}
