# Install guide

Condensed from the projects' own instructions, checked 2026-12-23. Not yet tried on a real PC.
Why these two options: [01-research.md](01-research.md).

- **All players on Windows:** [Option A, SuperMedo](#option-a-supermedo-windows)
- **Any player on Linux:** [Option B, Nightwatch](#option-b-nightwatch-windows-and-linux)

Every player needs the same option and the same version.

## Game files (both options)

Each player needs their own dump of Bloodborne with update 1.09. Neither project provides game files.

1. Use **CUSA03173** (European Game of the Year edition) for everyone. It includes The Old Hunters. SuperMedo
   users fixed a "can't reach co-op server" error by switching to the European version
   ([thread](https://forum.bbport.de/d/888)).
2. Unpack the base game and the 1.09 update into two separate empty folders.
3. Copy everything from the update folder over the base game folder and replace the existing files.
4. Check that `eboot.bin`, `sce_module`, `sce_sys` and `dvdroot_ps4` are directly inside the result. It is about
   29 GB.
5. Check that `eboot.bin` is the clean 1.09 file: exactly **93,825,704 bytes**. Do not use one with a 60 FPS
   patch; both options add their own.

Source: [SuperMedo install guide](https://bbport.de/install/).

## Option A: SuperMedo (Windows)

### Install

1. Download `Bloodborne-Windows.zip` from
   [release 1.9.9](https://github.com/Supermedo/bloodborne_pc/releases/tag/windows-v1.9.9).
2. Compare the checksum in PowerShell with `Get-FileHash .\Bloodborne-Windows.zip`:

   ```text
   ce9d911b8aad4ec2514463f9b745f00b0bde254efa29dadb14ea709700cf9ff5
   ```

3. Extract it to a plain folder such as `C:\Games\BBPort`, not OneDrive or Program Files.
4. Run `Bloodborne.exe`. If SmartScreen appears, choose **More info**, then **Run anyway**.
5. Follow the first-start guide and pick the game folder.
6. Press **PLAY** once to confirm that the normal game runs. Stutter in the first minutes is normal while shaders
   are built.

### Play seamless co-op

`bbport.de` has no step-by-step page for this. These steps come from the
[1.9.8 release notes](https://github.com/Supermedo/bloodborne_pc/releases/tag/windows-v1.9.8) and the text in the
launcher's source code.

1. Everyone: open **Online play** and sign in to **SuperMedo Server** with Discord or a free account.
2. One player: create a **party code** on the Online page and send it. The others paste it there.
3. Everyone: open the **Seamless co-op** page. The team leader's rules (difficulty, revival, travel) apply to the
   whole team.
4. Everyone: press **Play Seamless co-op** on that page. The large PLAY button starts the *normal* game.
5. Start a **new character**, as the project recommends. Seamless co-op keeps separate saves in `seamless\user`.
6. On the team screen, gather the team, then the leader chooses **Begin the hunt**. **F2** opens the team screen in
   the game.

### If players cannot see each other

There is no confirmed fix. Rejoining the session helped one user ([thread](https://forum.bbport.de/d/839)). First
check that everyone has the same version, the same game edition and the same mods. If it keeps happening, switch
the whole group to option B.

### Linux beta (not recommended)

The [Linux beta 1](https://github.com/Supermedo/bloodborne_pc/releases/tag/linux-seamless-beta.1) AppImage has a
**Seamless co-op** tab, but several users could not connect. If the log shows `403` for `ss.info`, one user on
NixOS fixed it like this ([thread](https://forum.bbport.de/d/813), unofficial):

```sh
# Close the game and the launcher first. Run from the folder with the AppImage.
d="$HOME/.local/share/bbport/seamless/user"
[ -f "$d/host_overrides.json" ] && cp -n "$d/host_overrides.json" "$d/host_overrides.json.before-fix"
cp "$d/host_overrides.custom.json" "$d/host_overrides.json"
SHADPS4_HTTP_HOST_OVERRIDES_JSON="$d/host_overrides.custom.json" ./Bloodborne-Linux-x86_64.AppImage
```

## Option B: Nightwatch (Windows and Linux)

### Install on Windows

1. Download `NightwatchCoop-v0.3.4-win64.zip` from
   [release 0.3.4](https://github.com/vladtepes22/NightwatchCoop/releases/tag/v0.3.4).
2. Compare the checksum:

   ```text
   4fe3aec361434165ca8cc9060d23c82154672aeac280d5fb0d89fd5f0f892f82
   ```

3. Extract it to a normal folder such as `C:\Games`, not OneDrive or Program Files.
4. Run `Nightwatch Co-op.exe` and choose the game folder that contains `eboot.bin`.

### Install on Linux

There is no native build. The project's documented way is Steam's Proton
([source](https://github.com/vladtepes22/NightwatchCoop/blob/main/docs/linux.md)).

1. Run `just install nightwatch` in this repo. Or download the same zip by hand, check it with `sha256sum`, and
   extract it to `~/games/NightwatchCoop`.
2. Put the game dump beside it, in `~/games/CUSA03173`.
3. In Steam: **Games → Add a Non-Steam Game to My Library → Browse**, and pick `Nightwatch Co-op.exe`.
4. In the new entry: **Properties → Compatibility → Select compatibility tool**, pick **Proton 10** or newer, such as
   **Proton Experimental**. Older Steam versions first need **Force the use of a specific Steam Play compatibility
   tool** ticked.
5. Start it from Steam and choose the game folder under `Z:\home\<you>\games\CUSA03173`.

The project says the in-game map generator may not work under Proton yet.

### Play co-op

Source: [hosting guide](https://github.com/vladtepes22/NightwatchCoop/blob/main/docs/hosting.md).

1. **Host:** on the **Play** page choose **Host**, set **Party type** to **Online**, set the player limit and a
   **password**, then press **Host**.
2. **Friends:** choose **Join** and pick the party in the **Lobby**, or press **Join** next to the host in the
   friends list.
3. Everyone continues or creates a character. A new character first plays the prologue alone: get both starting
   weapons in the Hunter's Dream, then travel to any lamp. It then joins by itself.

### If friends cannot connect

Only the host needs a reachable port.

1. Read the **Network line** on the host's Play page while the game runs.
2. On Windows, press **Fix firewall issues** on the host's Play page. On Linux with UFW, `just doctor` shows whether
   the port is open. To open it on the host for your home network, with your own network's address:

   ```sh
   sudo ufw allow from 192.168.0.0/24 to any port 9307 comment Nightwatch
   ```
3. Let another player host.
4. Forward port **9307, TCP and UDP**, to the host and restart the game.
5. Or use a VPN such as Tailscale: set **Party type** to **Local** and send the party code.

If no direct connection works, the game uses the Nightwatch relay by itself.

## Before each session

- Everyone updates to the same version. Nightwatch versions cannot play with each other.
- Everyone uses the same gameplay mods, or none, with cheats off.
- Back up the saves: `seamless\user` (SuperMedo) or `user\savedata_party` (Nightwatch).
