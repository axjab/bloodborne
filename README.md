# Bloodborne on PC with seamless co-op

Goal: install Bloodborne on PC and play it with friends in seamless co-op.

Decision: everyone plays on CachyOS, so the group uses **Nightwatch Co-op 0.3.4** through Proton.

Status (2026-12-23): Nightwatch is unpacked on the first PC. A clean 1.09 game dump is still needed.

## Check your PC

Needs [just](https://github.com/casey/just) (`sudo pacman -S just`). Every recipe is read-only.

```sh
just           # list the recipes
just doctor    # is this PC ready to play?
just inspect   # show hardware, Proton, Nightwatch, game and saves
just check     # check this repo's scripts and doc links
```

The defaults are `~/Games/NightwatchCoop` and `~/Games/CUSA03173`. For other folders, set `NIGHTWATCH_DIR` or
`GAME_DIR`, for example `GAME_DIR=/mnt/games/CUSA03173 just doctor`.

## Documents

| Document | Content |
|---|---|
| [docs/01-research.md](docs/01-research.md) | Every co-op option found, the evidence, the ranking, risks and gaps |
| [docs/02-install-guide.md](docs/02-install-guide.md) | Official install and co-op steps for the two options worth using |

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
