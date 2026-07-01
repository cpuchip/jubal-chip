# Chiptune backend — jubal → NES

Another "all things musical" surface: jubal composing **NES chiptune**. It's inherently
sovereign (an NES ROM / NSF in a local emulator runs forever, nobody can pull it) and a
natural fit for game music (First Orbit, deadweight). The shape mirrors the REAPER
backend exactly: **jubal composes note data; a real tool renders it.**

```
  jubal (Go)  ──compose──▶  note data ──oracle (in-key)──▶  MIDI (or tracker text)
                                                                │
                                                                ▼
                                              NES tracker CLI  (FamiStudio / FamiTracker)
                                                                │
                                                                ▼
                                                       NSF (plays on NES/emu) + WAV
```

## What works today (jubal's half — proven)

- **`internal/midi`** — a minimal Standard MIDI File (type-0) writer. Verified: valid
  `MThd`/`MTrk`, 480 ticks/quarter, correct tempo meta, correct note events. Unit-tested.
- **`jubal chiptune <out_dir>`** — composes the arrangement, runs the in-key oracle, and
  writes `jubal_ode.mid` (70 notes). If `JUBAL_FAMISTUDIO` points at `FamiStudio.exe`, it
  then invokes the CLI to export WAV + NSF.

So the **compose → interchange** half is done and sound. MIDI is the universal input; any
MIDI-importing tool can render it.

## The render half — real state (verify-on-the-real-path)

**FamiStudio 4.5.1** (portable at `external_context/famistudio/`) has a documented CLI
(`FamiStudio <input> <command> <output> [-opts]`) that exports WAV/NSF and *lists* MIDI as
an importable format. **But the headless CLI hung** on `FamiStudio.exe song.mid wav-export
out.wav` (90s, no output, no file) and on a bare help query. Diagnosis: FamiStudio's MIDI
import is **interactive** (a channel-mapping dialog), and the GUI-subsystem exe does not
drive headlessly in this environment. The `.fms → export` examples in the docs all start
from a *project*, not a MIDI — MIDI import looks GUI-bound. This is not a jubal bug; it's a
property of the tool's CLI.

**Next options (pick in a focused session, ideally with the GUI visible):**
1. **FamiStudio, GUI-assisted once.** Open FamiStudio, import `jubal_ode.mid` through the
   dialog, save a `.fms` template, then the CLI `FamiStudio template.fms wav-export …`
   *does* work headlessly. Or find the MIDI-import CLI options via the GUI's "expand help."
2. **FamiStudio Text format.** jubal generates FamiStudio's documented **text format**
   directly (channels/instruments explicit — no import dialog), then export via CLI. This
   is the most jubal-native path (we control the mapping) and likely sidesteps the hang.
3. **Dn-FamiTracker / FamiTracker.** Historically a more console-friendly `-export` CLI
   (NSF/WAV) from `.ftm` or FamiTracker-text. Worth a spike as the renderer if FamiStudio
   stays GUI-bound.

**Recommendation:** option 2 (jubal writes FamiStudio Text) is the cleanest long-term —
explicit NES-channel assignment (2 pulse + triangle + noise + DPCM), no interactive import,
fully headless. jubal already has the theory (channels, note data); the work is a text
emitter, the chiptune analog of the MIDI writer.

## Risa Tracker (Michael's hand-tracker, separate)

`external_context/risa-tracker/` — the free LSDJ-style NES tracker (v2.1.0, PAL+NTSC ROMs +
docs) Michael saw. It is an **interactive** ROM (compose by hand), not jubal-drivable. Play
it locally in the browser (`risa.laamaa.fi` → "Try in browser") or in **Mesen** (open the
`.nes`). This is *for Michael to noodle NES tunes*; the FamiStudio/FamiTracker path above is
*for jubal to compose them*.
