# Bloodborne on PC with seamless co-op

Goal: install Bloodborne on PC and play it with friends in seamless co-op.

Decision: everyone plays on CachyOS, so the group uses **Nightwatch Co-op 0.3.4** through Proton.

Status (2026-12-23): on the first PC, Nightwatch is unpacked and added to Steam, and the clean 1.09 game files are
checked. The game starts and saves in Solo. Co-op has not been tested yet.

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

It shows your hardware, Proton, Nightwatch, game and saves, and lists what is left to do before you can play. It
compares every game file with a checksum list, which takes about half a minute on an SSD the first time. Later runs
only read files that changed; `just doctor --full` reads them all again, for example if you suspect a failing disk.
It changes nothing but its own cache in `~/.cache/bloodborne-doctor`. The program is included as `bin/doctor`; its source is in `tools/doctor/`.

The defaults are `~/games/NightwatchCoop` and `~/games/CUSA03173`. For other folders, set `NIGHTWATCH_DIR` or
`GAME_DIR`, for example `GAME_DIR=/mnt/games/CUSA03173 just doctor`.

## Documents

| Document | Content |
|---|---|
| [docs/01-research.md](docs/01-research.md) | Every co-op option found, the evidence, the ranking, risks and gaps |
| [docs/02-install-guide.md](docs/02-install-guide.md) | Official install and co-op steps for the two options worth using |
| [docs/03-game-files-checklist.md](docs/03-game-files-checklist.md) | Which game files are needed, and how to check them |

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
