# Bloodborne seamless co-op on CachyOS.
#
#   doctor    show what this PC has, and whether it is ready to play
#   ping      check that GitHub and the game server answer
#   download  fetch Nightwatch, Bloodborne or both, without installing (also: get, pull)
#   install   download what is missing, then install it
#   record    record every session, to find out why a PC freezes
#   build     rebuild bin/doctor after changing tools/doctor (needs Go)
#
# doctor only reads, and keeps a cache of checksums in ~/.cache/bloodborne-doctor.
# `just doctor --full` ignores the cache and reads every game file again.
# The install steps are in docs/02-install-guide.md.
# Different folders? Set them for one run:
#   GAME_DIR=/mnt/games/CUSA03173 just doctor
# Or for every run, in .env, which git ignores. GAME_SOURCE, the game server, belongs there too.
# After changing NIGHTWATCH_DIR or RECORD_DIR, or moving this repo, run `just record on` again.

set dotenv-load
set shell := ["bash", "-euo", "pipefail", "-c"]

# Everyone in a party needs exactly this Nightwatch version.
export NIGHTWATCH_VERSION := "0.3.4"
export NIGHTWATCH_DIR := env("NIGHTWATCH_DIR", env("HOME") / "games" / "NightwatchCoop")
export GAME_DIR := env("GAME_DIR", env("HOME") / "games" / "CUSA03173")
export DOWNLOAD_DIR := env("DOWNLOAD_DIR", env("HOME") / "games")
export RECORD_DIR := env("RECORD_DIR", env("HOME") / "games" / "crash-logs")

games := justfile_directory() / "tools" / "games.sh"
recorder := justfile_directory() / "tools" / "record.sh"
src := justfile_directory() / "tools" / "doctor"
# Committed for now, so that nobody needs Go to run it.
bin := justfile_directory() / "bin" / "doctor"

# List recipes
help:
    @just --justfile {{ quote(justfile()) }} --list --unsorted

# Show what this PC has and whether it is ready to play (read-only)
[no-exit-message]
doctor *args:
    @{{ quote(bin) }} {{ args }}

# Check that the servers answer: just ping [nightwatch|bloodborne]
[no-exit-message]
ping app="":
    @{{ quote(games) }} ping {{ quote(app) }}

# Download without installing: just download [nightwatch|bloodborne]
[no-exit-message]
download app="":
    @{{ quote(games) }} download {{ quote(app) }}

alias get := download
alias pull := download

# Download what is missing, then install or update: just install [nightwatch|bloodborne]
[no-exit-message]
install app="":
    @{{ quote(games) }} install {{ quote(app) }}

# Record every session, to find out why a PC freezes: just record [on|off|status]
[no-exit-message]
record action="status":
    @{{ quote(recorder) }} {{ quote(action) }}

# Rebuild bin/doctor from tools/doctor (needs Go; commit the result)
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
