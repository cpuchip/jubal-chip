# jubal-chip — agent harness

A music intelligence and production engine, built the way we write software. Named for
Jubal (Genesis 4:21). The music sibling of garrison and llama-chip: a lean Go engine
driving a real tool (REAPER), oracle-floored, sovereign (all local — nothing here can be
pulled the way a gated cloud model can).

## Stewardship grant

Michael grants **commit + push stewardship** on this repo (`cpuchip/jubal-chip`,
public, Apache-2.0) to Claude (Claude Code CLI), 2026-06-29. Commit in regular steps
and push — the Dave rule. Reversible execution: act and commit. Genuine forks in the
vision (what jubal-chip *is*, its sound, its scope) stay surfaced. Sign commits with the
real agent in the `Co-Authored-By:` trailer.

## What it is (and isn't)

- **Is:** the AI as composer / producer / engineer **driving real instruments** — MIDI,
  arrangement, mixing, mastering, theory. "Any and all things musical," not a single-DAW
  wrapper.
- **Isn't:** an end-to-end neural audio generator. The model plays the instruments; it
  never *becomes* one.

## The discipline (how we work here)

1. **Oracle-floored autonomy.** The engine composes autonomously *where a deterministic
   check can catch the failure* (in-key? hit the target loudness? structure matches the
   spec?) and surfaces *where it can't* (is it **good** — Michael's ear, the oracle no code
   replaces). Build the oracle first; the green check is what makes the "act" side safe.
2. **Lean over comprehensive.** A dozen high-altitude tools, not 150. Fewer tools
   orchestrate better and keep the context budget sane.
3. **Verify on the real path.** A green unit test proves the *client*; the live REAPER
   round-trip proves the *system*. Don't report M0 done until a note is heard.
4. **Voice / honesty.** Concrete, direct, unadorned. No inflation — if a tool is a stub,
   say stub. The README describes what *works*, not what's planned (the Orpheus lesson).

## Architecture (short)

Go engine (stdlib-first) ↔ file-JSON IPC ↔ lean Lua bridge inside REAPER
(`reaper_scripts/jubal_bridge.lua`). Beats, never ticks. Go is right because the only
thing that truly needs Python (music21/librosa analysis) is a far-milestone sidecar;
drive/construct/render/master need none of it. Bridge protocol + hardening learned from
xDarkzx/Reaper-MCP (Apache-2.0); the engine and oracle floor are ours. Full:
`docs/architecture.md`. Roadmap: `docs/roadmap.md`.

## Build / test / run

```bash
GOWORK=off go build ./...      # a parent go.work isn't ours; build standalone
GOWORK=off go test ./...       # the bridge client's deterministic oracle
go build -o jubal.exe ./cmd/jubal && ./jubal.exe ping   # M0 live (needs REAPER + the Lua bridge)
```

## Memory

Keep `.mind/active.md` current and write a `.spec/journal/` entry at the end of a
substantive session, like the rest of the workspace.
