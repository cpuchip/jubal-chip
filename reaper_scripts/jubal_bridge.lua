-- jubal-chip — REAPER bridge (M0, lean)
--
-- The in-REAPER half of jubal-chip. Polls <dir>/command.json, dispatches, writes
-- <dir>/response.json, and keeps <dir>/server.lock heartbeating so the Go client
-- can tell we're alive. dir = $JUBAL_BRIDGE_DIR or <temp>/reaper_mcp (must match
-- the Go client's bridge.New()).
--
-- M0 scope is deliberately small: command names are extracted by pattern-match
-- (no JSON params are needed for get_connection_status / echo), so there is no
-- hand-rolled JSON *decoder* to get wrong yet. Responses are built as controlled
-- strings. A real JSON decoder arrives at M1, when params (MIDI notes, etc.)
-- actually matter. Loop/heartbeat/atomic-write structure adapted from
-- xDarkzx/Reaper-MCP (Apache-2.0).
--
-- Install: Actions > Show action list > Load ReaScript > select this file > Run.

local sep = package.config:sub(1, 1)
local ipc_dir = os.getenv("JUBAL_BRIDGE_DIR")
if not ipc_dir or ipc_dir == "" then
  local tmp = (sep == "\\") and os.getenv("TEMP")
              or (os.getenv("TMPDIR") or "/tmp")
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

-- minimal JSON string escaping for response values
local function esc(s)
  return (tostring(s):gsub('[%z\1-\31\\"]', function(c)
    local m = { ['"'] = '\\"', ['\\'] = '\\\\', ['\n'] = '\\n', ['\r'] = '\\r', ['\t'] = '\\t' }
    return m[c] or string.format('\\u%04x', string.byte(c))
  end))
end

local function write_response(body)
  local f = io.open(response_tmp, "w")
  if not f then return end
  f:write(body); f:close()
  os.rename(response_tmp, response_file)
end

-- M0 command dispatch. Returns a JSON response string.
local function dispatch(cmd)
  if cmd == "get_connection_status" then
    seq = seq + 1
    return string.format(
      '{"success":true,"engine":"jubal-chip","version":"M0","seq":%d,"reaper":"%s"}',
      seq, esc(reaper.GetAppVersion and reaper.GetAppVersion() or "unknown"))
  elseif cmd == "echo" then
    return '{"success":true,"echo":true}'
  else
    return string.format('{"success":false,"error":"unknown command: %s"}', esc(cmd))
  end
end

write_lock()
reaper.ShowConsoleMsg("jubal-chip bridge: listening in " .. ipc_dir .. "\n")

local function loop()
  if os.time() - last_beat >= HEARTBEAT then write_lock() end

  local f = io.open(command_file, "r")
  if f then
    local raw = f:read("*a"); f:close()
    os.remove(command_file)
    -- M0: extract the command name; params are not needed yet.
    local cmd = raw:match('"command"%s*:%s*"([^"]*)"')
    if cmd then
      local ok, body = pcall(dispatch, cmd)
      if not ok then
        body = string.format('{"success":false,"error":"lua error: %s"}', esc(body))
      end
      write_response(body)
    end
  end

  reaper.defer(loop)
end

reaper.defer(loop)
reaper.atexit(function() os.remove(lock_file) end)
