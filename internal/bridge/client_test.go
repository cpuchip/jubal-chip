package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeBridge stands in for the in-REAPER Lua loop: it keeps the heartbeat fresh
// and answers each command.json with respond(command, params). It is the
// deterministic oracle for the client — no REAPER needed.
func fakeBridge(t *testing.T, dir string, respond func(cmd string, params map[string]any) map[string]any) (stop func()) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(dir, "server.lock")
	os.WriteFile(lock, []byte("alive"), 0o644)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			default:
			}
			os.Chtimes(lock, time.Now(), time.Now()) // heartbeat
			cmdPath := filepath.Join(dir, "command.json")
			if raw, err := os.ReadFile(cmdPath); err == nil && len(raw) > 0 {
				os.Remove(cmdPath)
				var in struct {
					Command string         `json:"command"`
					Params  map[string]any `json:"params"`
				}
				_ = json.Unmarshal(raw, &in)
				out, _ := json.Marshal(respond(in.Command, in.Params))
				tmp := filepath.Join(dir, "response.json.tmp")
				os.WriteFile(tmp, out, 0o644)
				os.Rename(tmp, filepath.Join(dir, "response.json"))
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	return func() { close(done) }
}

func newTestClient(t *testing.T) (*Client, string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("JUBAL_BRIDGE_DIR", dir)
	c := New()
	c.PollInterval = 5 * time.Millisecond
	c.Timeout = 2 * time.Second
	return c, dir
}

func TestExecuteRoundTrip(t *testing.T) {
	c, dir := newTestClient(t)
	stop := fakeBridge(t, dir, func(cmd string, params map[string]any) map[string]any {
		return map[string]any{"success": true, "command": cmd, "got": params["x"]}
	})
	defer stop()

	out, err := c.Execute("echo", map[string]any{"x": "hi"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out["got"] != "hi" {
		t.Fatalf("round-trip lost the params: %v", out)
	}
}

func TestPing(t *testing.T) {
	c, dir := newTestClient(t)
	stop := fakeBridge(t, dir, func(cmd string, _ map[string]any) map[string]any {
		if cmd != "get_connection_status" {
			t.Errorf("Ping sent %q, want get_connection_status", cmd)
		}
		return map[string]any{"success": true, "version": "jubal-0"}
	})
	defer stop()

	out, err := c.Ping()
	if err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if out["version"] != "jubal-0" {
		t.Fatalf("unexpected ping result: %v", out)
	}
}

func TestNotRunning(t *testing.T) {
	c, _ := newTestClient(t) // no fakeBridge → no server.lock
	if _, err := c.Execute("echo", nil); err == nil {
		t.Fatal("expected an error when the bridge is not running")
	}
}

func TestFailureResponse(t *testing.T) {
	c, dir := newTestClient(t)
	stop := fakeBridge(t, dir, func(_ string, _ map[string]any) map[string]any {
		return map[string]any{"success": false, "error": "boom"}
	})
	defer stop()

	_, err := c.Execute("explode", nil)
	if err == nil || err.Error() == "" {
		t.Fatal("expected a failure error")
	}
}
