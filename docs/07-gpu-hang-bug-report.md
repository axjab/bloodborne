# Bug report: the GPU hangs before the game's particle shaders

Draft, not sent yet. Copy each block into the field of the same name in
[Nightwatch's bug form](https://github.com/vladtepes22/NightwatchCoop/issues/new?template=bug_report.yml).

**Attach at least `hang-6`, `hang-10` and `hang-luminous`** from `~/games/crash-logs/gpu-hang-bug-report` on `luminous`:
they show the place. The other logs there are extra. Read each file through once first: the report is public. They
stay out of this repo. Do not attach a crash dump: it contains player names.

Background: [the cause as far as known](08-incident-2026-12-25.md#the-cause-as-far-as-known), and
[the first hangs](04-incident-2026-12-24.md#a-different-failure-only-the-game-hung-1731-and-2214).

## Title

```text
[Bug] GPU hang before the indirect particle dispatches (cs 2da7fe60, 42f2a521) on GTX 1660 SUPER and GTX 1650, 11 times in 2 days
```

## Release and build

```text
v0.3.4
```

## Your role

Host

## Hardware and software

```text
PC A (host, 9 hangs): CachyOS, kernel 6.18.68-1-cachyos-lts, AMD Ryzen 5 3600,
  16 GB RAM, GTX 1660 SUPER 6 GB, NVIDIA 580.196.11
PC B (guest, 2 hangs): CachyOS, kernel 7.4.0-2-cachyos, Intel Core i7-9750H,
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
Extra variables: see the table below. The launcher's experimental options are at
their defaults, so BB_HOT_PAGES=2 except at 19:24.
```

## Steps, expected result and actual result

```text
1. Start a party game: PC A hosts, PC B joins. At 18:50 PC B had not joined.
2. Play normally. There is no known trigger.
3. After 2 to 82 minutes the picture stops on one of the PCs.

Frequency: on PC A 6 times in under 2 hours of play on 25 December. Times are EST (UTC-5), December 2026:

  PC  When          Minutes  Map                BB_GUEST_IN_PLACE
  A   24, 17:31     82       Hunter's Dream     0
  A   24, 22:14     11       Central Yharnam    0
  A   24, 23:57     72       m23                0
  A   25, 14:29     9        m24_00             0
  B   25, 14:36     10       m24_00             1 (default)
  A   25, 15:11     38       m23_00             0
  A   25, 15:42     28       m23_00             1 (default)
  A   25, 18:50     9        m23_00             0, with BB_DRAW_PIPE=0
  A   25, 19:24     17       m23_00             0, with BB_HOT_PAGES=0
  A   25, 19:33     2        m23_00             0, with BB_NATIVE_SHADERS=0
  B   25, 20:07     8        m23_00             1 (default)

Expected: the game keeps running.
Actual: the picture stops and never comes back. The PC and the game's network code
keep running, and the game does not restart by itself; we have to close it. Heat and
video memory look normal: 63 C and 4.5 of 6 GB on PC A at 15:42, 73 C and 3.3 of
4 GB on PC B. The card drops to about half its power and reports 100% load. On
PC A the driver logged this 10 seconds to 6 minutes later, in 8 of the 9 hangs:
  Xid 109, name=bb:window, errorString CTX SWITCH TIMEOUT

WHERE IT STOPS
All three hangs with BB_GUEST_IN_PLACE=1 have a watchdog report. The GPU finished the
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

PC B, 20:07:
  the GPU finished #26146056 but did not start #26146057
  #26146056 finished: dispatch cs 00000000a954e79d, 1x1x1 groups
  #26146057 next: indirect dispatch cs 000000002da7fe60, arguments at
    0x10db87d2f0 (the GPU read 8x1x1 groups), a copy (guest memory now 0x1x1)

PC A, 19:33, with BB_GUEST_IN_PLACE=0 BB_NATIVE_SHADERS=0. No watchdog report, so
I read the breadcrumbs from the memory of the hung process:
  the GPU finished #6422260 but did not start #6422261
  #6422260 finished: dispatch cs 00000000a509af23, 1x1x1 groups
  #6422261 next: indirect dispatch cs 0000000042f2a521, arguments at 0x10dc2e7ff0
  #6422262: dispatch cs 000000004ca76892, 1x1x1 groups
  #6422263: indirect dispatch cs 000000002da7fe60, arguments at 0x10dc2f37f0

So it is not one shader. Each time a 1x1x1 dispatch finished, and the "before" marker
of an indirect particle dispatch was never written.

The other hangs with BB_GUEST_IN_PLACE=0 have no watchdog report, only the freeze
report. It looks much the same each time: 2 or 3 submissions unfinished, bb:DrawRec
and one unnamed thread waiting in winevulkan.dll. With BB_DRAW_PIPE=0 it is
shadPS4:GpuCommandProcessor instead of bb:DrawRec. So I think it is the same hang, but
I cannot show that.

WHAT I FOUND IN YOUR SOURCE
- engine/docs/party/campaign_soak.md suspects the two loops of 2da7fe60, which run up
  to a count from the emitter data (binding 3, dwords 0 and 580). I doubt that now:
  the dispatch never started, and the counts I could still read in guest memory were
  2 and 6. I could not tell which of them belonged to the stuck frame.
- Between the two markers DispatchIndirectRecord flushes barriers and records
  ClampDispatchArgs: a 1x1x1 dispatch and a compute-to-indirect barrier. So the GPU
  seems to be stuck there, if the markers are exact on NVIDIA.
- engine/docs/memory_model_fps_sink.md has an RTX 2070 that stopped at the same
  place.
- "the GPU read NxNxN groups" can mislead: the slots are reused, and commands that
  never ran show old values too.

POSSIBLE WORKAROUND: BB_INDIRECT_CLAMP=0
With BB_GUEST_IN_PLACE=0 BB_INDIRECT_CLAMP=0, PC A ran for about 3 hours without a
hang, after 6 hangs in under 2 hours of play earlier the same day. PC B kept the
clamp on and hung during that time. PC B then also ran for over 2.5 hours without a
hang, so this is not proof.

Questions:
1. Could the clamp dispatch or its barrier hang on NVIDIA (Turing), or anything else
   recorded between those two markers?
2. Is BB_INDIRECT_CLAMP=0 safe to keep using? BB_DRAW_PIPE=0, BB_HOT_PAGES=0 and
   BB_NATIVE_SHADERS=0 do not help: PC A hung after 9, 17 and 2 minutes with them.
3. With BB_GUEST_IN_PLACE=0 the watchdog thread does not seem to start, so those
   hangs print no breadcrumbs. Could it run there too?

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
- hang-8-18-50-gtx1660super.log: PC A, 18:50, freeze report with BB_DRAW_PIPE=0
- hang-9-19-24-gtx1660super.log: PC A, 19:24, freeze report with BB_HOT_PAGES=0
- hang-10-19-33-gtx1660super.log: PC A, 19:33, freeze report with BB_NATIVE_SHADERS=0,
  and at the end the breadcrumbs from memory
- hang-luminous-14-36-gtx1650.log: PC B, 14:36, watchdog and freeze report
- hang-luminous-20-07-gtx1650.log: PC B, 20:07, watchdog and freeze report
- hang-1-17-31.log, hang-2-22-14.log: full logs of the first two hangs on PC A
- crash-22-33.log: the first crash with BB_ASYNC_SUBMIT=0
We also have the crash dumps. They contain player names, so we can only send them
privately.
```
