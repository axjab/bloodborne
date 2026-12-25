# Bloodborne on PC with seamless co-op

Goal: install Bloodborne on PC and play it with friends in seamless co-op.

Decision: everyone plays on CachyOS, so the group uses **Nightwatch Co-op 0.3.4** through Proton.

Status (2026-12-25): co-op works between two PCs, for hours at a time, but two problems are not solved:

- **The game hangs** on both PCs, while the PC keeps working. It looks like a bug in Nightwatch:
  [findings](docs/08-incident-2026-12-25.md).
- **The whole PC froze** on 23 and 24 December, and not since. The one crash report points to an NVIDIA driver bug, but
  [why the freezes stopped is unknown](docs/08-incident-2026-12-25.md#why-the-whole-pc-no-longer-freezes).

## Updates

Extract PS4 .pkg files with `https://github.com/xXJSONDeruloXx/ps4-pkg-tools`
Use `make` to build binaries in build/, then
```bash
ps4-pkg-tool *.pkg ./output
```

## Check your PC

```sh
sudo pacman -S --needed just
just doctor
```

It shows your hardware, Proton, Nightwatch, game and saves, and lists what is left to do before you can play. The
Freezes card tells whether this PC has the NVIDIA driver bug that freezes everything, whether the patched driver is
really running, and what the last crash report says. The Bluetooth card shows whether the controller connected after the
last few starts, and what was done to the adapter; `docs/06-bluetooth.md` explains it. For
hosting, it also shows this PC's local IP and whether the UFW firewall lets guests in; guests can ignore that. It
compares every game file with a checksum list, which takes about half a minute on an SSD the first time. Later runs
only read files that changed; `just doctor --full` reads them all again, for example if you suspect a failing disk.
It changes nothing but its own cache in `~/.cache/bloodborne-doctor`. The program is included as `bin/doctor`; its source is in `tools/doctor/`.

The defaults are `~/games/NightwatchCoop` and `~/games/CUSA03173`. For other folders, set `NIGHTWATCH_DIR` or
`GAME_DIR`, for example `GAME_DIR=/mnt/games/CUSA03173 just doctor`.

## Keep this repo up to date

Every `just` command looks for updates in the background, without slowing the command down. If there are any, a popup
says so once, and each `just` command shows a line until you have them. `just doctor` warns about it too.

```sh
just update
```

It does the same as `git pull`, and never overwrites your own changes. Without a network, nothing happens.

## Download and install

```sh
sudo pacman -S --needed just jq rsync
echo 'GAME_SOURCE=myserver:path/to/bloodborne' >> .env
just install
```

`GAME_SOURCE` is where your own dump is: `host:path` over SSH, or a local folder such as an SSD. It must hold either
the base game and 1.09 update as two `.pkg` files, or one archive of the finished game folder. Git ignores `.env`, so
your server stays private. The `.pkg` files need `ps4-pkg-tool`, see [Updates](#updates).

| Command | What it does |
|---|---|
| `just ping` | Checks that GitHub and your game server answer |
| `just download` | Downloads both to `~/games`, without installing. Also `just get` and `just pull` |
| `just install` | Asks first, then installs both, and downloads what is missing |

Add `nightwatch` or `bloodborne` to do only that one, without the question. `nightwatchcoop` also works.

- Nightwatch is always the latest stable release. If that is not the version the party uses, it says so.
- Updating Nightwatch keeps saves, mods and settings.
- Bloodborne is put in place only if every file matches the checksum list. It needs about 60 GB free while unpacking,
  besides the download. An interrupted download continues when you run the command again.
- Downloads are kept, so you can delete `~/games/bloodborne-dump` and the zip afterwards. For another folder, set
  `DOWNLOAD_DIR`.
- Adding Nightwatch to Steam is still [a manual step](docs/02-install-guide.md#install-on-linux).

## Controller does nothing in a party game

Nightwatch 0.3.4 through Proton can miss a controller that was connected before a party game started, as host or guest.
Solo games are fine. The touchpad still works, because Linux treats it as a mouse. Run this once on each PC:

```sh
just pad on
```

From then on, when Steam has a controller and the game does not, it briefly connects a second one that sends no input,
which makes Proton look again. The controller works about 10 seconds after the game starts looking for one.
`just pad` shows whether it is on, and `just pad off` turns it off. Run `just pad on` again after moving or updating this
repo.

Without it: turn the controller off and on again once the title screen shows.

If it still fails, follow [the incident report](docs/04-incident-2026-12-24.md#the-controller-does-nothing).

## Record freezes

If the whole PC freezes while playing, turn the recorder on once on that PC. It needs an NVIDIA card.

```sh
just record on
```

From then on it starts at every login and records each Nightwatch session by itself.

| Command | What it does |
|---|---|
| `just record` | Shows whether it is on, where the recordings are, and how the last five sessions ended |
| `just record on` | Turns it on. Run it again after moving this repo or updating it |
| `just record off` | Turns it off and keeps the recordings |

**Recordings are in `~/games/crash-logs`, one folder per session, and stay there after a reboot.** For another folder,
set `RECORD_DIR` in `.env`. They are never deleted automatically.

After a freeze, wait about 4 minutes if you can, so that Linux can report what is stuck. Then reboot, log in and run
`just record`. The recorder writes the result at login, to `RESULT.txt` in the folder of that session:

| In the recording | Points to |
|---|---|
| `intermapRegisterDmaMapping` or `btreeUnlink` in `kernel.log` or `kernel-full.log` | [a known NVIDIA 620 driver bug](https://github.com/NVIDIA/open-gpu-kernel-modules/issues/1540) |
| `gpu.csv` stops before `system.csv` | the graphics driver hung |
| Both stop together, without errors | the whole system locked up or lost power |
| Temperatures climb just before the end | overheating |

## Documents

| Document | Content |
|---|---|
| [docs/01-research.md](docs/01-research.md) | Every co-op option found, the evidence, the ranking, risks and gaps |
| [docs/02-install-guide.md](docs/02-install-guide.md) | Official install and co-op steps for the two options worth using |
| [docs/03-game-files-checklist.md](docs/03-game-files-checklist.md) | Which game files are needed, and how to check them |
| [docs/04-incident-2026-12-24.md](docs/04-incident-2026-12-24.md) | The controller problem and the PC freezes: what to do if they come back, the evidence and what is still unknown |
| [docs/05-controller-bug-report.md](docs/05-controller-bug-report.md) | The controller bug report for Nightwatch, ready to post |
| [docs/07-gpu-hang-bug-report.md](docs/07-gpu-hang-bug-report.md) | Draft bug report for Nightwatch: the game hangs or crashes, but the PC keeps working |
| [docs/08-incident-2026-12-25.md](docs/08-incident-2026-12-25.md) | The newest hangs on both PCs, where the graphics card gets stuck, and the next thing to test |

## Conclusion

- **Most established: SuperMedo's Bloodborne port (bbport), version 1.9.9.** Seamless co-op is built in.
  It leads on every adoption figure that could be measured.
- **It fits only if every player is on Windows.** Its seamless mode has open, unresolved bug reports on
  Linux, and the PC this research ran on uses Linux (CachyOS).
- **For Linux, or a mixed group: Nightwatch Co-op 0.3.4.** It is much smaller, but it is built around co-op,
  its developers publish Linux (Proton) steps, and the former leading mod (BBSC) reportedly merged into it.
- **For exactly two players on Windows: Hunters' Accord** is a further option. It uses Steam networking and needs a
  FromSoftware game on each Steam account.
- **Avoid BBSC / Yharnam Together downloads that use the public server.** `seamlesshunt.com` is offline.

The projects cannot play with each other: **every player needs the same project and the same version.**

## Each player needs

1. Nightwatch 0.3.4, the same version as everyone else.
2. Their own dump of Bloodborne, ideally `CUSA03173`, with a clean 1.09 update.
