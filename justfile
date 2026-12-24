# Bloodborne seamless co-op on CachyOS.
#
#   doctor    show what this PC has, and whether it is ready to play
#   ping      check that GitHub and the game server answer
#   download  fetch Nightwatch, Bloodborne or both, without installing (also: get, pull)
#   install   download what is missing, then install it
#   record    record every session, to find out why a PC freezes
#   pad       make the game see the controller in party games
#   crash     let a frozen PC restart itself and save a crash report (asks for the sudo password)
#   update    get the newest version of this repo
#   build     rebuild bin/doctor after changing tools/doctor (needs Go)
#
# Every command first looks for updates of this repo, in the background.
# doctor only reads, and keeps a cache of checksums in ~/.cache/bloodborne-doctor.
# `just doctor --full` ignores the cache and reads every game file again.
# The install steps are in docs/02-install-guide.md.
# Different folders? Set them for one run:
#   GAME_DIR=/mnt/games/CUSA03173 just doctor
# Or for every run, in .env, which git ignores. GAME_SOURCE, the game server, belongs there too.
# After changing NIGHTWATCH_DIR or RECORD_DIR, or moving this repo, run `just record on` and `just pad on` again.

set dotenv-load
set shell := ["bash", "-euo", "pipefail", "-c"]

# Everyone in a party needs exactly this Nightwatch version.
export NIGHTWATCH_VERSION := "0.3.4"
export NIGHTWATCH_DIR := env("NIGHTWATCH_DIR", env("HOME") / "games" / "NightwatchCoop")
export GAME_DIR := env("GAME_DIR", env("HOME") / "games" / "CUSA03173")
export DOWNLOAD_DIR := env("DOWNLOAD_DIR", env("HOME") / "games")
export RECORD_DIR := env("RECORD_DIR", env("HOME") / "games" / "crash-logs")
# The patched NVIDIA driver, see docs/04-incident-2026-12-24.md.
export DRIVER_FIX_DIR := env("DRIVER_FIX_DIR", env("HOME") / "games" / "driver-fix")
export REPO_DIR := justfile_directory()

# just evaluates this before any recipe, so every command looks for updates. It never waits for the network.
_updates := `tools/update.sh check || true`

games := justfile_directory() / "tools" / "games.sh"
recorder := justfile_directory() / "tools" / "record.sh"
pad := justfile_directory() / "tools" / "pad.py"
crash := justfile_directory() / "tools" / "crash.sh"
updater := justfile_directory() / "tools" / "update.sh"
src := justfile_directory() / "tools" / "doctor"
# Committed for now, so that nobody needs Go to run it.
bin := justfile_directory() / "bin" / "doctor"

# The comment above each recipe is its help text. Up to 28 characters keeps `just` within 50 columns.

# Show this list
help:
    @just --justfile {{ quote(justfile()) }} --list --unsorted --no-aliases
    @echo
    @echo "app: nightwatch or bloodborne. Empty: both."

# Is this PC ready to play?
[no-exit-message]
doctor *args:
    @{{ quote(bin) }} {{ args }}

# Check the servers answer
[no-exit-message]
ping app="":
    @{{ quote(games) }} ping {{ quote(app) }}

# Download only
[no-exit-message]
download app="":
    @{{ quote(games) }} download {{ quote(app) }}

alias get := download
alias pull := download

# Download, install or update
[no-exit-message]
install app="":
    @{{ quote(games) }} install {{ quote(app) }}

# Log freezes: on, off, status
[no-exit-message]
record set="":
    @{{ quote(recorder) }} {{ quote(set) }}

# Crash reports: on, off
[no-exit-message]
crash set="":
    @{{ quote(crash) }} {{ quote(set) }}

# Fix controller: on, off
[no-exit-message]
pad set="":
    @{{ quote(pad) }} {{ quote(set) }}

# Update this repo
[no-exit-message]
update:
    @{{ quote(updater) }} pull

# Rebuild doctor (needs Go)
[no-exit-message]
build:
    #!/usr/bin/env bash
    set -euo pipefail
    if ! command -v go >/dev/null; then
        echo "just build needs Go: sudo pacman -S go" >&2
        exit 1
    fi
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOTOOLCHAIN=local go build -C {{ quote(src) }} \
        -trimpath -buildvcs=false -ldflags='-s -w' -o {{ quote(bin) }} .
    echo "Built bin/doctor"
