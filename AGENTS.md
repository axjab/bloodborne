# AGENTS.md

Research, install steps and checks for playing Bloodborne in seamless co-op on
CachyOS, with Nightwatch Co-op through Proton.

## Where things live

| Path | What |
|---|---|
| `README.md` | the decision, current status and how to run the checks |
| `docs/01-research.md` | the options compared, with evidence and gaps |
| `docs/02-install-guide.md` | install and co-op steps |
| `justfile` | the interface; `just` lists every recipe |
| `tools/` | the scripts behind the recipes; `lib.sh` holds the shared lookups |

## Rules

- Run `just check` after every change. A non-zero exit is a hard stop.
- `doctor`, `inspect` and `check` stay read-only.
- `just doctor` fails until the PC is ready to play. That is a finding about
  the PC, not a bug in the repo.
- When the party moves to a new Nightwatch release, change
  `NIGHTWATCH_VERSION` in the justfile, and the version and checksum in
  `docs/02-install-guide.md`.
- Never add game files, links to them, saves or logs to this repo.
