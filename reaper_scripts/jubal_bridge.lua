-- jubal-chip — REAPER bridge (M0 + M1)
--
-- The in-REAPER half of jubal-chip. Polls <dir>/command.json, dispatches, writes
-- <dir>/response.json, heartbeats <dir>/server.lock. dir = $JUBAL_BRIDGE_DIR or
-- <temp>/reaper_mcp (must match the Go client's bridge.New()).
--
-- Params are passed as STRING values (extracted by pattern-match) — robust, no
-- hand-rolled JSON decoder. The notes array is a compact CSV: pitch:beat:len:vel.
-- A real JSON decoder arrives only if/when params genuinely need nesting.
-- REAPER API recipe (track/FX/MIDI/render) learned from xDarkzx/Reaper-MCP
-- (Apache-2.0) + the RENDER_FORMAT="evaw" WAV-default trick (REAPER SDK docs).
--
-- Install: Actions > Show action list > Load ReaScript > select this file > Run.

local sep = package.config:sub(1, 1)
local ipc_dir = os.getenv("JUBAL_BRIDGE_DIR")
if not ipc_dir or ipc_dir == "" then
  local tmp = (sep == "\\") and os.getenv("TEMP") or (os.getenv("TMPDIR") or "/tmp")
  if tmp:sub(-1) == sep then tmp = tmp:sub(1, -2) end
  ipc_dir = tmp .. sep .. "reaper_mcp"
end
if reaper.RecursiveCreateDirectory then reaper.RecursiveCreateDirectory(ipc_dir, 0) end

local command_file  = ipc_dir .. sep .. "command.json"
local response_file = ipc_dir .. sep .. "response.json"
local response_tmp  = ipc_dir .. sep .. "response.tmp"
local lock_file     = ipc_dir .. sep .. "server.lock"

local HEARTBEAT = 10
local last_beat = 0
local seq = 0

local function write_lock()
  local f = io.open(lock_file, "w")
  if f then f:write(tostring(os.time())); f:close() end
  last_beat = os.time()
end

local function esc(s)
  return (tostring(s):gsub('[%z\1-\31\\"]', function(c)
    local m = { ['"'] = '\\"', ['\\'] = '\\\\', ['\n'] = '\\n', ['\r'] = '\\r', ['\t'] = '\\t' }
    return m[c] or string.format('\\u%04x', string.byte(c))
  end))
end

local function write_response(body)
  local f = io.open(response_tmp, "w"); if not f then return end
  f:write(body); f:close()
  os.rename(response_tmp, response_file)
end

-- pull a string param out of the raw command JSON
local function param(raw, key)
  return raw:match('"' .. key .. '"%s*:%s*"([^"]*)"')
end

-- ============================================================
-- M1: compose a melody on a ReaSynth track and render to WAV
--   params: bpm, out_dir (forward-slash path), name, notes ("pitch:beat:len:vel,...")
-- ============================================================
local function compose_demo(raw)
  local bpm = tonumber(param(raw, "bpm")) or 120
  local out_dir = param(raw, "out_dir") or ""
  local name = param(raw, "name") or "jubal_first_light"
  local notes_csv = param(raw, "notes") or ""
  if out_dir == "" then return '{"success":false,"error":"missing out_dir"}' end

  -- parse notes CSV
  local notes = {}
  local maxend = 0
  for tok in notes_csv:gmatch("[^,]+") do
    local p, b, l, v = tok:match("([%-%d%.]+):([%-%d%.]+):([%-%d%.]+):([%-%d%.]+)")
    if p then
      local n = { pitch = math.floor(tonumber(p)), beat = tonumber(b), len = tonumber(l), vel = math.floor(tonumber(v)) }
      notes[#notes + 1] = n
      if n.beat + n.len > maxend then maxend = n.beat + n.len end
    end
  end
  if #notes == 0 then return '{"success":false,"error":"no parsable notes"}' end

  reaper.Undo_BeginBlock()
  reaper.SetCurrentBPM(0, bpm, false)

  -- instrument track (ReaSynth = stock synth, always present)
  local idx = reaper.CountTracks(0)
  reaper.InsertTrackAtIndex(idx, true)
  local tr = reaper.GetTrack(0, idx)
  reaper.GetSetMediaTrackInfo_String(tr, "P_NAME", "jubal", true)
  local fx = reaper.TrackFX_AddByName(tr, "ReaSynth", false, -1)

  -- MIDI item spanning the melody + 1s tail
  local spb = 60.0 / bpm
  local item_len = maxend * spb + 1.0
  local item = reaper.CreateNewMIDIItemInProj(tr, 0, item_len, false)
  local take = reaper.GetActiveTake(item)
  for _, n in ipairs(notes) do
    local sppq = reaper.MIDI_GetPPQPosFromProjQN(take, n.beat)
    local eppq = reaper.MIDI_GetPPQPosFromProjQN(take, n.beat + n.len)
    reaper.MIDI_InsertNote(take, false, false, sppq, eppq, 0, n.pitch, n.vel, true)
  end
  reaper.MIDI_Sort(take)
  reaper.UpdateArrange()

  -- render settings → WAV, entire project, master mix
  reaper.GetSetProjectInfo(0, "RENDER_SETTINGS", 0, true)
  reaper.GetSetProjectInfo(0, "RENDER_BOUNDS", 1, true)
  reaper.GetSetProjectInfo(0, "RENDER_SRATE", 44100, true)
  reaper.GetSetProjectInfo(0, "RENDER_CHANNELS", 2, true)
  reaper.GetSetProjectInfo_String(0, "RENDER_FILE", out_dir, true)   -- directory
  reaper.GetSetProjectInfo_String(0, "RENDER_PATTERN", name, true)   -- filename (no ext)
  reaper.GetSetProjectInfo_String(0, "RENDER_FORMAT", "evaw", true)  -- WAV defaults
  reaper.Undo_EndBlock("jubal compose_demo", -1)

  reaper.Main_OnCommand(42230, 0) -- Render, most-recent settings, auto-close dialog

  return string.format(
    '{"success":true,"out_dir":"%s","name":"%s","fx_added":%s,"note_count":%d,"bpm":%d,"length_sec":%.2f}',
    esc(out_dir), esc(name), tostring(fx >= 0), #notes, math.floor(bpm), item_len)
end

local function dispatch(cmd, raw)
  if cmd == "get_connection_status" then
    seq = seq + 1
    return string.format('{"success":true,"engine":"jubal-chip","version":"M1","seq":%d,"reaper":"%s"}',
      seq, esc(reaper.GetAppVersion and reaper.GetAppVersion() or "unknown"))
  elseif cmd == "compose_demo" then
    return compose_demo(raw)
  elseif cmd == "echo" then
    return '{"success":true,"echo":true}'
  else
    return string.format('{"success":false,"error":"unknown command: %s"}', esc(cmd))
  end
end

write_lock()
reaper.ShowConsoleMsg("jubal-chip bridge (M1): listening in " .. ipc_dir .. "\n")

local function loop()
  if os.time() - last_beat >= HEARTBEAT then write_lock() end
  local f = io.open(command_file, "r")
  if f then
    local raw = f:read("*a"); f:close()
    os.remove(command_file)
    local cmd = raw:match('"command"%s*:%s*"([^"]*)"')
    if cmd then
      local ok, body = pcall(dispatch, cmd, raw)
      if not ok then body = string.format('{"success":false,"error":"lua error: %s"}', esc(body)) end
      write_response(body)
    end
  end
  reaper.defer(loop)
end

reaper.defer(loop)
reaper.atexit(function() os.remove(lock_file) end)
