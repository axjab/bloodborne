#!/usr/bin/env bash
# just doctor: is this PC ready to play? Read-only; exits 1 on any FAIL.
set -uo pipefail
# shellcheck source=tools/lib.sh
source "$(dirname -- "${BASH_SOURCE[0]}")/lib.sh"

problems=0
ok()   { echo "ok:   $*"; }
warn() { echo "warn: $*"; }
fail() { echo "FAIL: $*"; problems=$((problems + 1)); }

# The clean 1.09 eboot.bin has this exact size (https://bbport.de/install/).
clean_eboot_size=93825704
# The game is about 29 GB; leave room for shaders and saves.
needed_gib=35

echo "== PC"
if grep -qw avx /proc/cpuinfo; then
    ok "the CPU has AVX"
else
    fail "the CPU has no AVX, which the game needs"
fi
mapfile -t vendors < <(gpu_vendors)
if ((${#vendors[@]} == 0)); then
    fail "no graphics card found"
fi
for v in "${vendors[@]}"; do
    if has_vulkan_driver "$v"; then
        ok "Vulkan driver for $v is installed"
    elif [[ $v == intel ]] && ((${#vendors[@]} > 1)); then
        warn "no Vulkan driver for the integrated intel graphics"
    else
        fail "no Vulkan driver for $v"
    fi
done
if [[ " ${vendors[*]} " == *' nvidia '* ]] && ! nvidia-smi >/dev/null 2>&1; then
    fail "nvidia-smi cannot reach the driver (reboot after a driver or kernel update?)"
fi
vram=$(vram_mib)
if [[ -z $vram ]]; then
    warn "could not read the video memory size"
elif ((vram <= 4096)); then
    warn "$vram MiB of video memory is little: use 1080p or lower and an upscaler"
else
    ok "$vram MiB of video memory"
fi

echo "== Steam and Proton"
if command -v steam >/dev/null || [[ -n $(steam_roots) ]]; then
    ok "Steam is installed"
else
    fail "Steam is not installed"
fi
newest=$(protons | head -n1)
if [[ -z $newest ]]; then
    fail "no Proton found; install Proton 10 or newer in Steam"
elif ((${newest%% *} >= 10)); then
    ok "Proton ${newest#* }"
else
    fail "newest Proton is ${newest#* }; Nightwatch needs 10 or newer"
fi

echo "== Nightwatch"
version=$(nightwatch_installed_version)
if [[ ! -f "$NIGHTWATCH_DIR/Nightwatch Co-op.exe" ]]; then
    fail "Nightwatch is not in $NIGHTWATCH_DIR (docs/02-install-guide.md, option B)"
elif [[ $version == "$NIGHTWATCH_VERSION" ]]; then
    ok "Nightwatch $version in $NIGHTWATCH_DIR"
else
    fail "Nightwatch is ${version:-an unknown version}; the party uses $NIGHTWATCH_VERSION"
fi
if in_steam; then
    ok "Nightwatch is in the Steam library"
else
    warn "Nightwatch is not in the Steam library yet (Games > Add a Non-Steam Game)"
fi

echo "== Game"
if [[ ! -d $GAME_DIR ]]; then
    fail "no game folder at $GAME_DIR"
    free=$(free_gib "$GAME_DIR")
    if ((free >= needed_gib)); then
        ok "$free GiB free for it"
    else
        fail "only $free GiB free; the game needs about $needed_gib"
    fi
else
    for f in eboot.bin sce_module sce_sys dvdroot_ps4; do
        if [[ -e $GAME_DIR/$f ]]; then ok "$f exists"; else fail "$f is missing from $GAME_DIR"; fi
    done
    if [[ -f $GAME_DIR/eboot.bin ]]; then
        size=$(stat -Lc %s -- "$GAME_DIR/eboot.bin")
        if ((size == clean_eboot_size)); then
            ok "eboot.bin has the size of the clean 1.09 file (its content is not checked)"
        else
            fail "eboot.bin is $size bytes, not $clean_eboot_size: patched, or not 1.09"
        fi
    fi
    id=$(game_id) ver=$(game_version)
    case $ver in
        01.09) ok "update 1.09 is applied" ;;
        '') warn "could not read the game version from sce_sys/param.sfo" ;;
        *) fail "the game is version $ver; copy the 1.09 update over it" ;;
    esac
    case $id in
        CUSA03173) ok "edition $id" ;;
        '') warn "could not read the edition from sce_sys/param.sfo" ;;
        *) warn "edition $id: everyone in the party should use the same one (CUSA03173)" ;;
    esac
fi

echo
if ((problems)); then
    echo "$problems problem(s) found"
    exit 1
fi
echo "no problems found"
