# Bug report: the game hangs on unfinished GPU work, and a crash

Draft, not sent yet. Copy each block into the field of the same name in
[Nightwatch's bug form](https://github.com/vladtepes22/NightwatchCoop/issues/new?template=bug_report.yml).

**Attach the three cleaned logs** from `~/games/crash-logs/gpu-hang-bug-report` on `luminous`. Read them through once
first: the report is public. They stay out of this repo. Do not attach the crash dump: it contains player names.

Background: [the hangs](04-incident-2026-12-24.md#a-different-failure-only-the-game-hung-1731-and-2214) and
[the crash](04-incident-2026-12-24.md#another-failure-the-hosts-game-crashed-2233) in the incident report.

## Title

```text
[Bug] Linux/Proton, GTX 1660 SUPER: picture freezes for good, GPU never finishes 3 draw submissions (twice, same stacks); one crash in bb:VkRecorder with BB_ASYNC_SUBMIT=0
```

## Release and build

```text
v0.3.4
```

## Your role

Host

## Hardware and software

```text
CachyOS (Linux), kernel 6.18.68-1-cachyos-lts, niri (Wayland), Proton Experimental
AMD Ryzen 5 3600, 16 GB RAM, NVIDIA GTX 1660 SUPER with 6 GB VRAM
NVIDIA 580.196.11. Hang 1: normal driver. Hang 2 and the crash: open kernel
modules with a community patch for NVIDIA/open-gpu-kernel-modules issue 1547.
1920x1080, 60 FPS preset, FSR 3.1.6
```

## Connection type

Unknown

## Game and party setup

```text
CUSA03173, update 1.09. Party of 2, connected through the Nightwatch relay server
(the form has no relay option). No mods added; only the features that come with
Nightwatch. Depth of field, motion blur and object motion are off.
Extra variables, both hangs: BB_GUEST_IN_PLACE=0
Extra variables, the crash:  BB_GUEST_IN_PLACE=0 BB_ASYNC_SUBMIT=0
```

## Steps, expected result and actual result

```text
No reliable steps. The hang happened twice on 24 December 2026 (times in EST,
UTC-5), while playing as host with one guest:
- Hang 1: 17:31, 82 minutes into the game, in the Hunter's Dream, shortly after
  using the workbench
- Hang 2: 22:14, 11 minutes into the game, walking in Central Yharnam

Expected: the game keeps running.
Actual: the picture stops and never comes back. The PC stays responsive, and the
game's network code keeps running. The game has to be killed.

Both freeze reports show the same thing:

  Hang 1  draw scheduler: next tick 582855, submitted 582854, GPU done 582851
          present scheduler: next tick 291763, submitted 291762, GPU done 291761
  Hang 2  draw scheduler: next tick 74508, submitted 74507, GPU done 74504
          present scheduler: next tick 37613, submitted 37612, GPU done 37610

In both, bb:DrawRec and one unnamed thread are inside winevulkan.dll+0x1e604,
called from the same addresses:
  bb:DrawRec: bb-probe.exe+0xc7a99 < +0xbd726 < +0x1334d9 < +0x1325d2 < +0x1322fb
  unnamed:    bb-probe.exe+0x5a4e51 < +0x2850d2 < +0xaa29ce

The card drops from about 80 W to 39 W and then reports 100% load.
- Hang 1: about a minute later the driver logged
  Xid 109, name=bb:window, errorString CTX SWITCH TIMEOUT, Info 0x18c02f
- Hang 2: no Xid in the 4 minutes until we killed the game

Not the cause, as far as we can tell: temperature (62 to 65 C) and full video
memory (4.4 and 4.9 of 6 GB in use).

We have not seen this hang in our games with the default BB_GUEST_IN_PLACE, but
those are too few to blame the setting. We use 0 because the default stutters on
this card.

CRASH, possibly a separate problem:
After hang 2 we added BB_ASYNC_SUBMIT=0. The first game with it crashed at 22:33,
9 minutes in, as host, during a boss fight. The GPU was not stuck and there was
no Xid. The game exited with code 139, restarted by itself, and the guest was
disconnected for about a minute.

  Host fault 0xc0000005 at bb-probe.exe+0x5bf8, writing address
  0000000100000000 (thread 668 bb:VkRecorder)
  bb-probe.exe+0x5bf8 < +0x23fcb2 < +0x7d0412 < ucrtbase.dll+0x2323b

It is the only crash of this kind in our logs, so we cannot say whether the
variable caused it. We have not seen the hang with BB_ASYNC_SUBMIT=0 so far, but
have played too little to say that it helps.

Possibly related: deadinside28/bloodborne_pc issue 184, a GPU hang on NVIDIA and
Linux in the same area. Its workaround, depth of field or motion blur off, does
not help here: both were already off.

Questions:
1. The "GPU watchdog: submission ... not finished after 10 s" line never appeared
   in either log. Is that expected with BB_GUEST_IN_PLACE=0?
2. Which variables should we set so that the next log names the stuck draw?
   We saw BB_BREADCRUMBS in the program. We can run a test build.
3. Is BB_ASYNC_SUBMIT=0 still supported, and could it lead to this crash?

Not tested: Windows, other Proton versions, older Nightwatch releases.
Last working release: unknown.
```

## Reviewed logs

```text
Player names and the user folder were replaced, and the lines about the network
connection were removed.
- hang-1-17-31.log: hang 1, with the time added to each line
- hang-2-22-14.log: hang 2, up to the moment we killed the game
- crash-22-33.log: the crash, from the start of that game to its exit
We also have the crash dump. It contains player names, so we can only send it
privately.
```
