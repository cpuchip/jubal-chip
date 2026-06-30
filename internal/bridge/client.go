// Package bridge speaks the file-JSON IPC protocol to the Lua bridge running
// inside REAPER. It is the Go equivalent of the ~155-line reaper_client.py the
// REAPER-MCP ecosystem uses, reimplemented stdlib-only.
//
// Protocol (compatible with xDarkzx/Reaper-MCP's bridge, so the Go client can be
// validated against that proven Lua server before our own lean bridge is trusted):
//
//	dir/command.json   client → bridge   {"command": "...", "params": {...}}
//	dir/response.json   bridge → client   {"success": bool, "error": "...", ...}
//	dir/server.lock     heartbeat         bridge rewrites mtime every ~10s
//
// Writes are atomic (write .tmp, rename over the real file). The default IPC dir
// is <tempdir>/reaper_mcp (matching the Lua side); override with JUBAL_BRIDGE_DIR.
package bridge

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// heartbeatStale is how long the lock file may go unmodified before the bridge
// is presumed dead (matches the reference client's 60s).
const heartbeatStale = 60 * time.Second

// Client talks to one REAPER bridge over a shared IPC directory.
type Client struct {
	dir          string
	PollInterval time.Duration
	Timeout      time.Duration
}

// New returns a Client pointed at JUBAL_BRIDGE_DIR, or <tempdir>/reaper_mcp.
func New() *Client {
	dir := os.Getenv("JUBAL_BRIDGE_DIR")
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "reaper_mcp")
	}
	return &Client{dir: dir, PollInterval: 50 * time.Millisecond, Timeout: 30 * time.Second}
}

// Dir is the IPC directory in use (exposed for diagnostics).
func (c *Client) Dir() string { return c.dir }

func (c *Client) path(name string) string { return filepath.Join(c.dir, name) }

// alive reports whether the bridge's heartbeat lock file is present and fresh.
func (c *Client) alive() error {
	info, err := os.Stat(c.path("server.lock"))
	if err != nil {
		return fmt.Errorf("REAPER bridge not running (no server.lock in %s): "+
			"in REAPER, Actions → Load ReaScript → jubal_bridge.lua → Run", c.dir)
	}
	if time.Since(info.ModTime()) > heartbeatStale {
		return fmt.Errorf("REAPER bridge appears stale (no heartbeat for %s) — re-run the Lua script",
			time.Since(info.ModTime()).Round(time.Second))
	}
	return nil
}

// writeAtomic writes data to name via a .tmp + rename so the reader never sees a
// half-written file.
func (c *Client) writeAtomic(name string, data []byte) error {
	tmp := c.path(name + ".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.path(name))
}

// Execute sends one command and waits for the bridge's response. It returns the
// decoded response map; a response with "success": false becomes an error.
func (c *Client) Execute(command string, params map[string]any) (map[string]any, error) {
	if err := c.alive(); err != nil {
		return nil, err
	}
	if params == nil {
		params = map[string]any{}
	}
	// Clear any stale response before sending.
	_ = os.Remove(c.path("response.json"))

	msg, err := json.Marshal(map[string]any{"command": command, "params": params})
	if err != nil {
		return nil, err
	}
	if err := c.writeAtomic("command.json", msg); err != nil {
		return nil, err
	}

	deadline := time.Now().Add(c.Timeout)
	var lastFailMtime time.Time
	parseFailures := 0
	for time.Now().Before(deadline) {
		info, statErr := os.Stat(c.path("response.json"))
		if statErr == nil {
			// Don't re-fail on the same bytes: only re-parse once the file changes.
			if !lastFailMtime.IsZero() && !info.ModTime().After(lastFailMtime) {
				time.Sleep(c.PollInterval)
				continue
			}
			raw, readErr := os.ReadFile(c.path("response.json"))
			if readErr == nil && len(raw) > 0 {
				var out map[string]any
				if jsonErr := json.Unmarshal(raw, &out); jsonErr == nil {
					_ = os.Remove(c.path("response.json"))
					if ok, _ := out["success"].(bool); !ok {
						emsg, _ := out["error"].(string)
						if emsg == "" {
							emsg = "command failed"
						}
						return out, fmt.Errorf("%s: %s", command, emsg)
					}
					return out, nil
				}
				parseFailures++
				lastFailMtime = info.ModTime()
				if parseFailures >= 3 {
					return nil, fmt.Errorf("malformed response from REAPER after %d attempts (check the REAPER console for Lua errors)", parseFailures)
				}
			}
		}
		time.Sleep(c.PollInterval)
	}
	if err := c.alive(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("command %q timed out after %s", command, c.Timeout)
}

// Ping round-trips get_connection_status — the M0 proof that here can reach REAPER.
func (c *Client) Ping() (map[string]any, error) {
	return c.Execute("get_connection_status", nil)
}
