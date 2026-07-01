// Command jubal is the jubal-chip CLI.
//   M0: prove the engine can reach REAPER.
//   M1: compose an in-key melody and render it to WAV.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/cpuchip/jubal-chip/internal/bridge"
	"github.com/cpuchip/jubal-chip/internal/midi"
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

// majorTriad returns the three pitch classes of a major triad on root (root, +M3, +P5).
// From docs/theory/fundamentals.md: major triad = {0,4,7} semitones.
func majorTriad(rootPitch int) []int { return []int{rootPitch, rootPitch + 4, rootPitch + 7} }

// harmonizeOdeToJoy returns the melody plus a block-chord accompaniment (one
// diatonic triad per beat, an octave below, softer) — a simple, in-key I-IV-V
// harmonization of Ode to Joy in C major. The harmonic plan is the "taste"
// (the composer's call); the engine writes and renders it.
func harmonizeOdeToJoy() []note {
	all := odeToJoy()
	// chord root per beat (pitch class): C C F C G F C G C C G C C G C = I I IV I V IV I V I I V I I V I
	roots := []int{0, 0, 5, 0, 7, 5, 0, 7, 0, 0, 7, 0, 0, 7, 0}
	for beat, pc := range roots {
		for _, p := range majorTriad(48 + pc) { // octave 3 (C3 = MIDI 48)
			all = append(all, note{pitch: p, vel: 60, beat: float64(beat), len: 1})
		}
	}
	return all
}

// chordEvent is one harmonic span: a voiced triad + a bass root over [beat, beat+len).
type chordEvent struct {
	beat, len float64
	bass      int   // bass note (MIDI)
	voicing   []int // the triad voiced for smooth motion (MIDI)
}

// Voice-led I and V in C major (low register, under the melody). Chosen so the
// inner voices move minimally between them (common tone G; C→B, E→D) — the
// difference between "stacked" and "written" harmony. (docs/theory/fundamentals.md.)
var (
	chordI = []int{48, 52, 55} // C3 E3 G3   (I)
	chordV = []int{47, 50, 55} // B2 D3 G3   (V) — G held, C→B, E→D
	bassC  = 36                // C2
	bassG  = 43                // G2
)

