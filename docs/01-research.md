# Research: Bloodborne seamless co-op on PC

Snapshot of 2026-12-23. This scene changes weekly: check the release pages again before installing.

Labels: **[official]** stated by the project, **[measured]** read from an API or DNS during this research,
**[community]** reported by users, **[inference]** a conclusion drawn here.

## Background

- There is no official PC version. All options need your own PS4 dump of the game with update **1.09**.
- Two ways to run it exist: the **shadPS4** emulator, and **native ports** that run the game's own x86-64 code
  and translate its graphics to Vulkan. Most ports descend from `deadinside28/bloodborne_pc` ("bbport").
- Co-op development has moved from shadPS4 to the native ports. BBSC's last shadPS4 package is 0.0.2
  (2026-10-21).

## The four priority links

Supplied by the user, ordered by search ranking. All four were read on 2026-12-23. Search ranking shows
visibility, not whether a project still works.

| Link | What it covers | Usable now? |
|---|---|---|
| [Nexus Mods 576](https://www.nexusmods.com/bloodborne/mods/576) | Hunters' Accord | Yes, for exactly two players on Windows |
| [CLSAMG22/BBSC](https://github.com/CLSAMG22/BBSC) | BBSC | Not through its public server, which is offline |
| [Reddit thread](https://www.reddit.com/r/BloodbornePC/comments/1xcg3l0/we_finally_got_seamless_coop_working_on/) | Nightwatch Co-op announcement | Yes, Windows and Linux (Proton) |
| [GamingBible, 2026-10-14](https://www.gamingbible.com/news/platform/playstation/bloodborne-pc-seamless-co-op-mode-633540-20261014) | News article about BBSC | Outdated |

**Hunters' Accord** (version 0.2.16 on Nexus, updated 2026-12-08)

- 826 unique downloads, 909 total, 6 endorsements. Nexus marks the file "Safe to use".
- Two hunters per session. Windows only; Linux, macOS and more hunters are planned.
- Runs on shadPS4, at 30 or 60 FPS. The launcher offers to download the emulator.
- Uses Steam networking, so there is no separate server or account. Each player needs Steam and must own a
  FromSoftware game on it; both pick the same game in the launcher.
- The author says the whole game and DLC were completed in co-op, on "only a few setups".
- The co-op mod is closed source; the launcher is open source.

**BBSC**

- The README still describes the 0.0.1 test and its public server. See
  [What happened to BBSC](#what-happened-to-bbsc).

**Reddit thread: Nightwatch**

- Posted by u/TurtleyOps, who presents the project as their own. The co-op code is by visy.
- Positive: one user finished the game with a friend with "barely any issues" and found BBSC much worse. Another
  prefers it to SuperMedo's port.
- Negative: one user reports bosses ignoring the co-op players, and another a crash with code 139.
- The author calls it "far from perfect". Most comments are two months old and predate version 0.3.4.

**GamingBible**

- Describes BBSC as keeping friends together after deaths, travel and bosses, with shared progress and enemy
  scaling. It points to BBSC's GitHub page for installation and gives no steps of its own.
- Published one day after BBSC's first public test, so it predates the server shutdown.
- It says "up to five friends"; BBSC's README says five hunters in total, including the host.

## Ranking

### Adoption [measured]

| Project | GitHub stars | Discord members | Downloads | Latest release |
|---|---:|---:|---:|---|
| **SuperMedo bbport** | 6,037 | 22,792 | 1,033,020 | 1.9.9 (2026-12-08) |
| Lantern Engine | 2,291 | 5,935 | 271,754 | 0.9.43 (2026-11-17), 0.9.44 beta 1 (2026-12-07) |
| BBSC | 240 | 7,188 | 225,033 | v1.5.0 (2026-11-15) |
| Nightwatch Co-op | 92 | 1,216 | 36,185 | 0.3.4 (2026-12-14) |
| Yharnam Together | 26 | 357 | 21,630 | 1.5.0 (2026-11-12) |
| shadp2p | 25 | not checked | 874 | 2026-08-16 |
| Hunters' Accord | 1 | 31 | 909 on Nexus, 63 on GitHub | 0.2.16 (2026-12-08), 0.2.18 pre-release (2026-12-09) |

How to read the downloads:

- They count files, not people, and include repeat downloads for updates.
- SuperMedo: `Bloodborne-Windows.zip`, all releases. Nightwatch: zips only. Lantern: archives of the 100 newest
  releases. BBSC and shadp2p: all files. Yharnam Together: all files of the 30 newest releases.
- SuperMedo and Lantern figures cover the whole port, not only seamless co-op.

SuperMedo is the only project found with a public count of **seamless** players. Two samples on 2026-12-23
showed 86 hunters in seamless co-op, out of 265 and 268 online
([API](https://forum.bbport.de/api/bb-server)).

### Fitness for co-op

| Project | Players | Connection | Linux | Main problem |
|---|---|---|---|---|
| **SuperMedo bbport** | 5 | SuperMedo's server, free account | Beta, connection failures reported | Co-op engine unchanged since 2026-11-13; "can't see each other" reports |
| **Nightwatch Co-op** | 6 | Peer to peer, relay as fallback | Proton steps published | Small user base; fast-moving releases |
| Lantern Engine | 5 | Server in Frankfurt, or direct | Native beta | Release notes say the co-op changes were not played with two or more hunters |
| Yharnam Together | 5 | Self-hosted, VPN or open ports | In source, not released | No commits since 2026-11-15 |
| BBSC | 5 | Public server is offline | Server package only | Discontinued, reportedly merged into Nightwatch |
| bloodborne_linux (ayozetr) | 5 | Own server only | Native | Its docs say co-op is not tested with more than one player on Linux |
| Hunters' Accord | 2 | Steam relays or direct | Planned | Two players only; closed-source mod; small user base |
| shadp2p | not checked | Own server over Tailscale | Yes | Seamless mode incomplete: lantern travel can break |

bbhost (droogie, 982 stars) has normal co-op but no seamless mode. A Reddit comment says one is planned
[community].

## Verdict

**Most established: SuperMedo bbport.** It has the largest user base, community and download count, live
seamless players that can be verified, and official install documentation.

Reasons for caution:

1. **Its co-op engine is frozen.** The 1.9.9 notes say the engine is the one from 1.9.8.6 (2026-11-13)
   [official]. It is based on BBSC, whose development has stopped [inference: BBSC and Yharnam Together show no
   activity after 2026-11-15].
2. **Recurring sync bugs.** Forum threads [839](https://forum.bbport.de/d/839), [939](https://forum.bbport.de/d/939)
   and [953](https://forum.bbport.de/d/953) describe partners who are invisible to each other. The last one is on
   1.9.9 and had no reply [community].
3. **Linux seamless is unreliable:**
   - Windows build through Proton: the co-op engine did not start because
     `api-ms-win-core-debug-minidump-l1-1-0.dll` was missing ([729](https://forum.bbport.de/d/729), November).
   - Native Linux beta 1: several users cannot connect ([809](https://forum.bbport.de/d/809),
     [813](https://forum.bbport.de/d/813)). The latest report, on **CachyOS**, is from 2026-12-13 with no reply
     ([947](https://forum.bbport.de/d/947)).
   - The beta's own notes list a full signed-in co-op session as "not checked yet" [official].

**Best fit for Linux or mixed groups: Nightwatch Co-op** [inference]. It publishes Proton steps, runs scripted
host-and-guest tests for each release ([QA_TESTING.md](https://github.com/vladtepes22/NightwatchCoop/blob/main/QA_TESTING.md)),
and does not depend on a central game server. One user reported co-op working on Proton in October, with
graphical artifacts ([issue 5](https://github.com/vladtepes22/NightwatchCoop/issues/5)). Its docs also say Linux
support was built without a Steam Deck to test on.

## What happened to BBSC

BBSC was the best-known mod in October, so most articles and videos still point to it.

| Date | Event |
|---|---|
| 2026-08-16 | shadp2p releases an experimental seamless mode for shadPS4 |
| 2026-10-13 | BBSC 0.0.1, first public test |
| 2026-11-05 | BBSC and Yharnam Together release a joint 1.0.0 |
| 2026-11-06 | SuperMedo 1.9.8 adds seamless co-op based on BBSC |
| 2026-11-15 | Last BBSC release and last Yharnam Together commit |
| 2026-12-11 | A user reports that BBSC announced a merger with Nightwatch ([source](https://github.com/ayozetr/bloodborne_linux/issues/56)) |
| 2026-12-21 | `seamlesshunt.com` no longer resolves ([issue 54](https://github.com/CLSAMG22/BBSC/issues/54)) |
| 2026-12-23 | The same reporter, after checking BBSC's Discord: "the public server is gone" |

- The outage was confirmed here: the domain is registered, but its name servers answer `REFUSED` [measured].
- The merger is also stated by the author of the
  [Nucleus Co-op handler](https://github.com/framilano/BloodborneNucleusCoopHandler), a credited BBSC tester. The
  original announcement is on Discord and was not read directly.
- Yharnam Together 1.5.0 can still be **self-hosted**, because each group runs its own server.

## Community opinion

- For the port in general, Reddit comments from December often recommend **bbhost** or **Lantern Engine** over
  SuperMedo ([thread](https://www.reddit.com/r/BloodbornePC/comments/1yhwxl3)). That is about performance and
  single-player, not seamless co-op.
- YouTube: [SuperMedo seamless co-op](https://www.youtube.com/watch?v=aQPPE_lg8ts) (2026-11-07) shows a working
  session. [Narcolespy's guide](https://www.youtube.com/watch?v=KTxGOOLy76Y) (2026-11-02) covers Yharnam Together
  1.3.1. Nightwatch marks its [first setup video](https://www.youtube.com/watch?v=bYavrI0ca94) as outdated.

## Safety

- Download only from the GitHub release pages linked in the install guide, and compare the SHA-256.
- `bbport.org` is **not** SuperMedo's site; the official one is `bbport.de` [official].
- A "Bloodborne Setup" `setup.exe` from a game repack was flagged as malware
  ([Gridinsoft, 2026-12-09](https://blog.gridinsoft.com/bloodborne-setup-exe-trojan/)).
- The builds are unsigned, so Windows SmartScreen warns about them. A matching checksum proves the file is the
  published one, not that it is harmless.
- Nightwatch is peer to peer: players in your party can see your IP address. Set a party password [official].
- Use a unique password for a SuperMedo account. The Linux launcher stores it in its settings file [official].

## The PC used for this research

| Part | Found | Relevance |
|---|---|---|
| OS | CachyOS, Wayland (niri) | Rules out SuperMedo's supported Windows setup |
| CPU | Intel i7-9750H | Has AVX2; meets the ports' CPU needs |
| GPU | GTX 1650 Mobile | SuperMedo lists the GTX 1650 as minimum: 720p-1080p, about 30 FPS |
| RAM | 31 GB | Enough |
| Free disk | 216 GB | Enough; the game dump is about 29-35 GB |
| Software | Steam and Tailscale installed | Steam is needed for Proton |

Vulkan support was not confirmed: `vulkaninfo` gave no output. It is not known whether this is the PC you will
play on.

## Gaps

- **Reddit:** only the priority thread was read, with some replies collapsed. Other threads were seen as search
  excerpts.
- **Nexus Mods:** only Hunters' Accord was read. Nightwatch's page
  ([789](https://www.nexusmods.com/bloodborne/mods/789)) was seen as a search excerpt, so its Nexus downloads are
  missing from the ranking.
- **Links:** research stopped at the four priority links, so the other links were not re-checked after writing.
- **Google** was not queried directly; a web search tool was used instead.
- **Discord** announcements were not read.
- **Nothing was installed or played.** Stability claims come from projects and users.

## Main sources

- SuperMedo: [repository](https://github.com/Supermedo/bloodborne_pc) ·
  [1.9.9](https://github.com/Supermedo/bloodborne_pc/releases/tag/windows-v1.9.9) ·
  [1.9.8, co-op introduced](https://github.com/Supermedo/bloodborne_pc/releases/tag/windows-v1.9.8) ·
  [Linux beta 1](https://github.com/Supermedo/bloodborne_pc/releases/tag/linux-seamless-beta.1) ·
  [install guide](https://bbport.de/install/) · [FAQ](https://bbport.de/faq/)
- Nightwatch: [repository](https://github.com/vladtepes22/NightwatchCoop) ·
  [hosting](https://github.com/vladtepes22/NightwatchCoop/blob/main/docs/hosting.md) ·
  [Linux](https://github.com/vladtepes22/NightwatchCoop/blob/main/docs/linux.md)
- Lantern Engine: [repository](https://github.com/Awakenchan/LanternEngine) ·
  [help](https://awakenchan.github.io/LanternEngine/)
- BBSC: [repository](https://github.com/CLSAMG22/BBSC)
- Yharnam Together: [repository](https://github.com/Amanises-Yharnam-Together/BBSC-Yharnam-Together) ·
  [install guide](https://bloodborne.seamlesscoop.dev/docs/install)
- Others: [bloodborne_linux](https://github.com/ayozetr/bloodborne_linux) ·
  [bbhost](https://github.com/droogie/bbhost) · [Hunters' Accord](https://github.com/HappyEntity/HuntersAccord) ·
  [shadp2p](https://github.com/Wozzardman/shadp2p)
- Independent comparisons: [bloodbornepc.wiki](https://bloodbornepc.wiki/ports/) ·
  [pcport.games](https://pcport.games/bloodborne/multiplayer/)
