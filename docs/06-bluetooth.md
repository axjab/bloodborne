# Bluetooth: the controller does not connect after a restart

Status: **observing**. Nothing has been changed on `xenon` yet. Only `xenon` has the problem.

After most restarts, the controller cannot connect to `xenon` until the USB Bluetooth adapter is moved to another port.
Reconnecting, or forgetting the device, does not help. `just doctor` shows the history in its Bluetooth card:

```text
24 Dec 16:04   1-1 old ✗ → 5-1 fresh – → 5-1 fresh ✓ 29 s
```

This start began with the adapter in port 1-1, in its old state, and the controller failed. It was moved to port 5-1,
plugged in there twice, and worked 29 seconds after the last time.

- **old:** the adapter was not reset by the restart. **fresh:** it was, by losing power.
- **✓** a controller connected, **✗** it tried and failed, **–** nothing was tried.

## What we know

`xenon` has a Broadcom BCM20702A0 adapter (`0a5c:21e8`). `luminous` has a built-in Intel one, and a controller connected
after all 4 starts in its log.

| Start, 24 Dec | Kernel | History | Garbled packets before the move |
|---|---|---|---|
| 13:18 | 7.4.0-3 | 1-1 old ✗ → 1-5 fresh ✓ 4 min | 3 |
| 13:27 | 6.18.68 LTS | 1-5 old ✓ | 0 |
| 15:48 | 6.18.68 LTS | 1-5 old ✗ → 1-1 fresh ✓ 3 min | 1 |
| 16:04 | 6.18.68 LTS | 1-1 old ✗ → 5-1 fresh – → 5-1 fresh ✓ 29 s | 7 |
| 17:48 | 6.18.68 LTS | 5-1 old ✗ → 1-1 fresh ✓ 38 s | 0 |

- **A restart does not reset the adapter.** In all 5 starts it still had the name `xenon`, which Linux gave it earlier.
  After all 5 replugs it had its factory name again. The 15:48 start came after a freeze and a forced shutdown: many
  PCs keep USB ports powered while they are off.
- **In 3 of the 4 failures, Linux received garbled data from the adapter** (`corrupted ACL packet`), as soon as the
  controller tried to connect. After a replug this never happened.
- **It is not every restart.** At 13:27 the controller connected without moving anything.
- **Moving the adapter is not always enough at once.** At 15:48, three more tries failed after the move.
- **No single port is to blame.** Ports 1-1, 1-5 and 5-1, on two different USB controllers, have all both failed and worked.
- **Not the kernel version:** it failed on 7.4 and on 6.18. **Not a blocked radio:** nothing was blocked in `rfkill`.

## Suspects

1. **The adapter's old state survives a restart**, and Linux and the adapter then disagree. This fits best, but does not
   explain why 13:27 worked, or why a replug in the same port does not help.
2. **Outdated firmware in the adapter.** Linux looks for an update for it at every start and has none. This was also so
   when the controller worked, so it cannot be the only cause.
3. **USB power saving**, which is on for this adapter.
4. **The controller itself.** It is also paired with `luminous`, and a DualShock 4 remembers only one PC.

## Tests, one at a time

Run `just doctor` before and after each step, soon after the start: `xenon` keeps only 50 MB of system log, which was about
5 hours on 24 December.

| # | Test | What it tells | Result |
|---|---|---|---|
| 1 | After a restart that fails: unplug the adapter, wait 10 seconds, plug it into the **same** port, wait 30 seconds, press **PS**. Give it 2 minutes | Whether the port matters, or only the loss of power. No same-port try is in the log yet | |
| 2 | Shut down, switch off the power supply at the back for 30 seconds, start | Whether a real reset at the start prevents the problem. The card must say `fresh` | |
| 3 | Reset the adapter by software after a failing start | Whether a script could do it, without touching the adapter | |
| 4 | Install the firmware update (`broadcom-bt-firmware`, from the AUR) | Suspect 2 | |
| 5 | Turn off USB power saving for the adapter | Suspect 3 | |
| 6 | Use this adapter on `luminous`, or another adapter on `xenon` | Whether the adapter or the PC is to blame | |

The log lines behind the table are in `~/games/crash-logs/xenon-2026-12-24/bluetooth` on `luminous`.
