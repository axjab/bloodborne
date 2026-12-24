#!/usr/bin/env bash
# Records every Nightwatch session, to find out why a PC freezes. Use it through the justfile, which passes the folders.
#
#   record.sh on|off|status     on: start at every login, as the user service nightwatch-recorder
#   record.sh run               what the service runs
#
# Each session gets a folder in RECORD_DIR:
#   system.csv       heartbeat every 2 s: the last line shows when Linux itself stopped
#   gpu.csv          graphics card every 2 s: if it stops before system.csv, the driver hung first
#   kernel.log       kernel messages, including the errors of the NVIDIA driver
#   kernel-full.log  after a freeze: everything the kernel logged in that boot
#   game.log         the log of the game, with the time
#   stall-*.txt      what every thread was waiting for while the graphics driver did not answer
#   RESULT.txt       how the session ended; after a freeze, written at the next login
set -uo pipefail

root=$(realpath -m "$RECORD_DIR")
game_log=$(realpath -m "$NIGHTWATCH_DIR")/logs/last_session.log
service=nightwatch-recorder
unit=${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/$service.service
game_pattern='bb-probe\.exe'
suspect='intermapRegisterDmaMapping|gpu_vaspace|dmaAllocMapping|btreeUnlink|Xid|blocked on|blocked for more|BUG:|Oops|soft lockup|rcu.*stall'
boot_id=$(</proc/sys/kernel/random/boot_id)
stall_after=15
out=

die() { echo "$*" >&2; exit 1; }

stamp() { while IFS= read -r line; do printf '%(%H:%M:%S)T %s\n' -1 "$line"; done; }

stamp_csv() { while IFS= read -r line; do printf '%(%H:%M:%S)T,%s\n' -1 "${line// /}"; done; }

result() { # folder, text
    local kernel=$1/kernel.log
    # Holds everything in kernel.log and more.
    [[ ! -s $1/kernel-full.log ]] || kernel=$1/kernel-full.log
    {
        echo "$2"
        echo "Suspicious kernel messages: $(grep -csE "$suspect" "$kernel")"
        echo "Driver stalls recorded: $(find "$1" -name 'stall-*.txt' | wc -l)"
    } >"$1/RESULT.txt"
    rm -f "$1/.recording"
    sync "$1/RESULT.txt"
}

finish() {
    [[ -n $out ]] || return 0
    # Not waited for: a process stuck in the driver never exits.
    kill $(jobs -p) 2>/dev/null
    result "$out" "$1"
    out=
}

# A session still marked as recording was cut off. A different boot means the PC went down with it.
close_interrupted() {
    local marker folder boot
    for marker in "$root"/*/.recording; do
        [[ -e $marker ]] || continue
        folder=${marker%/.recording}
        boot=$(<"$marker")
        if [[ $boot == "$boot_id" ]]; then
            result "$folder" "Only the recorder stopped; the PC kept running."
        else
            journalctl -k -b "${boot//-/}" --no-pager -o short-iso >"$folder/kernel-full.log" 2>&1
            result "$folder" "PC FROZE OR LOST POWER. Last heartbeat: $(tail -n 1 "$folder/system.csv" | cut -d, -f1), last graphics card answer: $(tail -n 1 "$folder/gpu.csv" | cut -d, -f1)"
        fi
    done
}

record() { # process ID of the game
    local pid=$1 cpu_temp=/dev/null hwmon now age ram temp last_stall=0
    out=$root/$(date +%F_%H-%M-%S)
    mkdir -p "$out"
    echo "$boot_id" >"$out/.recording"
    for hwmon in /sys/class/hwmon/hwmon*; do
        case $(<"$hwmon/name") in coretemp | k10temp) cpu_temp=$hwmon/temp1_input ;; esac
    done

    echo "time,vram_used_mib,gpu_percent,gpu_temp_c,gpu_watts" >"$out/gpu.csv"
    echo "time,cpu_temp_c,ram_free_mib,seconds_since_gpu_answer" >"$out/system.csv"
    tail -n 0 -F "$game_log" 2>/dev/null > >(stamp >"$out/game.log") &
    journalctl -kf -n 0 -o short-iso >"$out/kernel.log" 2>&1 &
    # On its own, so the heartbeat goes on when the driver hangs.
    nvidia-smi --query-gpu=memory.used,utilization.gpu,temperature.gpu,power.draw \
        --format=csv,noheader,nounits -l 2 2>&1 > >(stamp_csv >>"$out/gpu.csv") &

    # By folder, not pgrep: reading a stuck process's command line can hang too.
    while [[ -d /proc/$pid ]]; do
        printf -v now '%(%s)T' -1
        age=$((now - $(stat -c %Y "$out/gpu.csv")))
        ram=$(awk '/^MemAvailable/ {print int($2 / 1024)}' /proc/meminfo)
        read -r temp <"$cpu_temp" || temp=0
        printf '%(%H:%M:%S)T,%s,%s,%s\n' -1 "$((temp / 1000))" "$ram" "$age" >>"$out/system.csv"
        if ((age >= stall_after && now - last_stall >= 60)); then
            last_stall=$now
            ps -eLo pid,tid,stat,wchan:32,pcpu,comm >"$out/stall-$(date +%H-%M-%S).txt" 2>&1 &
        fi
        # Onto the disk now: a frozen PC loses whatever is still in memory.
        sync "$out"/*.csv "$out"/*.log "$out"/stall-*.txt 2>/dev/null
        sleep 2
    done
    finish "The game closed; the PC kept running."
}

run() {
    trap 'finish "The recorder was stopped, or the PC shut down normally."; exit 0' INT TERM
    close_interrupted
    local pid
    while :; do
        pid=$(pgrep -o -x "$game_pattern") && record "$pid"
        sleep 3
    done
}

# For a quoted value in a unit file.
escape() { sed 's/[\\"]/\\&/g; s/%/%%/g' <<<"$1"; }

turn_on() {
    command -v nvidia-smi >/dev/null || die "This needs nvidia-smi: the recorder only knows NVIDIA cards."
    mkdir -p "$root" "$(dirname "$unit")" || die "Cannot create $root"
    case $(stat -f -c %T "$root") in
        tmpfs | ramfs) die "$root is in memory, so a reboot would delete the recordings. Set RECORD_DIR to a folder on a disk." ;;
    esac
    cat >"$unit" <<END || die "Cannot write $unit"
[Unit]
Description=Record Nightwatch sessions to find the cause of PC freezes

[Service]
Environment="RECORD_DIR=$(escape "$root")"
Environment="NIGHTWATCH_DIR=$(escape "$(realpath -m "$NIGHTWATCH_DIR")")"
ExecStart=/usr/bin/env bash "$(escape "$(realpath "${BASH_SOURCE[0]}")" | sed 's/\$/$$/g')" run
Restart=always
RestartSec=5
TimeoutStopSec=10

[Install]
WantedBy=default.target
END
    systemctl --user daemon-reload &&
        systemctl --user enable --quiet "$service" &&
        systemctl --user restart "$service" || die "The recorder did not start: journalctl --user -u $service"
}

turn_off() {
    [[ -f $unit ]] || return 0
    systemctl --user disable --now --quiet "$service" || die "Could not stop $service"
    rm "$unit"
    systemctl --user daemon-reload
}

status() {
    local active=no folder text
    if systemctl --user is-active --quiet "$service"; then
        active=yes
        echo "✓ Recorder: on, and starts at every login"
    else
        echo "✗ Recorder: off. Turn it on with: just record on"
    fi
    echo "  Recordings: $root (on disk, kept after a reboot)"
    [[ -d $root ]] || return 0
    while IFS= read -r folder; do
        if [[ -f $folder/RESULT.txt ]]; then
            text=$(head -n 1 "$folder/RESULT.txt")
        elif [[ $active == yes && $(<"$folder/.recording") == "$boot_id" ]]; then
            text="Recording now"
        else
            text="Cut off. The recorder writes the result when it starts."
        fi
        echo "  ${folder##*/}  $text"
    done < <(find "$root" -mindepth 2 -maxdepth 2 \( -name RESULT.txt -o -name .recording \) -printf '%h\n' | sort -ru | head -n 5)
}

case ${1-} in
    run) run ;;
    on) turn_on; status ;;
    off) turn_off; status ;;
    status | '') status ;;
    *) die "Usage: just record [on|off|status]" ;;
esac
