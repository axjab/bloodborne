package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	gameVersion = "01.09"
	gameEdition = "CUSA03173"
	minProton   = 10
	partyPort   = 9307 // TCP and UDP, on the host only
	// The game is about 29 GB; leave room for shaders and saves.
	neededBytes = 35 * gib
)

type status int

const (
	info status = iota // a fact with nothing to judge
	good
	warn
	bad
)

// row is one line of a card. advice says what to do about a warn or bad one.
type row struct {
	st                   status
	label, value, advice string
}

type section struct {
	title    string
	check    func() []row
	rows     []row
	progress *progress // nil when the check is quick
}

func (s *section) worst() status {
	st := good
	for _, r := range s.rows {
		st = max(st, r.st)
	}
	return st
}

type config struct {
	home, nightwatch, game, version string
	driverFix, records              string // the patched NVIDIA driver, the recordings of `just record`
	repo                            string // this repo
	cache                           string // checksums from the last check
	full                            bool   // read every file again
}

func loadConfig() (config, error) {
	c := config{
		home: os.Getenv("HOME"), nightwatch: os.Getenv("NIGHTWATCH_DIR"),
		game: os.Getenv("GAME_DIR"), version: os.Getenv("NIGHTWATCH_VERSION"),
		driverFix: os.Getenv("DRIVER_FIX_DIR"), records: os.Getenv("RECORD_DIR"),
		repo: os.Getenv("REPO_DIR"),
	}
	if slices.Contains([]string{c.home, c.nightwatch, c.game, c.version, c.driverFix, c.records, c.repo}, "") {
		return c, errors.New("run this with `just doctor`, which sets the folders and the version")
	}
	switch args := os.Args[1:]; {
	case len(args) == 1 && args[0] == "--full":
		c.full = true
	case len(args) > 0:
		return c, errors.New("the only option is --full, which reads every game file again")
	}
	dir := os.Getenv("XDG_CACHE_HOME")
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(c.home, ".cache")
	}
	c.cache = filepath.Join(dir, "bloodborne-doctor", "sums")
	return c, nil
}

func (c config) sections() []*section {
	p := new(progress)
	return []*section{
		{title: "This repo", check: c.checkRepo},
		{title: "This PC", check: c.checkPC},
		{title: "Freezes", check: c.checkFreezes},
		{title: "Bluetooth", check: c.checkBluetooth},
		{title: "Steam", check: c.checkSteam},
		{title: "Nightwatch", check: c.checkNightwatch},
		{title: "Game", check: func() []row { return c.checkGame(p) }, progress: p},
	}
}

// checkRepo waits a few seconds at most for the fetch that `just` started.
func (c config) checkRepo() []row {
	out, _ := exec.Command(filepath.Join(c.repo, "tools/update.sh"), "status").Output()
	state, count, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	switch state {
	case "current":
		return []row{{good, "Version", "up to date", ""}}
	case "behind":
		return []row{{warn, "Version", "outdated · new changes: " + count,
			"This report and the fixes may be out of date. Run just update (or git pull), then just doctor again."}}
	}
	return []row{{info, "Version", "could not look for updates", ""}}
}

func (c config) checkPC() []row {
	cpu, avx := cpuInfo()
	rows := []row{
		{info, "System", osName() + " · kernel " + readLine("/proc/sys/kernel/osrelease"), ""},
		{good, "Processor", cpu, ""},
		{info, "Memory", size(memTotal()), ""},
	}
	if !avx {
		rows[1].st, rows[1].advice = bad, "The game needs a processor with AVX. This one cannot run it."
	}

	gpus := findGPUs()
	if len(gpus) == 0 {
		rows = append(rows, row{bad, "Graphics", "none found", "No NVIDIA, AMD or Intel graphics card was found."})
	}
	for _, g := range gpus {
		r := row{good, "Graphics", g.name, ""}
		if g.driver != "" {
			r.value += " · driver " + g.driver
		}
		switch {
		case !g.vulkan:
			r.st, r.value = bad, g.name+" · no Vulkan driver"
			if g.vendor == "Intel" && len(gpus) > 1 {
				r.st = warn // the other card plays the game
			}
			r.advice = "Install its Vulkan driver: sudo pacman -S " + g.vulkanPackage
		case g.vendor == "NVIDIA" && g.driver == "":
			r.st, r.value = bad, g.name+" · driver not running"
			r.advice = "nvidia-smi cannot reach the driver. After a driver or kernel update, reboot."
		}
		rows = append(rows, r)
	}

	switch vram := videoMemory(); {
	case vram == 0:
		rows = append(rows, row{warn, "Video memory", "unknown", "Could not read it. 4 GB is the least to expect playable results with."})
	case vram <= 4*gib:
		rows = append(rows, row{warn, "Video memory", size(vram) + " · low", "Play at 1080p or lower, with an upscaler on."})
	default:
		rows = append(rows, row{good, "Video memory", size(vram), ""})
	}
	return rows
}

