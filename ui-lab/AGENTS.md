# ui-lab: experiments with the screen of doctor

Other ways to show the doctor report, tried one small feature at a time and
rated by the user. The original in `tools/doctor/` is never changed from here.
A side project: skip this folder for anything about getting the game to run.

|Path|What|
|---|---|
|`ideas.md`|ideas not tried yet|
|`ratings.md`|every feature tried, with the user's verdict|
|`01-fold/`, ...|one program per experiment|
|`internal/doctor/`|the check results, as they arrive|
|`internal/look/`|the original look, to start from|
|`_feed/`|builds `tools/doctor` as a source of JSON lines, so nothing is copied|
|`samples/`|invented PCs, to see a report this PC does not give|
|`justfile`|`try`, `sample` and `check`|

## One round

1. Take one idea from `ideas.md`: the user's pick, or a small one.
2. Build it in the next numbered folder. Change one thing compared to the
   original look plus the features rated `keep`, so the verdict is about that thing.
3. Run `just check`, then look at it in a real terminal: this PC, both samples,
   and a terminal of 24 lines.
4. Move the idea to `ratings.md` as `waiting`, and ask the user: keep or not?
5. Write down the verdict and the user's own words. Only the user rates.

One round at a time: no new experiment while one is `waiting`.

## Rules

- Any Go library is fine; `go.mod` here is separate from the one of doctor.
- Keep the exit statuses of the original: 0 ready, 1 something to fix, 130 interrupted.
- Every fix must stay readable and copyable, also after quitting.
- Programs stay after a `drop`, so that they can be compared again.
- Replacing the original is a separate decision of the user.
