#!/usr/bin/env bash
# Add or remove the patched NVIDIA driver that stops the PC from freezing.
# Run as root: driver-fix.sh install|remove. The modules (*.ko.zst) sit next to this script.
set -euo pipefail

export PATH=/usr/bin

readonly MODULES=(nvidia.ko.zst nvidia-drm.ko.zst nvidia-modeset.ko.zst nvidia-peermem.ko.zst nvidia-uvm.ko.zst)

main() {
    require_root
    find_target
    case ${1:-} in
        install)
            require_matching_system
            install_modules
            require_patched_driver_selected
            echo "Installed for kernel $kernel, driver $driver. Restart the PC."
            ;;
        remove)
            remove_modules
            echo 'Removed. Restart the PC to go back to the normal driver.'
            ;;
        *)
            echo 'Usage: driver-fix.sh install|remove' >&2
            exit 2
            ;;
    esac
}

require_root() {
    if [[ $(id -u) != 0 ]]; then
        echo 'Run this script with sudo.' >&2
        exit 1
    fi
}

find_target() {
    local vermagic
    source_dir=$(dirname "$(realpath "${BASH_SOURCE[0]}")")
    vermagic=$(modinfo -F vermagic "$source_dir/nvidia.ko.zst")
    driver=$(modinfo -F version "$source_dir/nvidia.ko.zst")
    kernel=${vermagic%% *}
    kernel_dir=/usr/lib/modules/$kernel
    # depmod searches "updates" before the packaged driver.
    target_dir=$kernel_dir/updates/driver-fix
}

require_matching_system() {
    if [[ ! -d "$kernel_dir/kernel" ]]; then
        echo "These modules are for kernel $kernel, which is not installed here." >&2
        exit 1
    fi
    if [[ ! -d "/usr/lib/firmware/nvidia/$driver" ]]; then
        echo "These modules need NVIDIA driver $driver, which is not installed here." >&2
        exit 1
    fi
}

install_modules() {
    install -d -m 0755 "$target_dir"
    install -m 0644 "${MODULES[@]/#/$source_dir/}" "$target_dir"
    depmod "$kernel"
}

require_patched_driver_selected() {
    local selected
    selected=$(modinfo -k "$kernel" -F filename nvidia)
    if [[ $selected != *"/updates/driver-fix/"* ]]; then
        echo "Kernel $kernel would still load $selected. Run: driver-fix.sh remove" >&2
        exit 1
    fi
}

remove_modules() {
    rm -rf "$target_dir"
    if [[ -d "$kernel_dir/updates" ]]; then
        rmdir --ignore-fail-on-non-empty "$kernel_dir/updates"
    fi
    if [[ -d "$kernel_dir/kernel" ]]; then
        depmod "$kernel"
    fi
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
    main "$@"
fi
