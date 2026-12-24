# Bloodborne seamless co-op on CachyOS.
#
#   doctor    show what this PC has, and whether it is ready to play
#   build     rebuild bin/doctor after changing tools/doctor (needs Go)
#
# doctor only reads, and keeps a cache of checksums in ~/.cache/bloodborne-doctor.
# `just doctor --full` ignores the cache and reads every game file again.
# The install steps are in docs/02-install-guide.md.
# Different folders? Set them for one run:
#   GAME_DIR=/mnt/games/CUSA03173 just doctor

set shell := ["bash", "-euo", "pipefail", "-c"]

# Everyone in a party needs exactly this Nightwatch version.
export NIGHTWATCH_VERSION := "0.3.4"
export NIGHTWATCH_DIR := env("NIGHTWATCH_DIR", env("HOME") / "games" / "NightwatchCoop")
export GAME_DIR := env("GAME_DIR", env("HOME") / "games" / "CUSA03173")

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
