# Architecture

## The shape

```
  AI agent (Claude, via MCP)            you (the taste / the Hinge)
        │                                        ▲
        ▼                                        │ surface: "is it good?"
  ┌──────────────────┐   file-JSON IPC   ┌───────────────────────┐
  │  jubal engine    │ ───────────────▶  │  jubal_bridge.lua     │
  │  (Go, stdlib)    │ ◀─────────────── │  (inside REAPER)       │
  │  tools + oracles │   command/response │  REAPER API           │
  └──────────────────┘                   └───────────────────────┘
        │
        └── (M3) Python sidecar: music21 / librosa — analysis only
```

The engine is **Go**. The bridge is **Lua** (it must run inside REAPER). They talk over a
folder of JSON files — no ports, no network, no cloud.

## Why Go (the decision, with evidence)

The question was Go vs Python. We answered it by reading how the working REAPER MCPs are
actually built (xDarkzx/Reaper-MCP, shiehn/total-reaper-mcp):

- **The client protocol is ~155 lines of file-IO.** Write `command.json`, poll
  `response.json`, check a heartbeat lock-file. Trivial in Go, and Go is *better* at it
  (concurrency, a single binary).
- **The Lua bridge is language-agnostic.** It runs inside REAPER and doesn't care what
  writes the JSON. We learn its protocol and hardening; we drive it from Go.
- **Mastering needs no Python.** xDarkzx's mix engine uses zero external DSP — it's
  REAPER's own FX driven through the bridge, plus style-profile *data* (LUFS/EQ targets).
  Go-drivable.
- **Theory for construction is trivial data** (a scale is a list of semitone offsets) —
  encode it in Go.

So M0 (drive), M1 (construct + render), and M2 (master) need **no Python at all.** Python
earns its place only at M3 — symbolic/audio *analysis* (music21 key/harmony, librosa
features) — where it is a **sidecar subprocess**, not the spine. Go also keeps the engine
in Michael's verification competence (he writes Go), which matters: he can read and own it.

## The bridge protocol

IPC dir: `$JUBAL_BRIDGE_DIR`, or `<tempdir>/reaper_mcp` (matches the default the working
ecosystem uses, so the Go client can be validated against xDarkzx's *proven* bridge before
our own is trusted).

| File | Direction | Contents |
|---|---|---|
| `command.json` | engine → bridge | `{"command": "...", "params": {...}}` (written atomically via `.tmp`+rename) |
| `response.json` | bridge → engine | `{"success": bool, "error": "...", ...}` |
| `server.lock` | bridge heartbeat | mtime rewritten every ~10s; engine treats >60s as dead |

Hardening adopted from xDarkzx (Apache-2.0): heartbeat lock-file, atomic writes, static
dispatch (no `loadstring`), per-call caps so a command never blocks REAPER's audio thread.
The model talks in **beats**, never ticks; all PPQ/tempo math lives in the bridge.

## The oracle floor (our differentiator)

None of the existing servers are oracle-floored. jubal-chip is, because that is how this
whole workspace earns autonomy ("the oracle is the switch"). Planned deterministic checks:

- **in-key** — generated MIDI conforms to the declared key/scale (catchable in Go for
  construction; music21-verified at M3).
- **loudness** — a render hit its target LUFS (a measurement on the bounce).
- **structure** — the arrangement matches the requested spec (bar counts, sections).

Green check → the engine may act-and-report. No check → it surfaces. The taste judgment
("is it *good*") has no oracle; that is always Michael's.

## Layers (the "all things musical" room)

1. **Production** — the REAPER engine (M0–M3). The first concrete capability.
2. **Theory + knowledge** — a digested music-theory base (sites/books/videos) giving the
   model the scaffolding to stay in key and reason about harmony/genre. Parallel track;
   eventually a knowledge pool in the pg-ai-stewards substrate (the lore-engine vision).
3. **Future surfaces** — notation (LilyPond/MusicXML), live-coding (Strudel), audio
   analysis, other DAWs. The architecture leaves room; we don't build them until they earn it.

## Attribution

Bridge protocol and hardening patterns learned from
[xDarkzx/Reaper-MCP](https://github.com/xDarkzx/Reaper-MCP) and
[shiehn/total-reaper-mcp](https://github.com/shiehn/total-reaper-mcp) (both Apache/MIT).
Theory will lean on [music21](https://music21.org); optional reference-mastering on
[Matchering](https://github.com/sergree/matchering). We reimplement patterns, our way; we
do not copy GPL source.
