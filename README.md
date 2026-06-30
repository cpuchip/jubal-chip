# jubal-chip

> *"…the father of all such as handle the harp and organ."* — Genesis 4:21

A music intelligence and production engine you build **the way you write software** — so
the result is high-fidelity, mastered music made through real tools, not a black-box
audio model. Named for Jubal, the first musician named in scripture.

It is **sovereign by design.** It drives a local DAW (REAPER) through a local bridge, with
local knowledge. Nothing here can be pulled the way a gated cloud model can. This is the
music sibling of [garrison](https://github.com/cpuchip/garrison) and
[llama-chip](https://github.com/cpuchip/llama-chip): a lean Go engine driving a real tool,
oracle-floored, with the human deciding the taste no oracle can check.

## What it is (and isn't)

**Is:** the AI as composer, producer, and engineer **driving real instruments** — writing
MIDI, arranging, mixing, mastering, and reasoning about music with real theory.

**Isn't:** an end-to-end neural audio generator (Suno / Udio / diffusion). The model never
*becomes* the instrument. It plays them, the way a person does.

> "Any and all things musical." jubal-chip starts at REAPER production, but it is
> architected as a broader music intelligence — theory, composition, analysis, and a
> growing knowledge base — not a single-DAW wrapper.

## The split that makes it safe to automate

The engine does the **execution**; you own the **taste**. That maps to a deterministic
floor (the [oracle](https://github.com/cpuchip/pg-ai-stewards) pattern this workspace runs
on): jubal-chip can compose autonomously *where a check can catch the failure* — is this
MIDI in the declared key, did the render hit the loudness target, does the structure match
the spec — and surfaces to you *where it can't*: is this **good**. Your ear is the oracle
no code replaces.

## Architecture (one paragraph)

A **Go** engine (stdlib-first, like garrison) speaks a tiny **file-JSON IPC** protocol to a
lean **Lua bridge** running inside REAPER (`reaper_scripts/jubal_bridge.lua`). The model
talks in beats, never ticks; PPQ/tempo math lives in the bridge. Go is right here because
the only thing that truly needs Python — symbolic/audio analysis (music21, librosa) — is a
far-milestone sidecar, while drive, construct, render, and master need none of it. Mastering
is REAPER's own FX driven through the bridge, plus style-profile data; no external DSP.
The bridge protocol and hardening (heartbeat lock-file, atomic writes, static dispatch,
per-call caps) are learned from [xDarkzx/Reaper-MCP](https://github.com/xDarkzx/Reaper-MCP)
(Apache-2.0); the engine, the lean tool surface, and the oracle floor are ours. Full detail:
[`docs/architecture.md`](docs/architecture.md).

## Roadmap (prove the floor before the building)

| Milestone | What works |
|---|---|
| **M0** | Drive REAPER — Go client ↔ Lua bridge round-trip. One note, heard. *(the heartbeat)* |
| **M1** | Construct + render — write in-key MIDI, load instruments, bounce a real loop |
| **M2** | Master — REAPER FX chain to a target (style profiles ported from xDarkzx's data) |
| **M3** | The covenant loop — analyze → recommend-with-reasons → you approve → editable tracks |
| **Theory** | A digested music-theory knowledge base (sites/books/videos) — the scaffolding the model needs to stay in key and reason about harmony. Parallel track; eventually a pool in the substrate. |

Full detail + the "why this order" in [`docs/roadmap.md`](docs/roadmap.md).

## Status

M0 scaffold. The Go bridge client compiles and is unit-tested against a mock IPC dir; the
live round-trip against REAPER is pending the first run (verify on the real path). See
`docs/roadmap.md`.

## Quick start (once M0 is live)

```bash
go build ./cmd/jubal
# In REAPER: Actions → Show action list → Load ReaScript → reaper_scripts/jubal_bridge.lua → Run
./jubal ping        # round-trips get_connection_status through the bridge
```

## License

[Apache-2.0](LICENSE) © 2026 Michael Stufflebeam. Consistent with pg-ai-stewards and the
xDarkzx bridge patterns it learns from (patent grant included).
