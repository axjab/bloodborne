# AGENTS.md

Research, install steps and checks for playing Bloodborne in seamless co-op on
CachyOS, with Nightwatch Co-op through Proton.

## Where things live

| Path | What |
|---|---|
| `README.md` | the decision, current status and how to run `just doctor` |
| `docs/01-research.md` | the options compared, with evidence and gaps |
| `docs/02-install-guide.md` | install and co-op steps |
| `docs/03-game-files-checklist.md` | the game files needed, and how to check them |
|`docs/04-incident-2026-12-24.md`|start here when a controller fails or a PC freezes: steps, evidence, open questions|
|`docs/05-controller-bug-report.md`|the controller bug report for Nightwatch, ready to post|
|`docs/06-bluetooth.md`|why the controller does not connect to `xenon` after a restart: observations, suspects, and the tests with their results|
|`docs/07-gpu-hang-bug-report.md`|draft bug report for Nightwatch: the game hangs or crashes, but the PC keeps working|
|`docs/08-incident-2026-12-25.md`|log of the newest hangs on both PCs, one entry each, the cause as far as known, and the next test; add new incidents here|
|`justfile`|the interface: `just doctor`, `ping`, `download`, `install`, `record`, `crash` and `pad`, and the version and folders they use|
|`tools/driver-fix/`|patches for the NVIDIA driver bug that freezes the PCs, and the script that installs the built modules; the modules stay in `~/games/driver-fix`, outside this repo|
|`tools/games.sh`|the script behind `ping`, `download` and `install`; the game server comes from `GAME_SOURCE` in the ignored `.env`|
|`tools/crash.sh`|the script behind `crash`: lets a frozen PC restart itself and save a crash report, which `doctor` reads|
|`tools/pad.py`|the script behind `pad`, and the user service it installs: makes the game see the controller in party games|
|`tools/record.sh`|the script behind `record`, and the user service it installs; recordings go to `RECORD_DIR`, outside this repo|
|`tools/update.sh`|the script behind `update`, and the background `git fetch` that every `just` command starts through the `_updates` variable|
| `tools/doctor/` | the Go program behind it: `checks.go` judges, `probe.go` looks things up, `freezes.go` does both for the NVIDIA driver bug, `bluetooth.go` for the Bluetooth history, `integrity.go` compares the game with `game-1.09.sha256.gz`, `report.go` and `model.go` draw (Bubble Tea, Lip Gloss) |
| `bin/doctor` | the built program, committed for now so nobody needs Go |
|`VOICE.md`|how the owner writes, ignored by git; read it before drafting any text they will post, and create it with them if it is missing|
|`ui-lab/`|side project: experiments with the screen of `doctor`, and the user's ratings; only for UI work, start at its `AGENTS.md`|

## Rules

- After changing `tools/doctor/`, run `go vet ./...` there, then `just build`
  and `just doctor`. Commit the rebuilt `bin/doctor` with the source.
- `doctor` stays read-only, except for its checksum cache in `~/.cache/bloodborne-doctor`.
- `just doctor` exits 1 until the PC is ready to play. That is a finding
  about the PC, not a bug in the repo.
- When the party moves to a new Nightwatch release, change
  `NIGHTWATCH_VERSION` in the justfile, and the version and checksum in
  `docs/02-install-guide.md`.
- Never add game files, links to them, saves or logs to this repo.
