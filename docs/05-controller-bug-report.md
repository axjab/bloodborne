# Bug report: controller not found in party games

Ready to post, not sent yet. Copy each block into the field of the same name in
[Nightwatch's bug form](https://github.com/vladtepes22/NightwatchCoop/issues/new?template=bug_report.yml). A search on
24 December found no matching report.

**Attach the two cleaned logs** from `~/games/crash-logs/controller-bug-report` on `luminous`. Read them through once
first: the report is public. They stay out of this repo.

Background and the workaround: [the incident report](04-incident-2026-12-24.md#problem-1-the-controller-does-nothing-in-party-games).

## Title

```text
[Bug] Linux/Proton: controller connected before launch is often not detected in party games, always works in solo
```

## Release and build

```text
v0.3.4 on both PCs
```

## Your role

Host

## Hardware and software

```text
Both PCs: CachyOS (Linux), niri (Wayland), Proton Experimental 11.0-20261221,
1920x1080, 60 FPS setting, DualShock 4 over Bluetooth with Steam Input

PC A: AMD Ryzen 5 3600, 16 GB RAM, NVIDIA GTX 1660 SUPER with 6 GB VRAM
      Seen with NVIDIA 620.85.02 on kernel 7.4.0-2, and 580.196.11 on 7.4.0-3
PC B: Intel Core i7-9750H, 32 GB RAM, NVIDIA GTX 1650 (laptop) with 4 GB VRAM
      Seen with NVIDIA 620.85.02 on kernel 7.4.0-2
```

## Connection type

Unknown

## Game and party setup

```text
CUSA03173, update 1.09. Party of 2, connected through the Nightwatch relay server
(the form has no relay option). PC A is on Wi-Fi. No VPN used for the game.
No mods added; only the features that come with Nightwatch.
```

## Steps, expected result and actual result

```text
1. Connect a DualShock 4 with Steam Input on.
2. Start a solo game. The controller works.
3. Close it and start a party game, with the controller still connected.

Expected: the controller works, as in solo.
Actual: in most party games, the game ignores it until it is reconnected.
Keyboard and mouse work.

Frequency, from the logs we still have, controller connected before the start:
- Solo:  found at the start in 6 of 6 games
- Party: found at the start in 5 of 17 games
  (host: 2 of 12, guest: 3 of 5)
It happens on both PCs, with two different controllers.

Example: PC A, 24 December 2026, party game started 13:06:50 EST (UTC-5).
The controller had been connected since 13:06:38. The solo game started at
13:07:23 found it at once.

Solo log:
  Runtime: pad opened for user 1 (SDL gamepad or keyboard)
  Runtime: gamepad connected: XInput Controller #1
Party log: only the "pad opened" line. "gamepad connected" never follows.

Workarounds, both while the game is running:
- Turn the controller off and on again.
- Connect any second controller. A virtual one (uinput) that sends no input
  and is removed after 3 seconds is enough: the game then finds the real one.

Possible cause, not confirmed: Proton's XInput lists the controllers when it is
first used, and again only when a device is added or removed. In these party
games that first list seems to be empty. We do not know what differs from solo.
Could the game look for controllers again while it has none?

Reinstalling Nightwatch did not help. The game did not restart by itself.
Not tested: Windows, other Proton versions, older Nightwatch releases.
Last working release: unknown.
```

## Reviewed logs

```text
Both logs are from PC A. Player names, the user folder and network addresses
were replaced.
- party-host-controller-missing.log: party game as host, controller not found
- solo-controller-works.log: the solo game right after it, controller found
```
