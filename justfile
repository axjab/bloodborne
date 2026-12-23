# Bloodborne seamless co-op on CachyOS: checks for the PC and for this repo.
#
#   doctor    is this PC ready to play? (read-only)
#   inspect   show what is installed, without judging it (read-only)
#   check     check this repo's scripts and doc links (read-only, offline)
#
# Nothing here installs, copies or changes anything. The steps are in
# docs/02-install-guide.md. Different folders? Set them for one run:
#   GAME_DIR=/mnt/games/CUSA03173 just doctor

set shell := ["bash", "-euo", "pipefail", "-c"]

# Everyone in a party needs exactly this Nightwatch version.
export NIGHTWATCH_VERSION := "0.3.4"
export NIGHTWATCH_DIR := env("NIGHTWATCH_DIR", env("HOME") / "Games" / "NightwatchCoop")
export GAME_DIR := env("GAME_DIR", env("HOME") / "Games" / "CUSA03173")

tools := justfile_directory() / "tools"

# List recipes
help:
    @just --justfile {{ quote(justfile()) }} --list --unsorted

# Diagnose this PC: is it ready to play? (read-only)
[no-exit-message]
doctor:
    @bash {{ quote(tools / "doctor.sh") }}

# Show hardware, Proton, Nightwatch, game and saves (read-only)
[no-exit-message]
inspect:
    @bash {{ quote(tools / "inspect.sh") }}

# Check this repo: script syntax and links between the docs (read-only)
[no-exit-message]
check:
    @bash {{ quote(tools / "check.sh") }}