func (c config) checkSteam() []row {
	steam := row{good, "Steam", "installed", ""}
	if _, err := exec.LookPath("steam"); err != nil && len(c.steamRoots()) == 0 {
		steam = row{bad, "Steam", "not installed", "Install it: sudo pacman -S steam"}
	}
	// Steam downloads the Proton selected for a game when it first starts.
	proton := row{info, "Proton", "not installed yet · Steam gets it on first launch", ""}
	if all := c.protons(); len(all) > 0 {
		proton = row{good, "Proton", all[0].name, ""}
		if all[0].major < minProton {
			proton = row{bad, "Proton", all[0].name + " · too old",
				fmt.Sprintf("Nightwatch needs Proton %d or newer. In Steam, search your library for Proton and install one.", minProton)}
		}
		if n := len(all) - 1; n > 0 {
			proton.value += fmt.Sprintf(" · %d older", n)
		}
	}
	return []row{steam, proton}
}

func (c config) checkNightwatch() []row {
	folder := row{good, "Folder", c.short(c.nightwatch), ""}
	if !exists(filepath.Join(c.nightwatch, nightwatchExe)) {
		folder.st, folder.value = bad, "not in "+folder.value
		folder.advice = "Follow option B in docs/02-install-guide.md. If it is somewhere else, set NIGHTWATCH_DIR."
		return []row{folder}
	}
	version := row{good, "Version", c.nightwatchVersion(), ""}
	if version.value != c.version {
		if version.value == "" {
			version.value = "unknown"
		}
		version.st, version.value = bad, version.value+" · party uses "+c.version
		version.advice = "Everyone needs exactly " + c.version + ". Get that release (docs/02-install-guide.md, option B)."
	}
	library := row{good, "Steam library", "added", ""}
	if !c.inSteam() {
		library = row{warn, "Steam library", "not added yet",
			"In Steam: Games > Add a Non-Steam Game, pick " + nightwatchExe + ", then select Proton under Properties > Compatibility."}
	}
	rows := append([]row{version, folder, library, c.guestInPlace()}, c.saves()...)
	return append(rows, row{info, "Local IP", localIPs(), ""}, checkHosting("/etc"))
}

// guestInPlace shows BB_GUEST_IN_PLACE. 0 made the game much smoother on a
// card with 6 GB; with 4 GB it is not tested, so nothing is judged there
// (docs/04-incident-2026-12-24.md). A change only counts from the next game
// on, so it names both values.
func (c config) guestInPlace() row {
	set, value := "launcher settings not found", ""
	if env, ok := c.extraVariables(); ok {
		set = "not set in the launcher"
		if all := guestInPlaceRE.FindAllStringSubmatch(env, -1); all != nil {
			value = all[len(all)-1][1]
			set = "set to " + value + " in the launcher"
		}
	}
	used := "unknown"
	if v := c.lastGuestInPlace(); v != "" {
		used = v
	}
	st := info
	if value == "0" && used != "1" && videoMemory() > 4*gib {
		st = good
	}
	return row{st, "GUEST_IN_PLACE", set + " · latest game used: " + used, ""}
}

// checkHosting tells whether UFW lets guests in. Only a host needs that, so a
// closed port is not a problem to fix.
func checkHosting(etc string) row {
	r := row{info, "Hosting", "", ""}
	enabled, accepts := ufwState(etc)
	switch {
	case !enabled:
		r.value = "UFW is off"
		return r
	case accepts:
		r.value = "UFW lets everything in"
		return r
	}
	rules, err := os.ReadFile(filepath.Join(etc, "ufw/user.rules"))
	if err != nil {
		r.value = "UFW is on · cannot read its rules"
		return r
	}
	tcp, udp := ufwSources(string(rules), partyPort)
	var both []string
	for _, s := range tcp {
		if slices.Contains(udp, s) {
			both = append(both, s)
		}
	}
	switch {
	case len(both) > 0:
		r.st, r.value = good, fmt.Sprintf("port %d allowed in UFW from %s", partyPort, strings.Join(both, ", "))
	case len(tcp)+len(udp) > 0:
		r.value = fmt.Sprintf("port %d only partly open in UFW · needs TCP and UDP", partyPort)
	default:
		r.value = fmt.Sprintf("port %d closed in UFW · joining still works", partyPort)
	}
	return r
}

func (c config) saves() []row {
	var rows []row
	for _, s := range []struct{ label, dir string }{
		{"Co-op saves", "savedata_party"}, {"Solo saves", "savedata"}, {"Save backups", "save_backups"},
	} {
		if t := scan(filepath.Join(c.nightwatch, "user", s.dir)); t.files > 0 {
			rows = append(rows, row{info, s.label, size(t.bytes) + " · last played " + t.newest.Format("2 Jan 2006 15:04"), ""})
		}
	}
	if rows == nil {
		rows = []row{{info, "Saves", "none yet", ""}}
	}
	return rows
}

