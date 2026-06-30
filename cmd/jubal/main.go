// Command jubal is the jubal-chip CLI.
//   M0: prove the engine can reach REAPER.
//   M1: compose an in-key melody and render it to WAV.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/cpuchip/jubal-chip/internal/bridge"
)

// note is a beat-timed MIDI note (beats = quarter notes in 4/4).
type note struct {
	pitch, vel int
	beat, len  float64
}

// Ode to Joy, opening phrase — public domain (Beethoven), C major, resolves to tonic.
func odeToJoy() []note {
	pitches := []int{64, 64, 65, 67, 67, 65, 64, 62, 60, 60, 62, 64, 64, 62, 60}
	out := make([]note, len(pitches))
	for i, p := range pitches {
		out[i] = note{pitch: p, vel: 96, beat: float64(i), len: 1}
	}
	return out
}

// inKey is the oracle floor: every pitch must belong to the declared scale.
// C major pitch-classes {0,2,4,5,7,9,11}. Returns the offending pitches.
func inKey(notes []note, scale map[int]bool) []int {
	var bad []int
	for _, n := range notes {
		if !scale[((n.pitch%12)+12)%12] {
			bad = append(bad, n.pitch)
		}
	}
	return bad
}

func cMajor() map[int]bool {
	s := map[int]bool{}
	for _, pc := range []int{0, 2, 4, 5, 7, 9, 11} {
		s[pc] = true
	}
	return s
}

func notesCSV(notes []note) string {
	parts := make([]string, len(notes))
	for i, n := range notes {
		parts[i] = fmt.Sprintf("%d:%g:%g:%d", n.pitch, n.beat, n.len, n.vel)
	}
	return strings.Join(parts, ",")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "ping":
		c := bridge.New()
		fmt.Fprintf(os.Stderr, "jubal: bridge dir %s\n", c.Dir())
		out, err := c.Ping()
		if err != nil {
			fmt.Fprintf(os.Stderr, "jubal: %v\n", err)
			os.Exit(1)
		}
		printJSON(out)
		fmt.Fprintln(os.Stderr, "jubal: M0 round-trip OK — here can reach REAPER.")

	case "demo":
		// jubal demo <out_dir>  — out_dir uses forward slashes (REAPER-friendly).
		outDir := "."
		if len(os.Args) >= 3 {
			outDir = strings.ReplaceAll(os.Args[2], "\\", "/")
		}
		notes := odeToJoy()
		// ORACLE FLOOR: refuse to render out-of-key MIDI.
		if bad := inKey(notes, cMajor()); len(bad) > 0 {
			fmt.Fprintf(os.Stderr, "jubal: oracle FAIL — out-of-key pitches in C major: %v\n", bad)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "jubal: oracle OK — all %d notes in key (C major)\n", len(notes))
		c := bridge.New()
		out, err := c.Execute("compose_demo", map[string]any{
			"bpm":     "120",
			"out_dir": outDir,
			"name":    "jubal_first_light",
			"notes":   notesCSV(notes),
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "jubal: %v\n", err)
			os.Exit(1)
		}
		printJSON(out)
		fmt.Fprintln(os.Stderr, "jubal: M1 compose+render dispatched — check out_dir for the WAV.")

	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "jubal: unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func usage() {
	fmt.Fprintln(os.Stderr, `jubal — music intelligence engine

usage:
  jubal ping              round-trip get_connection_status through the bridge (M0)
  jubal demo <out_dir>    compose an in-key melody + render it to WAV (M1)

Setup: in REAPER, Actions → Show action list → Load ReaScript →
reaper_scripts/jubal_bridge.lua → Run. Then: jubal ping / jubal demo .`)
}
