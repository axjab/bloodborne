#!/usr/bin/env bash
# Add or remove the patched NVIDIA driver that stops the PC from freezing, and keep crash reports on.
# Run as root: driver-fix.sh install|remove. The modules (*.ko.zst) sit next to this script.
set -euo pipefail

export PATH=/usr/bin

readonly MODULES=(nvidia.ko.zst nvidia-drm.ko.zst nvidia-modeset.ko.zst nvidia-peermem.ko.zst nvidia-uvm.ko.zst)
readonly SYSCTL_FILE=/etc/sysctl.d/99-crash-reports.conf
readonly TMPFILES_FILE=/etc/tmpfiles.d/crash-reports.conf

main() {
    require_root
    find_target
    case ${1:-} in
        install)
            require_matching_system
            install_modules
            enable_crash_reports
            require_patched_driver_selected
            echo "Installed for kernel $kernel, driver $driver. Restart the PC."
            ;;
        remove)
            remove_modules
            disable_crash_reports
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

enable_crash_reports() {
    install -d -m 0755 "${SYSCTL_FILE%/*}" "${TMPFILES_FILE%/*}"
    cat >"$SYSCTL_FILE" <<'EOF'
# Restart 30 s after a kernel crash or lockup, so that a report is saved.
kernel.watchdog = 1
kernel.nmi_watchdog = 1
kernel.hardlockup_panic = 1
kernel.softlockup_panic = 1
kernel.panic_on_oops = 1
kernel.panic = 30
EOF
    cat >"$TMPFILES_FILE" <<'EOF'
# Save crash reports in the firmware.
w /sys/module/efi_pstore/parameters/pstore_disable - - - - N
EOF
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

disable_crash_reports() {
    rm -f "$SYSCTL_FILE" "$TMPFILES_FILE"
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
    main "$@"
fi
