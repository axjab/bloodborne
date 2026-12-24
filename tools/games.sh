#!/usr/bin/env bash
# Pings, downloads and installs Nightwatch and Bloodborne. Use it through the justfile, which passes the folders.
#
#   games.sh ping|download|install [nightwatch|bloodborne]     without a name: both
set -euo pipefail

placeholder=games.example:bloodborne
source=${GAME_SOURCE:-$placeholder}
repo=vladtepes22/NightwatchCoop
exe='Nightwatch Co-op.exe'
dump=$DOWNLOAD_DIR/bloodborne-dump
checksums=$(dirname "$(realpath "${BASH_SOURCE[0]}")")/doctor/game-1.09.sha256.gz
# For rsync: do not wait minutes for a server that is off.
export RSYNC_RSH='ssh -o ConnectTimeout=5'

tmp=
trap '[[ -z $tmp ]] || rm -rf "$tmp"' EXIT

die() { echo "$*" >&2; exit 1; }
need() { command -v "$1" >/dev/null || die "This needs $1: $2"; }

ping_nightwatch() {
    curl -fsSL --max-time 10 -o /dev/null "https://github.com/$repo" || {
        echo "✗ Nightwatch: https://github.com/$repo does not answer" >&2
        return 1
    }
    echo "✓ Nightwatch: https://github.com/$repo"
}

# Asks for the dump itself, so a wrong path fails here too.
ping_bloodborne() {
    need rsync "sudo pacman -S rsync"
    if [[ $source == "$placeholder" ]]; then
        echo "✗ Bloodborne: no server set. Put GAME_SOURCE=host:path in .env (see README.md)" >&2
        return 1
    fi
    rsync --list-only "$source" >/dev/null || {
        echo "✗ Bloodborne: cannot read $source" >&2
        return 1
    }
    echo "✓ Bloodborne: $source"
}

