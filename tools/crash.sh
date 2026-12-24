#!/usr/bin/env bash
# Crash detection: a frozen PC restarts itself after 30 s and saves a report, which `just doctor` reads.
# Use it through the justfile: crash.sh on|off, or nothing to see the status. on and off ask for the sudo password.
set -euo pipefail

export PATH=/usr/bin

readonly SYSCTL_FILE=/etc/sysctl.d/99-crash-reports.conf
readonly TMPFILES_FILE=/etc/tmpfiles.d/crash-reports.conf
readonly PSTORE_DISABLE=/sys/module/efi_pstore/parameters/pstore_disable
readonly SWITCHES=(watchdog nmi_watchdog hardlockup_panic softlockup_panic panic_on_oops)
readonly RESTART_AFTER=30

main() {
    case ${1:-} in
        on)
            become_root on
            write_boot_settings
            apply_now 1 "$RESTART_AFTER" N
            show_status
            ;;
        off)
            become_root off
            rm -f "$SYSCTL_FILE" "$TMPFILES_FILE"
            # What CachyOS starts with.
            apply_now 0 0 Y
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

write_boot_settings() {
    local name
    install -d -m 0755 "${SYSCTL_FILE%/*}" "${TMPFILES_FILE%/*}"
    {
        echo '# Written by `just crash on`: restart after a kernel crash or lockup, so that a report is saved.'
        for name in "${SWITCHES[@]}"; do
            echo "kernel.$name = 1"
        done
        echo "kernel.panic = $RESTART_AFTER"
    } >"$SYSCTL_FILE"
    {
        echo '# Written by `just crash on`: save crash reports in the firmware.'
        echo "w $PSTORE_DISABLE - - - - N"
    } >"$TMPFILES_FILE"
}

apply_now() { # switches, seconds until the restart, pstore_disable
    local name
    for name in "${SWITCHES[@]}"; do
        sysctl -q "kernel.$name=$1"
    done
    sysctl -q "kernel.panic=$2"
    echo "$3" >"$PSTORE_DISABLE"
}

show_status() {
    local at_boot=off
    if [[ -e $SYSCTL_FILE && -e $TMPFILES_FILE ]]; then
        at_boot=on
    fi
    if is_active; then
        echo "Crash detection: on. After a restart: $at_boot."
    else
        echo "Crash detection: off. After a restart: $at_boot."
    fi
}

is_active() {
    local name
    for name in "${SWITCHES[@]}"; do
        if [[ $(<"/proc/sys/kernel/$name") != 1 ]]; then
            return 1
        fi
    done
    [[ $(</proc/sys/kernel/panic) != 0 && $(<"$PSTORE_DISABLE") == N ]]
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
    main "$@"
fi
