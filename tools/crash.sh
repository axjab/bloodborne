#!/usr/bin/env bash
# Crash detection: a frozen PC restarts itself after 30 s and saves a report, which `just doctor` reads.
# Use it through the justfile: crash.sh on|off, or nothing to see the status. on and off ask for the sudo password.
set -euo pipefail

export PATH=/usr/bin

readonly SYSCTL_FILE=/etc/sysctl.d/99-crash-reports.conf
readonly BOOT_FILE=/etc/limine-entry-tool.d/crash-reports.conf
readonly BOOT_PARAMETER=efi_pstore.pstore_disable=N
readonly PSTORE_DISABLE=/sys/module/efi_pstore/parameters/pstore_disable
readonly SWITCHES=(watchdog nmi_watchdog hardlockup_panic softlockup_panic panic_on_oops)
readonly RESTART_AFTER=30

main() {
    case ${1:-} in
        on)
            become_root on
            remove_old_file
            write_sysctl_file
            apply_now 1 "$RESTART_AFTER" N
            if ! booted_with_parameter; then
                add_boot_parameter
            fi
            show_status
            ;;
        off)
            become_root off
            remove_old_file
            rm -f "$SYSCTL_FILE"
            # What CachyOS starts with.
            apply_now 0 0 Y
            if [[ -e $BOOT_FILE ]]; then
                remove_boot_parameter
            fi
            show_status
            ;;
        '')
            show_status
            ;;
        *)
            echo 'Use: just crash on, just crash off, or just crash for the status.' >&2
            exit 2
            ;;
    esac
}

# Continues as root in a new process, unless this one already is.
become_root() {
    if [[ $(id -u) != 0 ]]; then
        exec sudo bash "$(realpath "${BASH_SOURCE[0]}")" "$1"
    fi
}

# The first version of this script wrote it. Kernel 7.4 cannot use it.
remove_old_file() {
    rm -f /etc/tmpfiles.d/crash-reports.conf
}

write_sysctl_file() {
    local name
    install -d -m 0755 "${SYSCTL_FILE%/*}"
    {
        echo '# Written by `just crash on`: restart after a kernel crash or lockup, so that a report is saved.'
        for name in "${SWITCHES[@]}"; do
            echo "kernel.$name = 1"
        done
        echo "kernel.panic = $RESTART_AFTER"
    } >"$SYSCTL_FILE"
}

apply_now() { # switches, seconds until the restart, pstore_disable
    local name mode
    for name in "${SWITCHES[@]}"; do
        sysctl -q "kernel.$name=$1"
    done
    sysctl -q "kernel.panic=$2"
    # Read-only since kernel 7.4, even for root. There, only the boot parameter sets it.
    mode=$(stat -c %A "$PSTORE_DISABLE")
    if [[ $mode == -rw* ]]; then
        echo "$3" >"$PSTORE_DISABLE"
    fi
}

booted_with_parameter() {
    [[ -e $BOOT_FILE && " $(</proc/cmdline) " == *" $BOOT_PARAMETER "* ]]
}

add_boot_parameter() {
    if ! command -v limine-entry-tool >/dev/null; then
        echo "This PC does not start with Limine. Add this kernel parameter to its boot loader yourself: $BOOT_PARAMETER" >&2
        exit 1
    fi
    install -d -m 0755 "${BOOT_FILE%/*}"
    {
        echo '# Written by `just crash on`: save crash reports in the firmware.'
        echo "KERNEL_CMDLINE[default]+=$BOOT_PARAMETER"
    } >"$BOOT_FILE"
    # A wrong command line would stop the PC from starting, so check it before anything uses it.
    if ! boot_parameters_are_complete; then
        rm -f "$BOOT_FILE"
        echo 'Nothing changed in the boot menu: the new boot parameters would not be complete.' >&2
        exit 1
    fi
    echo 'Updating the boot menu. This takes about a minute.'
    limine-mkinitcpio
}

boot_parameters_are_complete() {
    local file name line
    for file in /usr/lib/modules/*/pkgbase; do
        name=$(<"$file")
        if ! line=$(limine-entry-tool --get-cmdline "$name" --no-mutex --no-hooks | tail -n 1); then
            return 1
        fi
        echo "Boot parameters of $name: $line"
        if [[ " $line " != *" root="* || " $line " != *" $BOOT_PARAMETER "* ]]; then
            return 1
        fi
    done
}

remove_boot_parameter() {
    rm -f "$BOOT_FILE"
    echo 'Updating the boot menu. This takes about a minute.'
    limine-mkinitcpio
}

show_status() {
    local at_boot=off
    if [[ -e $SYSCTL_FILE && -e $BOOT_FILE ]]; then
        at_boot=on
    fi
    if ! restarts_after_crash; then
        echo "Crash detection: off. After a restart: $at_boot."
    elif [[ $(<"$PSTORE_DISABLE") == N ]]; then
        echo "Crash detection: on. After a restart: $at_boot."
    else
        echo "Crash detection: on, but it cannot save a report yet. After a restart: $at_boot."
    fi
}

restarts_after_crash() {
    local name
    for name in "${SWITCHES[@]}"; do
        if [[ $(<"/proc/sys/kernel/$name") != 1 ]]; then
            return 1
        fi
    done
    [[ $(</proc/sys/kernel/panic) != 0 ]]
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
    main "$@"
fi