# Sets latest, url, sha and zip.
find_release() {
    need jq "sudo pacman -S jq"
    local release
    # GitHub's "latest" leaves out betas.
    release=$(curl -fsSL --max-time 20 "https://api.github.com/repos/$repo/releases/latest") ||
        die "GitHub refused to list the releases. Try again later."
    IFS=$'\t' read -r latest url sha < <(jq -r '
        (.tag_name | ltrimstr("v")) as $v
        | .assets[] | select(.name == "NightwatchCoop-v\($v)-win64.zip")
        | [$v, .browser_download_url, (.digest // "" | ltrimstr("sha256:"))] | @tsv' <<<"$release") ||
        die "The latest release has no Windows zip."
    [[ $sha =~ ^[0-9a-f]{64}$ ]] || die "GitHub gives no checksum for $latest, so it is not safe to use."
    zip=$DOWNLOAD_DIR/NightwatchCoop-v$latest-win64.zip
}

matches() { [[ -f $1 ]] && sha256sum --status -c - <<<"$sha  $1"; }

download_nightwatch() {
    ping_nightwatch
    find_release
    if matches "$zip"; then
        echo "Already downloaded: $zip"
        return
    fi
    mkdir -p "$DOWNLOAD_DIR"
    echo "Downloading Nightwatch $latest"
    curl -fL --progress-bar -o "$zip.part" "$url"
    matches "$zip.part" || { rm -f "$zip.part"; die "The checksum does not match. The download was deleted."; }
    mv "$zip.part" "$zip"
    echo "Downloaded: $zip"
}

download_bloodborne() {
    if [[ -d $dump ]]; then
        echo "Already downloaded: $dump (delete it to download again)"
        return
    fi
    ping_bloodborne
    # Only a finished copy gets the final name. rsync continues an unfinished one.
    mkdir -p "$dump.part"
    echo "Downloading Bloodborne"
    rsync -a --partial --info=progress2 "$source" "$dump.part/" ||
        die "The download stopped. Run the same command again to continue it."
    mv "$dump.part" "$dump"
    echo "Downloaded: $dump"
}

party_note() {
    [[ $latest == "$NIGHTWATCH_VERSION" ]] || printf '%s\n' \
        "! The party uses $NIGHTWATCH_VERSION, and versions cannot play together. Everyone has to move to $latest;" \
        "  then change NIGHTWATCH_VERSION in the justfile and docs/02-install-guide.md."
}

install_nightwatch() {
    local dir=$NIGHTWATCH_DIR installed='' new path name
    download_nightwatch
    [[ ! -f $dir/package.json ]] || installed=$(jq -r '.version // ""' "$dir/package.json")
    if [[ $installed == "$latest" && -f $dir/$exe ]]; then
        echo "Nightwatch $latest is already installed in $dir"
        party_note
        return
    fi
    ! pgrep -f 'Nightwatch Co-op\.exe|Bloodborne\.exe' >/dev/null || die "Close Nightwatch first."

    mkdir -p "$dir"
    # Unpacked inside the target, so that the moves below stay on one disk.
    tmp=$(mktemp -d "$dir/.install.XXXXXX")
    bsdtar xf "$zip" -C "$tmp"
    new=$tmp/NightwatchCoop
    [[ -f $new/$exe && -f $new/package.json ]] || die "The zip has an unexpected layout. Nothing was installed."

    # Replace only what the zip ships: saves, mods and logs are not in it. bbport.ini holds the settings.
    [[ ! -f $dir/bbport.ini ]] || rm "$new/bbport.ini"
    # package.json goes first and returns last, so an interrupted update is not taken for a finished one.
    rm -f "$dir/package.json"
    for path in "$new"/*; do
        name=${path##*/}
        [[ $name != package.json ]] || continue
        rm -rf "${dir:?}/$name"
        mv "$path" "$dir/"
    done
    mv "$new/package.json" "$dir/"
    rm -rf "$tmp"
    tmp=
    echo "Installed Nightwatch $latest in $dir${installed:+ (was $installed)}"
    party_note
}

# Prints the one folder below $1 that holds eboot.bin.
game_root() {
    local found
    mapfile -t found < <(find "$1" -name eboot.bin -type f)
    ((${#found[@]} == 1)) || die "Expected one eboot.bin in ${2##*/}, found ${#found[@]}. Nothing was installed."
    dirname "${found[0]}"
}

install_bloodborne() {
    local dir=$GAME_DIR files base update
    if [[ -f $dir/eboot.bin ]]; then
        echo "Bloodborne is already installed in $dir"
        return
    fi
    if [[ -e $dir || -L $dir ]]; then
        rmdir "$dir" 2>/dev/null || die "$dir exists but has no eboot.bin. Move it away first."
    fi
    download_bloodborne

    mkdir -p "$(dirname "$dir")"
    tmp=$(mktemp -d "$(dirname "$dir")/.install.XXXXXX")
    # Largest first: the base game, then the update.
    mapfile -t files < <(find "$dump" -type f -iname '*.pkg' -printf '%s\t%p\n' | sort -rn | cut -f2-)
    if ((${#files[@]} == 2)); then
        need ps4-pkg-tool "build it from https://github.com/xXJSONDeruloXx/ps4-pkg-tools"
        echo "Unpacking the base game and the update"
        ps4-pkg-tool "${files[0]}" "$tmp/base"
        ps4-pkg-tool "${files[1]}" "$tmp/update"
        base=$(game_root "$tmp/base" "${files[0]}")
        update=$(game_root "$tmp/update" "${files[1]}")
        cp -a "$update/." "$base/"
    elif ((${#files[@]} == 0)); then
        mapfile -t files < <(find "$dump" -type f \
            \( -iname '*.zip' -o -iname '*.7z' -o -iname '*.tar' -o -iname '*.tar.*' -o -iname '*.tgz' \))
        ((${#files[@]} == 1)) || die "Expected two .pkg files or one archive in $dump, found ${#files[@]} archives."
        echo "Unpacking ${files[0]##*/}"
        mkdir "$tmp/base"
        bsdtar xf "${files[0]}" -C "$tmp/base"
        base=$(game_root "$tmp/base" "${files[0]}")
    else
        die "Expected two .pkg files in $dump, the base game and the 1.09 update, but found ${#files[@]}."
    fi

    echo "Checking every game file"
    (cd "$base" && sha256sum --quiet -c <(gzip -dc "$checksums")) ||
        die "The files are not a clean 1.09 game. Nothing was installed; the download is still in $dump"
    mv "$base" "$dir"
    rm -rf "$tmp"
    tmp=
    echo "Installed Bloodborne in $dir"
}

action=${1-}
[[ $action =~ ^(ping|download|install)$ ]] || die "Usage: games.sh ping|download|install [nightwatch|bloodborne]"
case ${2-} in
    nightwatch | nightwatchcoop) apps=(nightwatch) ;;
    bloodborne) apps=(bloodborne) ;;
    '') apps=(nightwatch bloodborne) ;;
    *) die "Unknown name: $2. Use nightwatch or bloodborne." ;;
esac

if [[ $action == ping ]]; then
    # Report on every one, then fail if any did.
    failed=0
    for app in "${apps[@]}"; do "ping_$app" || failed=1; done
    exit "$failed"
fi
if [[ $action == install && -z ${2-} ]]; then
    [[ -t 0 ]] || die "No terminal to ask on. Name one: just install nightwatch, or just install bloodborne"
    read -rp "Install Nightwatch and Bloodborne, and download what is missing? [y/N] " answer || answer=
    [[ $answer =~ ^[Yy]([Ee][Ss])?$ ]] || die "Nothing was installed."
fi
for app in "${apps[@]}"; do "${action}_$app"; done
[[ $action != install ]] || echo "Next: just doctor"
