# Bug report: the GPU hangs before particle shader 2da7fe60

Draft, not sent yet. Copy each block into the field of the same name in
[Nightwatch's bug form](https://github.com/vladtepes22/NightwatchCoop/issues/new?template=bug_report.yml).

**Attach the two `hang-` files with a card's name in them** from `~/games/crash-logs/gpu-hang-bug-report` on `luminous`:
they show the place. The three older logs there are extra. Read each file through once first: the report is public. They
stay out of this repo. Do not attach a crash dump: it contains player names.

Background: [the cause as far as known](08-incident-2026-12-25.md#the-cause-as-far-as-known), and
[the first hangs](04-incident-2026-12-24.md#a-different-failure-only-the-game-hung-1731-and-2214).

## Title

```text
[Bug] GPU hang before indirect dispatch cs 2da7fe60 (particles) on GTX 1660 SUPER and GTX 1650, 7 times in 2 days, despite the indirect clamp
```

## Release and build

```text
v0.3.4
```

## Your role

Host

## Hardware and software

```text
PC A (host, 6 hangs): CachyOS, kernel 6.18.68-1-cachyos-lts, AMD Ryzen 5 3600,
  16 GB RAM, GTX 1660 SUPER 6 GB, NVIDIA 580.196.11
PC B (guest, 1 hang): CachyOS, kernel 7.4.0-2-cachyos, Intel Core i7-9750H,
  32 GB RAM, GTX 1650 4 GB, NVIDIA 620.85.02
Both: Proton Experimental, niri (Wayland), 1920x1080, 60 FPS, FSR 3.1.6 rendering
  at 1128x636
On PC A, all hangs but the first ran with open kernel modules that carry a
community patch for NVIDIA/open-gpu-kernel-modules issue 1547. PC B is unpatched.
```

## Connection type

Unknown

## Game and party setup

```text
CUSA03173, update 1.09. Party of 2, connected through the Nightwatch relay server
(the form has no relay option). Both PCs are on Wi-Fi in the same home network.
No mods added; only the features that come with Nightwatch.
Off on both PCs: depth of field, motion blur, contact shadows, point shadows,
frame generation. Dynamic shadows are on.
Extra variables: BB_GUEST_IN_PLACE, see the table below.
```

## Steps, expected result and actual result

```text
1. Start a party game: PC A hosts, PC B joins.
2. Play normally. There is no known trigger.
3. After 9 to 82 minutes the picture stops on one of the PCs.

Frequency: on PC A about once per hour of play. Times are EST (UTC-5), December 2026:

  PC  When          Minutes  Map                BB_GUEST_IN_PLACE
  A   24, 17:31     82       Hunter's Dream     0
  A   24, 22:14     11       Central Yharnam    0
  A   24, 23:57     72       m23                0
  A   25, 14:29     9        m24_00             0
  B   25, 14:36     10       m24_00             1 (default)
  A   25, 15:11     38       m23_00             0
  A   25, 15:42     28       m23_00             1 (default)

Expected: the game keeps running.
Actual: the picture stops and never comes back. The PC and the game's network code
keep running, and the game does not restart by itself; we have to close it. Heat and
video memory look normal: 63 C and 4.5 of 6 GB on PC A at 15:42, 73 C and 3.3 of
4 GB on PC B. The card drops to about half its power and reports 100% load. On
PC A the driver logged this 1 to 6 minutes later, in 5 of the 6 hangs:
  Xid 109, name=bb:window, errorString CTX SWITCH TIMEOUT

WHERE IT STOPS
Both hangs with BB_GUEST_IN_PLACE=1 have a watchdog report. The GPU finished the
one-group dispatch before cs 2da7fe60 and never started cs 2da7fe60.

PC A, 15:42, 7 seconds after the host was revived at a lamp:
  the GPU finished #115150700 but did not start #115150701
  #115150700 finished: dispatch cs 00000000a954e79d, 1x1x1 groups
  #115150701 next: indirect dispatch cs 000000002da7fe60, arguments at
    0x10dbb841f0 (the GPU read 163x1x1 groups), a copy (guest memory now 5x1x1)

PC B, 14:36:
  the GPU finished #17078528 but did not start #17078529
  #17078528 finished: dispatch cs 000000004ca76892, 1x1x1 groups
  #17078529 next: indirect dispatch cs 000000002da7fe60, arguments at
    0x10dbce3bf0 (the GPU read 8x1x1 groups), a copy (guest memory now 0x1x1)

The five hangs with BB_GUEST_IN_PLACE=0 have no watchdog report, only the freeze
report. It looks the same each time: 3 draw submissions unfinished, bb:DrawRec and
one unnamed thread waiting in winevulkan.dll. So we think it is the same hang, but
we cannot show that.

WHAT WE FOUND IN YOUR SOURCE
- engine/docs/party/campaign_soak.md describes this pair, 4ca76892 then 2da7fe60:
  the two loops of 2da7fe60 run up to a count read from the emitter data (binding
  3, dwords 0 and 580), so stale data could make them run for billions of rounds.
- engine/docs/memory_model_fps_sink.md has an RTX 2070 that stopped at the same
  place.
- The indirect clamp was active in both games. It checks the group count, not
  these loop counts.
- The copied arguments are written after the "before" marker, into a slot that is
  reused. As the marker was not reached, are 163 and 8 perhaps left over from
  older dispatches?

Questions:
1. Could the two loops of 2da7fe60 get an upper limit when the shader is
   translated, or could the emitter counts be checked before the dispatch?
2. Is there a switch in 0.3.4 that avoids this? We plan to try BB_DRAW_PIPE=0.
3. With BB_GUEST_IN_PLACE=0 the watchdog thread does not seem to start, so those
   hangs leave no breadcrumbs. Could it run there too?
We can run a test build on both PCs.

SEPARATE: A CRASH WITH BB_ASYNC_SUBMIT=0
With BB_GUEST_IN_PLACE=0 BB_ASYNC_SUBMIT=0, PC A crashed twice on 24 December, 9
and 4 minutes into the game. No Xid, exit code 139. Without BB_ASYNC_SUBMIT=0 we
have not seen it.
  Host fault 0xc0000005 at bb-probe.exe+0x5bf8, writing address
  0000000100000000 (thread bb:VkRecorder, the second time bb:VkRecorder2)
  bb-probe.exe+0x5bf8 < +0x23fcb2 < +0x7d0412 < ucrtbase.dll+0x2323b

Possibly related: NW-a08f4da on your Discord, also a GTX 1660 Super.
Not tested: Windows, other Proton versions, older Nightwatch releases, upscaler off.
Last working release: unknown.
```

## Reviewed logs

```text
These are excerpts or cleaned logs instead of last_session.log and
previous_session.log: names, addresses and party codes are removed.
- hang-6-15-42-gtx1660super.log: PC A, 15:42, watchdog and freeze report
- hang-luminous-14-36-gtx1650.log: PC B, 14:36, watchdog and freeze report
- hang-1-17-31.log, hang-2-22-14.log: full logs of the first two hangs on PC A
- crash-22-33.log: the first crash with BB_ASYNC_SUBMIT=0
We also have the crash dumps. They contain player names, so we can only send them
privately.
```
