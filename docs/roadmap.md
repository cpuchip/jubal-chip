# Roadmap

Prove the floor before the building. Each milestone ends with a thing that *works* on the
real path, not a stub.

## M0 — drive REAPER *(the heartbeat)*  ✅ DONE — live-verified 2026-06-29

Go client ↔ Lua bridge round-trip. `jubal ping` returns `get_connection_status` from a live
REAPER.

- ✅ Go bridge client (`internal/bridge`), deterministic unit oracle green (mock IPC).
- ✅ `jubal ping` CLI; lean Lua bridge (`reaper_scripts/jubal_bridge.lua`, M0 commands).
- ✅ **Live round-trip PROVEN** — driven *headlessly* (no GUI): a temp `__startup.lua` loads
  the bridge, REAPER launches, `jubal ping` returns `{"engine":"jubal-chip","reaper":"7.76/x64",
  "version":"M0","success":true}`. `reaper` came from `reaper.GetAppVersion()` inside the live
  DAW. Cleaned up after (REAPER killed, startup file removed). The headless harness
  (launch → drive → render → verify → kill) is the build/test loop for everything below.

## M1 — construct + render

A real JSON decoder in the Lua bridge (params now matter); high-altitude tools:
`set_project` (tempo/key/scale), `add_track` (instrument by name/URI), `write_midi`
(beats-not-ticks, key/scale-constrained), `render`. Oracle: **in-key** check on written MIDI.
Done-signal: a bounced loop you can hear.

**Concrete REAPER recipe (learned 2026-06-29 from xDarkzx/Reaper-MCP, Apache-2.0 — so we
don't guess the API):**
- Track: `reaper.InsertTrackAtIndex(idx, true)` → `reaper.GetTrack(0, idx)`.
- Instrument (so MIDI is audible): `reaper.TrackFX_AddByName(tr, "ReaSynth", false, -1)` —
  ReaSynth is a stock synth, always present.
- MIDI item: `reaper.CreateNewMIDIItemInProj(tr, pos, pos+len, false)` →
  `take = reaper.GetActiveTake(item)`.
- Notes (beats→PPQ): `ppq = reaper.MIDI_GetPPQPosFromProjQN(take, qn)` (qn = beat in 4/4);
  `reaper.MIDI_InsertNote(take, false, false, startppq, endppq, chan, pitch, vel, true)`;
  then `reaper.MIDI_Sort(take)`.
- **Verify without render (the robust M1 oracle):** read the notes back with
  `reaper.MIDI_CountEvts` / `reaper.MIDI_GetNote(take, i)` and assert read-back == written.
  This proves the compose pipeline end-to-end *without* the fiddly render config.
- **Render (do this slice carefully, with REAPER open to debug):** `GetSetProjectInfo`
  `RENDER_SETTINGS`/`RENDER_BOUNDS` + `GetSetProjectInfo_String` `RENDER_FILE`/`RENDER_PATTERN`
  /`RENDER_FORMAT` (an opaque base64 blob — copy a known-good WAV cfg from xDarkzx's Python
  or REAPER's own "render-to-file" cfg export) + `reaper.Main_OnCommand(42230, 0)`.

**Build order:** JSON decoder → write_midi + read-back verify (headless oracle) → ReaSynth +
render (needs the format blob). The headless harness (M0) is the test loop. Notes you can
*hear* is the M1 done-signal — and that's also the first thing only Michael can judge (taste).

## M2 — master

REAPER FX chain to a target; style-profile data (LUFS/EQ) ported from xDarkzx's catalog.
Oracle: **loudness** check on the bounce. Done-signal: a mastered track.

## M3 — the covenant loop (the differentiator)

`analyze` (Python sidecar: music21 key/harmony + librosa features) → `recommend_changes`
(reason-annotated, diffed against a style fingerprint) → **you approve** → `apply_changes`
as editable tracks in one undo block. This is the loop nobody has shipped (Orpheus promises
it; it's all stubs). Ours to build right.

## Theory + knowledge (parallel track)

Digest real music-theory sources (sites / books / videos) into a knowledge base — the
scaffolding the model needs to stay in key and reason about harmony and genre. Use the
workspace's digestion tooling (yt-mcp for videos, research agents under the discernment
rubric, doc-construction). Eventually a knowledge pool in the pg-ai-stewards substrate, so
both jubal-chip and the human pull from one storehouse (the lore-engine vision). Source
list is Michael's to seed; otherwise start from the canonical, openly-licensed references.

## Later

Notation (LilyPond/MusicXML), live-coding (Strudel), audio→reference ingest, other DAWs.
Built only when they earn it.
