# jubal-chip — active board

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
