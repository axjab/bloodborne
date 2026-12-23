#!/usr/bin/env bash
# just inspect: show the facts, without judging them (that is doctor's job).
# Read-only. Prints no user name, IP address or serial number by itself, but
# folder paths can contain your user name: look before posting the output.
set -uo pipefail
# shellcheck source=tools/lib.sh
source "$(dirname -- "${BASH_SOURCE[0]}")/lib.sh"

row() { printf '  %-12s %s\n' "$1" "${2:-unknown}"; }
size_of() { du -shL -- "$1" 2>/dev/null | cut -f1; }

echo "PC"
row OS "$(sed -n 's/^PRETTY_NAME="\{0,1\}\([^"]*\)"\{0,1\}$/\1/p' /etc/os-release), kernel $(uname -r)"
row CPU "$(sed -n 's/^model name[[:space:]]*: //p' /proc/cpuinfo | head -n1)"
row Memory "$(awk '/^MemTotal/ { printf "%.0f GiB", $2 / 1048576 }' /proc/meminfo)"
if command -v lspci >/dev/null; then
    while read -r gpu; do row GPU "$gpu"; done < <(lspci | sed -nE 's/^[^ ]+ (VGA compatible|3D|Display) controller: //p')
else
    row GPU "$(gpu_vendors | paste -sd' ')"
fi
vram=$(vram_mib)
row "Video memory" "${vram:+$vram MiB}"
if driver=$(nvidia-smi --query-gpu=driver_version --format=csv,noheader 2>/dev/null); then
    row Driver "NVIDIA $driver"
elif command -v pacman >/dev/null; then
    row Driver "$(pacman -Q mesa 2>/dev/null)"
fi

echo "Proton"
found=
while read -r _ name; do
    found=1
    row "" "$name"
done < <(protons)
[[ -n $found ]] || row "" "none found"

echo "Nightwatch"
row Folder "$NIGHTWATCH_DIR"
if [[ -d $NIGHTWATCH_DIR ]]; then
    row Version "$(nightwatch_installed_version) (party version: $NIGHTWATCH_VERSION)"
    if in_steam; then row Steam "in the library"; else row Steam "not in the library"; fi
    for s in savedata:Solo savedata_party:Co-op save_backups:Backup; do
        dir=$NIGHTWATCH_DIR/user/${s%%:*}
        if [[ -d $dir ]]; then
            row "${s#*:} saves" "$(size_of "$dir"), last changed $(find "$dir" -type f -printf '%TY-%Tm-%Td %TH:%TM\n' | sort | tail -n1)"
        else
            row "${s#*:} saves" "none"
        fi
    done
else
    row Version "not installed"
fi

echo "Game"
row Folder "$GAME_DIR"
if [[ -d $GAME_DIR ]]; then
    row Edition "$(game_id)"
    row Version "$(game_version)"
    row Size "$(size_of "$GAME_DIR") in $(find -L "$GAME_DIR" -type f | wc -l) files"
    row eboot.bin "$(stat -Lc '%s bytes' -- "$GAME_DIR/eboot.bin" 2>/dev/null || echo missing)"
else
    row Version "not present"
fi
row "Free space" "$(free_gib "$GAME_DIR") GiB"