// arrangeOdeToJoy is the full 8-bar theme with its real rhythm, a voice-led I-V
// harmonization, and a bass line. The melody and the harmonic plan are the
// composer's calls; the engine renders them in key.
func arrangeOdeToJoy() []note {
	const mvel, cvel, bvel = 100, 52, 64
	E, F, G, D, C := 64, 65, 67, 62, 60
	// melody: pitch, beat, length (beats). Bars 4 & 8 carry the dotted rhythm.
	mel := [][3]float64{
		{float64(E), 0, 1}, {float64(E), 1, 1}, {float64(F), 2, 1}, {float64(G), 3, 1},
		{float64(G), 4, 1}, {float64(F), 5, 1}, {float64(E), 6, 1}, {float64(D), 7, 1},
		{float64(C), 8, 1}, {float64(C), 9, 1}, {float64(D), 10, 1}, {float64(E), 11, 1},
		{float64(E), 12, 1.5}, {float64(D), 13.5, 0.5}, {float64(D), 14, 2},
		{float64(E), 16, 1}, {float64(E), 17, 1}, {float64(F), 18, 1}, {float64(G), 19, 1},
		{float64(G), 20, 1}, {float64(F), 21, 1}, {float64(E), 22, 1}, {float64(D), 23, 1},
		{float64(C), 24, 1}, {float64(C), 25, 1}, {float64(D), 26, 1}, {float64(E), 27, 1},
		{float64(D), 28, 1.5}, {float64(C), 29.5, 0.5}, {float64(C), 30, 2},
	}
	var out []note
	for _, m := range mel {
		out = append(out, note{pitch: int(m[0]), vel: mvel, beat: m[1], len: m[2]})
	}
	// harmony per bar; cadence bars (4, 8) move V→I
	chords := []chordEvent{
		{0, 4, bassC, chordI}, {4, 4, bassG, chordV}, {8, 4, bassC, chordI},
		{12, 2, bassG, chordV}, {14, 2, bassC, chordI},
		{16, 4, bassC, chordI}, {20, 4, bassG, chordV}, {24, 4, bassC, chordI},
		{28, 2, bassG, chordV}, {30, 2, bassC, chordI},
	}
	for _, ch := range chords {
		out = append(out, note{pitch: ch.bass, vel: bvel, beat: ch.beat, len: ch.len})
		for _, p := range ch.voicing {
			out = append(out, note{pitch: p, vel: cvel, beat: ch.beat, len: ch.len})
		}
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

	case "harmonize":
		// jubal harmonize <out_dir> — melody + I-IV-V block-chord accompaniment.
		outDir := "."
		if len(os.Args) >= 3 {
			outDir = strings.ReplaceAll(os.Args[2], "\\", "/")
		}
		notes := harmonizeOdeToJoy()
		if bad := inKey(notes, cMajor()); len(bad) > 0 {
			fmt.Fprintf(os.Stderr, "jubal: oracle FAIL — out-of-key pitches: %v\n", bad)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "jubal: oracle OK — all %d notes (melody + chords) in key (C major)\n", len(notes))
		c := bridge.New()
		out, err := c.Execute("compose_demo", map[string]any{
			"bpm":     "120",
			"out_dir": outDir,
			"name":    "jubal_ode_harmonized",
			"notes":   notesCSV(notes),
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "jubal: %v\n", err)
			os.Exit(1)
		}
		printJSON(out)
		fmt.Fprintln(os.Stderr, "jubal: harmonized compose+render dispatched.")

	case "arrange":
		// jubal arrange <out_dir> — full 8-bar theme, real rhythm, voice-led I-V + bass.
		outDir := "."
		if len(os.Args) >= 3 {
			outDir = strings.ReplaceAll(os.Args[2], "\\", "/")
		}
		notes := arrangeOdeToJoy()
		if bad := inKey(notes, cMajor()); len(bad) > 0 {
			fmt.Fprintf(os.Stderr, "jubal: oracle FAIL — out-of-key pitches: %v\n", bad)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "jubal: oracle OK — all %d notes (melody + voiced chords + bass) in key (C major)\n", len(notes))
		c := bridge.New()
		out, err := c.Execute("compose_demo", map[string]any{
			"bpm":     "114",
			"out_dir": outDir,
			"name":    "jubal_ode_arranged",
			"notes":   notesCSV(notes),
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "jubal: %v\n", err)
			os.Exit(1)
		}
		printJSON(out)
		fmt.Fprintln(os.Stderr, "jubal: arranged compose+render dispatched.")

	case "chiptune":
		// jubal chiptune <out_dir> — write the arrangement to MIDI, then (if
		// JUBAL_FAMISTUDIO points at FamiStudio.exe) render NES chiptune WAV + NSF.
		outDir := "."
		if len(os.Args) >= 3 {
			outDir = os.Args[2]
		}
		notes := arrangeOdeToJoy()
		if bad := inKey(notes, cMajor()); len(bad) > 0 {
			fmt.Fprintf(os.Stderr, "jubal: oracle FAIL — out-of-key pitches: %v\n", bad)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "jubal: oracle OK — all %d notes in key (C major)\n", len(notes))
		mn := make([]midi.Note, 0, len(notes))
		for _, n := range notes {
			mn = append(mn, midi.Note{Pitch: n.pitch, Vel: n.vel, Beat: n.beat, Len: n.len})
		}
		midiPath := filepath.Join(outDir, "jubal_ode.mid")
		if err := midi.WriteFile(midiPath, 114, mn); err != nil {
			fmt.Fprintf(os.Stderr, "jubal: midi write: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "jubal: wrote MIDI %s (%d notes)\n", midiPath, len(mn))
		fs := os.Getenv("JUBAL_FAMISTUDIO")
		if fs == "" {
			fmt.Fprintln(os.Stderr, "jubal: set JUBAL_FAMISTUDIO=<path to FamiStudio.exe> to render chiptune, e.g.:")
			fmt.Fprintf(os.Stderr, "  FamiStudio.exe %q wav-export %q\n", midiPath, filepath.Join(outDir, "jubal_chiptune.wav"))
			return
		}
		for _, job := range [][2]string{{"wav-export", "jubal_chiptune.wav"}, {"nsf-export", "jubal_chiptune.nsf"}} {
			outPath := filepath.Join(outDir, job[1])
			cmd := exec.Command(fs, midiPath, job[0], outPath)
			if out, err := cmd.CombinedOutput(); err != nil {
				fmt.Fprintf(os.Stderr, "jubal: FamiStudio %s failed: %v\n%s\n", job[0], err, out)
			} else {
				fmt.Fprintf(os.Stderr, "jubal: FamiStudio %s -> %s\n", job[0], outPath)
			}
		}
		fmt.Fprintln(os.Stderr, "jubal: chiptune render dispatched.")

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
  jubal demo <out_dir>       compose an in-key melody + render it to WAV (M1)
  jubal harmonize <out_dir>  melody + I-IV-V block-chord accompaniment + render
  jubal arrange <out_dir>    full 8-bar theme, real rhythm, voice-led chords + bass
  jubal chiptune <out_dir>   write MIDI + render NES chiptune WAV/NSF via FamiStudio
                             (set JUBAL_FAMISTUDIO=<FamiStudio.exe>)

Setup: in REAPER, Actions → Show action list → Load ReaScript →
reaper_scripts/jubal_bridge.lua → Run. Then: jubal ping / jubal demo .`)
}
