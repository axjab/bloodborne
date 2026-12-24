#!/usr/bin/env python3
"""Makes Nightwatch see a controller that was connected before a party game started.

    pad.py on|off|status    on: start at every login, as the user service nightwatch-pad
    pad.py run              what the service runs

In a party game, Proton's first look for controllers finds none, and it only looks again when one is connected or
disconnected. So when Steam has a controller and the game does not, this adds a second one that sends no input, and
removes it again. The justfile passes NIGHTWATCH_DIR.
"""
import fcntl
import os
import struct
import subprocess
import sys
import time
from pathlib import Path

SERVICE = "nightwatch-pad"
UNIT = Path(os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config") / "systemd/user" / f"{SERVICE}.service"
NIGHTWATCH = Path(os.environ["NIGHTWATCH_DIR"]).absolute()
LOG = NIGHTWATCH / "logs/last_session.log"
UINPUT = "/dev/uinput"
STEAM_PAD = "Microsoft X-Box 360 pad"
GRACE = 5  # seconds the game gets to find the controller by itself
TRIES = 3


def ioc(number, size=0):
    """An ioctl request of uinput: _IOW('U', number, size), or _IO without a size."""
    return (1 << 30 | size << 16 if size else 0) | ord("U") << 8 | number


def nudge(seconds=3):
    """Connects a silent copy of Steam's virtual controller, then disconnects it."""
    fd = os.open(UINPUT, os.O_WRONLY | os.O_NONBLOCK)
    try:
        for event_type in (1, 3):  # buttons, axes
            fcntl.ioctl(fd, ioc(100, 4), event_type)
        for button in (0x130, 0x131, 0x133, 0x134, 0x136, 0x137, 0x13A, 0x13B, 0x13C, 0x13D, 0x13E):
            fcntl.ioctl(fd, ioc(101, 4), button)
        stick, trigger, dpad = (-32768, 32767), (0, 255), (-1, 1)
        for axis, (low, high) in {0: stick, 1: stick, 2: trigger, 3: stick, 4: stick, 5: trigger, 16: dpad, 17: dpad}.items():
            fcntl.ioctl(fd, ioc(103, 4), axis)
            fcntl.ioctl(fd, ioc(4, 28), struct.pack("HH6i", axis, 0, 0, low, high, 0, 0, 0))
        fcntl.ioctl(fd, ioc(3, 92), struct.pack("4H80sI", 3, 0x28DE, 0x11FF, 1, f"{STEAM_PAD} 1".encode(), 0))
        fcntl.ioctl(fd, ioc(1))
        time.sleep(seconds)
    finally:
        os.close(fd)  # removes the controller too


def game():
    """The process ID of the game, or None."""
    found = subprocess.run(["pgrep", "-o", "-x", r"bb-probe\.exe"], capture_output=True, text=True).stdout
    return found.strip() or None


def missing():
    """Whether Steam has a controller and the game, already looking for one, does not."""
    if f'Name="{STEAM_PAD}' not in Path("/proc/bus/input/devices").read_text(errors="replace"):
        return False
    try:
        log = LOG.read_text(errors="replace")
    except OSError:
        return False
    return "Runtime: pad opened" in log and "Runtime: gamepad connected" not in log


def run():
    handled, tries = None, 0
    while True:
        pid = game()
        if pid != handled:
            handled, tries = pid, 0
        if pid and tries < TRIES and missing():
            time.sleep(GRACE)
            if game() == pid and missing():
                tries += 1
                nudge()
                time.sleep(GRACE)
                print("The game missed the controller:", "still missing" if missing() else "fixed", flush=True)
        time.sleep(2)


def systemctl(*args):
    return subprocess.run(["systemctl", "--user", *args]).returncode == 0


def quoted(value):
    """A quoted value in a unit file."""
    return '"' + str(value).replace("\\", "\\\\").replace('"', '\\"').replace("%", "%%") + '"'


def turn_on():
    if not os.access(UINPUT, os.W_OK):
        sys.exit(f"Cannot write to {UINPUT}. Install the package steam-devices, then log in again.")
    UNIT.parent.mkdir(parents=True, exist_ok=True)
    UNIT.write_text(f"""[Unit]
Description=Make Nightwatch see the controller in party games

[Service]
Environment={quoted(f"NIGHTWATCH_DIR={NIGHTWATCH}")}
ExecStart=/usr/bin/env python3 {quoted(Path(__file__).resolve()).replace("$", "$$")} run
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
""")
    if not (systemctl("daemon-reload") and systemctl("enable", "--quiet", SERVICE) and systemctl("restart", SERVICE)):
        sys.exit(f"The controller fix did not start: journalctl --user -u {SERVICE}")


def turn_off():
    if UNIT.exists():
        if not systemctl("disable", "--now", "--quiet", SERVICE):
            sys.exit(f"Could not stop {SERVICE}")
        UNIT.unlink()
        systemctl("daemon-reload")


def status():
    if systemctl("is-active", "--quiet", SERVICE):
        print("✓ Controller fix: on, and starts at every login")
    else:
        print("✗ Controller fix: off. Turn it on with: just pad on")


match sys.argv[1:]:
    case ["run"]:
        run()
    case ["on"]:
        turn_on()
        status()
    case ["off"]:
        turn_off()
        status()
    case [] | [""] | ["status"]:
        status()
    case _:
        sys.exit("Usage: just pad [on|off|status]")
