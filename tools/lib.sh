# Read-only lookups shared by doctor.sh and inspect.sh. Sourced, not run.
# shellcheck shell=bash

: "${NIGHTWATCH_VERSION:?run this through just}"
: "${NIGHTWATCH_DIR:?run this through just}"
: "${GAME_DIR:?run this through just}"

# Existing Steam folders: the normal package, then Flatpak.
steam_roots() {
    local d
    for d in "$HOME/.local/share/Steam" "$HOME/.var/app/com.valvesoftware.Steam/.local/share/Steam"; do
        if [[ -d $d ]]; then echo "$d"; fi
    done
}

# One line per installed Proton: "<major version> <name>", newest first.
protons() {
    local root lib f name
    {
        while read -r root; do
            printf '%s\n' "$root"/compatibilitytools.d/*/version
            while read -r lib; do
                printf '%s\n' "$lib"/steamapps/common/Proton*/version
            done < <(sed -n 's/.*"path"[[:space:]]*"\(.*\)".*/\1/p' "$root/steamapps/libraryfolders.vdf" 2>/dev/null)
        done < <(steam_roots)
        printf '%s\n' /usr/share/steam/compatibilitytools.d/*/version
    } | sort -u | while read -r f; do
        [[ -f $f ]] || continue
        # The file holds "<timestamp> <name>", such as "179... experimental-11.0-2026..."
        name=$(awk 'NR == 1 { print $NF }' "$f")
        if [[ $name =~ ([0-9]+)[.-][0-9] ]]; then echo "${BASH_REMATCH[1]} $name"; fi
    done | sort -rn
}

# PCI vendors of the graphics cards: nvidia, amd, intel.
gpu_vendors() {
    local f
    for f in /sys/class/drm/card*/device/vendor; do
        [[ -f $f ]] || continue
        case $(<"$f") in
            0x10de) echo nvidia ;;
            0x1002) echo amd ;;
            0x8086) echo intel ;;
        esac
    done | sort -u
}

# Largest dedicated video memory in MiB; nothing when it cannot be read.
vram_mib() {
    local f
    {
        nvidia-smi --query-gpu=memory.total --format=csv,noheader,nounits 2>/dev/null || true
        for f in /sys/class/drm/card*/device/mem_info_vram_total; do
            if [[ -f $f ]]; then echo $(($(<"$f") / 1048576)); fi
        done
    } | sort -rn | head -n1
}

# Does a Vulkan driver file for this vendor exist?
has_vulkan_driver() {
    local pattern
    case $1 in
        nvidia) pattern='nvidia_icd*.json' ;;
        amd) pattern='radeon_icd*.json' ;;
        intel) pattern='intel_icd*.json' ;;
        *) return 1 ;;
    esac
    [[ -n $(find /usr/share/vulkan/icd.d /etc/vulkan/icd.d -name "$pattern" 2>/dev/null) ]]
}

nightwatch_installed_version() {
    sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$NIGHTWATCH_DIR/package.json" 2>/dev/null
}

sfo_values() { tr '\0' '\n' 2>/dev/null <"$GAME_DIR/sce_sys/param.sfo"; }

# Title ID, such as CUSA03173.
game_id() { sfo_values | grep -m1 -oE '^CUSA[0-9]{5}$'; }

# Update version, such as 01.09. param.sfo stores its values in key order, so
# APP_VER comes before VERSION, the other value of this form.
game_version() { sfo_values | grep -m1 -oE '^[0-9]{2}\.[0-9]{2}$'; }

in_steam() {
    local root
    while read -r root; do
        if grep -qaF 'Nightwatch Co-op.exe' "$root"/userdata/*/config/shortcuts.vdf 2>/dev/null; then return 0; fi
    done < <(steam_roots)
    return 1
}

# Free space in GiB on the disk that holds (or would hold) a path.
free_gib() {
    local p=$1
    while [[ ! -e $p ]]; do p=$(dirname -- "$p"); done
    df --output=avail -BG -- "$p" | tail -n1 | tr -dc '0-9'
}
