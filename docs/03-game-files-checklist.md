# Game files checklist

For your own dump of Bloodborne, Game of the Year edition (`CUSA03173`), with the 1.09 update.

## From the dump: 2 folders

Names vary by dump tool.

- [ ] Base game, for example `CUSA03173/`
- [ ] 1.09 update, for example `CUSA03173-patch/`

Copy the update over the base game and replace the existing files. The Old Hunters is already included.

## In the final game folder: 4 items

About 28,800 files and 29 GB in total.

- [ ] `eboot.bin`: the main program, taken from the **update**
- [ ] `sce_module/`: system libraries
- [ ] `sce_sys/`: metadata, including `param.sfo`
- [ ] `dvdroot_ps4/`: game data, which is nearly all of the files

## Checks

- [ ] `stat -c %s eboot.bin` prints `93825704`
- [ ] `sha256sum eboot.bin` prints the value below
- [ ] `strings sce_sys/param.sfo | grep CUSA` shows `CUSA03173`
- [ ] `find . -type f | wc -l` prints about 28,800

```text
d65f0b4f01d59166aed16f8604196d8b7dd805abbf0758b356e8f1354c9429f9
```

- The checksum comes from one project (BBSC). Dump tools can wrap the same program differently, so another size or
  checksum does not prove that the file was modified.
- `param.sfo` can say version `01.00` even when the 1.09 update is applied. `just doctor` wrongly reports that as a
  problem.

Sources: [SuperMedo install guide](https://bbport.de/install/),
[SuperMedo clean_eboot.py](https://github.com/Supermedo/bloodborne_pc/blob/windows/scripts/clean_eboot.py),
[BBSC architecture](https://github.com/CLSAMG22/BBSC/blob/main/docs/ARCHITECTURE.md).