func (c config) checkGame(p *progress) []row {
	free := freeSpace(c.game)
	space := row{info, "Free space", size(free), ""}
	folder := row{good, "Folder", c.short(c.game), ""}
	if !exists(c.game) {
		folder.st, folder.value = bad, "not in "+folder.value
		folder.advice = "Put your own dump of the game there, with a clean 1.09 update. If it is somewhere else, set GAME_DIR."
		space.st = good
		if free < neededBytes {
			space.st, space.value = bad, size(free)+" · too little"
			space.advice = "The game needs about " + size(neededBytes) + ". Free some space, or set GAME_DIR to another disk."
		}
		return []row{folder, space}
	}
	rows := []row{folder}

	var missing []string
	for _, f := range []string{"eboot.bin", "sce_module", "sce_sys", "dvdroot_ps4"} {
		if !exists(filepath.Join(c.game, f)) {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		rows = append(rows, row{bad, "Files", "missing " + strings.Join(missing, ", "),
			"These must be directly inside the game folder. Check that the dump is complete and not one folder deeper."})
	} else {
		t := scan(c.game)
		rows = append(rows, row{good, "Files", fmt.Sprintf("%s in %d files", size(t.bytes), t.files), ""})
	}

	edition, version := c.gameInfo()
	if eboot := filepath.Join(c.game, "eboot.bin"); exists(eboot) {
		r := row{good, "eboot.bin", "clean 1.09, checksum matches", ""}
		if sum, err := imageSum(eboot); err != nil {
			r = row{bad, "eboot.bin", "unreadable", "It is damaged or not decrypted (" + err.Error() + "). Copy it again from the 1.09 update."}
		} else if sum != cleanImage {
			r = row{bad, "eboot.bin", "not the clean 1.09 program",
				"It is another version, or patched, such as a 60 FPS package. Copy the clean one from the 1.09 update. Nightwatch adds 60 FPS itself."}
		} else {
			version = gameVersion // param.sfo can still say 01.00
		}
		rows = append(rows, r)
	}
	if len(missing) == 0 {
		rows = append(rows, c.checkSums(edition, p)...)
	}

	switch version {
	case gameVersion:
		rows = append(rows, row{good, "Update", "1.09", ""})
	case "":
		rows = append(rows, row{warn, "Update", "unknown", "Could not read the version from sce_sys/param.sfo. It should be 1.09."})
	default:
		rows = append(rows, row{bad, "Update", strings.TrimPrefix(version, "0") + " · needs 1.09", "Copy the 1.09 update over the game folder and replace the existing files."})
	}
	switch edition {
	case gameEdition:
		rows = append(rows, row{good, "Edition", edition, ""})
	case "":
		rows = append(rows, row{warn, "Edition", "unknown", "Could not read it from sce_sys/param.sfo. Everyone should use " + gameEdition + "."})
	default:
		rows = append(rows, row{warn, "Edition", edition, "Everyone in the party should use the same edition, ideally " + gameEdition + "."})
	}
	return append(rows, space)
}

// checkSums compares every game file with the list for the supported edition.
func (c config) checkSums(edition string, p *progress) []row {
	if edition != gameEdition {
		return []row{{warn, "Checksums", "not checked", "The checksum list is only for " + gameEdition + " with update 1.09."}}
	}
	res, err := checkFiles(c.game, c.cache, c.full, p)
	if err != nil {
		return []row{{bad, "Checksums", "could not check", "Reading the game files failed: " + strings.ReplaceAll(err.Error(), c.home, "~")}}
	}
	sums := row{good, "Checksums", fmt.Sprintf("all %d game files match", res.matching), ""}
	if res.read == 0 {
		sums.value += " · unchanged since last check"
	}
	if broken := slices.Concat(res.missing, res.changed); len(broken) > 0 {
		sums = row{bad, "Checksums", fmt.Sprintf("%d missing, %d different", len(res.missing), len(res.changed)),
			"Copy these again from your base game dump, then the 1.09 update over it: " + some(broken) + "."}
	}
	rows := []row{sums}
	if n := len(res.extra); n > 0 {
		rows = append(rows, row{warn, "Extra files", fmt.Sprintf("%d not from the game", n),
			"Remove them if you did not add them on purpose. Mods belong in Nightwatch's own mods folder: " + some(res.extra) + "."})
	}
	return rows
}

// some names the first few paths and counts the rest.
func some(paths []string) string {
	const most = 3
	if len(paths) <= most {
		return strings.Join(paths, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(paths[:most], ", "), len(paths)-most)
}
