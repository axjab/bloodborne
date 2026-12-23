package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	// The clean 1.09 eboot.bin has this exact size (https://bbport.de/install/).
	cleanEbootSize = 93825704
	gameVersion    = "01.09"
	gameEdition    = "CUSA03173"
	minProton      = 10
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
	title string
	check func() []row
	rows  []row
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
}

func loadConfig() (config, error) {
	c := config{
		home: os.Getenv("HOME"), nightwatch: os.Getenv("NIGHTWATCH_DIR"),
		game: os.Getenv("GAME_DIR"), version: os.Getenv("NIGHTWATCH_VERSION"),
	}
	if c.home == "" || c.nightwatch == "" || c.game == "" || c.version == "" {
		return c, errors.New("run this with `just doctor`, which sets the folders and the version")
	}
	return c, nil
}

func (c config) sections() []*section {
	return []*section{
		{title: "This PC", check: c.checkPC},
		{title: "Steam", check: c.checkSteam},
		{title: "Nightwatch", check: c.checkNightwatch},
		{title: "Game", check: c.checkGame},
	}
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
	advice := fmt.Sprintf("Nightwatch needs Proton %d or newer. In Steam, search your library for Proton and install one.", minProton)
	proton := row{bad, "Proton", "not found", advice}
	if all := c.protons(); len(all) > 0 {
		proton = row{good, "Proton", all[0].name, ""}
		if all[0].major < minProton {
			proton = row{bad, "Proton", all[0].name + " · too old", advice}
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
			"In Steam: Games > Add a Non-Steam Game, pick " + nightwatchExe + ", then force Proton under Properties > Compatibility."}
	}
	return append([]row{version, folder, library}, c.saves()...)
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

func (c config) checkGame() []row {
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

	if st, err := os.Stat(filepath.Join(c.game, "eboot.bin")); err == nil {
		r := row{good, "eboot.bin", "size matches the clean 1.09 file", ""}
		if st.Size() != cleanEbootSize {
			r = row{bad, "eboot.bin", "not the clean 1.09 file",
				fmt.Sprintf("It is %d bytes instead of %d, so it is patched or not 1.09. Nightwatch needs the clean file and adds 60 FPS itself.", st.Size(), cleanEbootSize)}
		}
		rows = append(rows, r)
	}

	edition, version := c.gameInfo()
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
