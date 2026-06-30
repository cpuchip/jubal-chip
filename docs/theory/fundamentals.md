# Theory — Fundamentals (jubal's floor)

The algorithmic core jubal needs to **stay in key and reason about harmony** — pitch,
scales, intervals, chords, diatonic function — as semitone facts the engine can use
directly. This is the first stone of the theory-knowledge layer (`docs/architecture.md`),
which eventually becomes a knowledge pool in the substrate.

> **Source & license.** Digested from **Open Music Theory** (openmusictheory.github.io),
> by Kris Shaffer, Bryn Hughes, and Brian Moseley (eds. Shaffer & Wharton), © 2022 Hybrid
> Pedagogy Publishing, licensed **CC BY-SA 4.0**. The musical relationships below (a major
> scale is W-W-H-W-W-W-H, etc.) are uncopyrightable facts; this is jubal's own structured
> synthesis for engine use, with attribution as CC BY-SA asks. When this digest is
> redistributed, keep this attribution and the share-alike spirit.

All offsets are **semitones from the tonic/root** (pitch-class arithmetic, mod 12).

## Pitch

12 pitch classes per octave: `0=C 1=C♯/D♭ 2=D 3=D♯/E♭ 4=E 5=F 6=F♯/G♭ 7=G 8=G♯/A♭ 9=A
10=A♯/B♭ 11=B`. MIDI: pitch-class = `note % 12`; octave = `note/12 − 1` (MIDI 60 = C4).
Enharmonics (C♯=D♭) share a pitch class but differ in spelling/function.

## Scales (semitone-offset sets from the tonic)

| Scale | Step pattern (W=2, H=1) | Offsets from tonic |
|---|---|---|
| **Major** (Ionian) | W-W-H-W-W-W-H | `{0,2,4,5,7,9,11}` |
| **Natural minor** (Aeolian) | W-H-W-W-H-W-W | `{0,2,3,5,7,8,10}` |
| **Harmonic minor** | natural, raised 7̂ | `{0,2,3,5,7,8,11}` |
| **Melodic minor** (asc.) | raised 6̂ & 7̂ | `{0,2,3,5,7,9,11}` (desc. = natural) |

**Modes** (rotations of the major scale): Ionian `{0,2,4,5,7,9,11}` · Dorian
`{0,2,3,5,7,9,10}` · Phrygian `{0,1,3,5,7,8,10}` · Lydian `{0,2,4,6,7,9,11}` · Mixolydian
`{0,2,4,5,7,9,10}` · Aeolian `{0,2,3,5,7,8,10}` · Locrian `{0,1,3,5,6,8,10}`.

**Scale degrees** (1–7): tonic, supertonic, mediant, subdominant, dominant, submediant,
and **leading tone** (a half-step below the tonic, as in major / harmonic minor) or
**subtonic** (a whole-step below, as in natural minor).

## Key signatures (circle of fifths)

Each step clockwise adds a sharp (order **F♯ C♯ G♯ D♯ A♯ E♯ B♯**); counter-clockwise adds a
flat (reverse: **B♭ E♭ A♭ D♭ G♭ C♭ F♭**). Majors clockwise from C: C G D A E B F♯… ;
relative minor sits a minor third below its major and shares the signature (C major / A
minor). Algorithmically a key is just `(tonic pitch-class, scale)` — the in-key oracle
needs nothing more.

## Intervals (semitones)

| | m2 | M2 | m3 | M3 | P4 | TT | P5 | m6 | M6 | m7 | M7 | P8 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| semitones | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 |

Sizes **unison/4th/5th/octave** take **perfect** quality; **2nd/3rd/6th/7th** take
**major/minor** (never both perfect and major-minor). Augmented = +1 semitone over
perfect/major; diminished = −1 under perfect/minor. The **tritone** (6) is A4 ≡ d5.

## Triads & seventh chords (semitone stack from root)

| Triad | offsets | | Seventh | offsets |
|---|---|---|---|---|
| Major | `{0,4,7}` | | Major 7 (maj7) | `{0,4,7,11}` |
| Minor | `{0,3,7}` | | Dominant 7 (7) | `{0,4,7,10}` |
| Diminished | `{0,3,6}` | | Minor 7 (m7) | `{0,3,7,10}` |
| Augmented | `{0,4,8}` | | Half-dim 7 (ø7) | `{0,3,6,10}` |
| | | | Fully dim 7 (°7) | `{0,3,6,9}` |

## Diatonic harmony (the chords a key gives you)

**Major key:** `I  ii  iii  IV  V  vi  vii°` (qualities: maj min min maj maj min dim).
**Minor key (natural):** `i  ii°  III  iv  v  VI  VII`; with the harmonic-minor raised 7̂
the dominant becomes major **V** and the leading-tone triad **vii°** — which is why minor
keys borrow that raised 7̂ for cadences.

**Function** groups them: **Tonic** (I, vi) → **Pre-dominant** (ii, IV) → **Dominant**
(V, vii°) → resolve to Tonic. This T–PD–D–T arc is the spine of functional harmony and the
vocabulary jubal needs to *explain* and *recommend* (M3).

## How jubal uses this

- **In-key oracle (M1+):** generalize beyond the hardcoded C-major check — a key is
  `(tonic_pc, scale_offsets)`; a note is in key iff `(pitch − tonic) mod 12 ∈ offsets`.
- **Write-in-key (M1):** constrain generated pitches to the scale set; chord tones come from
  the triad/seventh stacks transposed to the chord root.
- **Analyze/explain (M3):** key detection, chordify, and roman-numeral function all build on
  these tables; this is the scaffolding the frontier said the model needs so it doesn't drift
  out of key.

*Next digests: cadences & voice-leading, then popular-music / jazz harmony (OMT has units on
both). Eventually this whole layer moves into a substrate knowledge pool both jubal and the
human pull from.*
