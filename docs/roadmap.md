# Roadmap

Prove the floor before the building. Each milestone ends with a thing that *works* on the
real path, not a stub.

## M0 — drive REAPER *(the heartbeat)*  ← we are here

Go client ↔ Lua bridge round-trip. `jubal ping` returns `get_connection_status` from a live
REAPER.

- ✅ Go bridge client (`internal/bridge`), deterministic unit oracle green (mock IPC).
- ✅ `jubal ping` CLI; lean Lua bridge (`reaper_scripts/jubal_bridge.lua`, M0 commands).
- ⬜ **Live round-trip** — load the Lua bridge in REAPER, `jubal ping`, see the version.
  *This is the M0 done-signal; until a real REAPER answers, M0 is not done.*
  (Validation tactic: the Go client speaks xDarkzx's protocol, so it can be checked against
  that proven bridge to isolate "is our client right?" from "is our Lua right?".)

## M1 — construct + render

A real JSON decoder in the Lua bridge (params now matter); high-altitude tools:
`set_project` (tempo/key/scale), `add_track` (instrument by browser URI), `write_midi`
(beats-not-ticks, key/scale-constrained), `render`. Oracle: **in-key** check on written MIDI.
Done-signal: a bounced loop you can hear.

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
