# jubal-chip — active board

## 2026-06-29 — M1 FIRST LIGHT + theory floor (same day as M0)

**✅ M1 — jubal made real audio** (`d4d01de`). `jubal demo` → in-key oracle (15 notes,
C major) gates → bridge `compose_demo` (tempo, ReaSynth track, MIDI in PPQ, render) →
valid **2.2 MB `jubal_first_light.wav`** (Ode to Joy, 8.5s, 44.1k stereo, `RIFF..WAVE`),
rendered headlessly, **delivered to Michael**. Render gotchas solved: `RENDER_FORMAT="evaw"`
(4-byte WAV default, no blob) + `RENDER_FILE`=dir / `RENDER_PATTERN`=filename (empty
pattern → REAPER makes a dir). The WAV is gitignored; the code that makes it is pushed.
**Ahead in M1:** split `compose_demo` into composable tools (set_project/add_track/
write_midi/render); key/scale from the spec, not hardcoded.

**✅ Theory floor started** — `docs/theory/fundamentals.md`, digested from **Open Music
Theory (CC BY-SA 4.0)**: scales/modes/minor-forms, key sigs, intervals, triads+7ths,
diatonic harmony — all as semitone facts the engine uses (generalizes the in-key oracle
beyond C major). First stone of the knowledge layer → eventually a substrate pool.

## 2026-06-29 — M0 scaffold shipped

Repo created (`cpuchip/jubal-chip`, public, Apache-2.0). Music intelligence + production
engine; Go spine + Lua bridge in REAPER; oracle-floored; "all things musical." Named by
Michael (Jubal, Gen 4:21) in the skunkworks session.

**Built + green (deterministic):**
- `internal/bridge/client.go` — the ~155-line file-JSON IPC client, stdlib-only, speaks
  xDarkzx's protocol (so it can be validated against that proven bridge).
- `internal/bridge/client_test.go` — 4 tests green (round-trip, ping, not-running, failure)
  against a mock in-process bridge. `GOWORK=off go test ./...` ok.
- `cmd/jubal` — `jubal ping`. Builds; pre-live it correctly reports "bridge not running."
- `reaper_scripts/jubal_bridge.lua` — lean M0 bridge (loop + heartbeat + get_connection_status
  + echo; command extracted by pattern-match, no JSON decoder yet).
- docs/architecture + roadmap, README, CLAUDE.md, identity.

**✅ M0 DONE — live-verified 2026-06-29 (headlessly, no GUI).** Drove REAPER from the shell
via a temp `__startup.lua` auto-loading the bridge; `jubal ping` returned
`{"engine":"jubal-chip","reaper":"7.76/x64","version":"M0","success":true}` — the reaper
version from `reaper.GetAppVersion()` in the live DAW. Cleaned up (REAPER killed, startup
file removed, machine left as found). The Lua bridge works on the real path. **The headless
harness (launch→drive→verify→kill) is now the dev loop** — we can build + test M1+ without
Michael present; his ear is still the only judge of *taste*.

**Decisions made:** Go (evidence: the protocol is 155 lines of file-IO, mastering needs no
Python, Python only at M3 for music21/librosa). Apache-2.0. Lean tool surface, not 150.

## Next
- **M0 live** with Michael (he runs REAPER + the Lua bridge; we round-trip).
- Wiring jubal as an MCP in Claude Code = a standing capability + a restart → Michael's
  call, not yet done.
- M1 construct (real JSON decoder in Lua; set_project/add_track/write_midi/render;
  in-key oracle).
- Theory-knowledge track: digest music-theory sources — Michael to seed favorites, else
  start from canonical openly-licensed refs.
