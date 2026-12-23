# Bloodborne seamless co-op on CachyOS.
#
#   doctor    show what this PC has, and whether it is ready to play
#
# doctor only reads. The install steps are in docs/02-install-guide.md.
# Different folders? Set them for one run:
#   GAME_DIR=/mnt/games/CUSA03173 just doctor

set shell := ["bash", "-euo", "pipefail", "-c"]

# Everyone in a party needs exactly this Nightwatch version.
export NIGHTWATCH_VERSION := "0.3.4"
export NIGHTWATCH_DIR := env("NIGHTWATCH_DIR", env("HOME") / "games" / "NightwatchCoop")
export GAME_DIR := env("GAME_DIR", env("HOME") / "games" / "CUSA03173")

src := justfile_directory() / "tools" / "doctor"
bin := justfile_directory() / ".cache" / "bin" / "doctor"

# List recipes
help:
    @just --justfile {{ quote(justfile()) }} --list --unsorted

# Show what this PC has and whether it is ready to play (read-only)
[no-exit-message]
doctor: _build
    @{{ quote(bin) }}

# Build tools/doctor when it is missing or its source changed. The first
# build downloads its Charm modules.
[no-exit-message]
_build:
    #!/usr/bin/env bash
    set -euo pipefail
    src={{ quote(src) }} bin={{ quote(bin) }}
    if [[ -x $bin && -z $(find "$src" -newer "$bin" -print -quit) ]]; then exit 0; fi
    if ! command -v go >/dev/null; then
        if [[ -x $bin ]]; then
            echo "note: tools/doctor changed, but Go is not installed; running the older build" >&2
            exit 0
        fi
        echo "just doctor needs Go to build itself once: sudo pacman -S go" >&2
        exit 1
    fi
    echo "Building doctor..." >&2
    CGO_ENABLED=0 GOTOOLCHAIN=local go build -C "$src" -trimpath -o "$bin" .
