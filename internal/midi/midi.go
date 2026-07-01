// Package midi writes a minimal Standard MIDI File (type 0) from jubal's note
// data. It's the interchange format for jubal's non-REAPER backends: jubal
// composes note data, writes a .mid, and a tool (FamiStudio for NES chiptune,
// or anything MIDI-importing) renders it. Beats are quarter notes.
package midi

import (
	"bufio"
	"encoding/binary"
	"os"
	"sort"
)

// Note is a beat-timed MIDI note (Beat/Len in quarter notes).
type Note struct {
	Pitch, Vel int
	Beat, Len  float64
}

const ticksPerQuarter = 480

type event struct {
	tick int
	data []byte
}

// vlq encodes n as a MIDI variable-length quantity.
func vlq(n int) []byte {
	buf := []byte{byte(n & 0x7f)}
	for n >>= 7; n > 0; n >>= 7 {
		buf = append([]byte{byte(n&0x7f) | 0x80}, buf...)
	}
	return buf
}

// WriteFile writes notes to path as a type-0 SMF at the given tempo (BPM).
func WriteFile(path string, bpm float64, notes []Note) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	if err := Write(w, bpm, notes); err != nil {
		return err
	}
	return w.Flush()
}

// Write emits a type-0 SMF to w.
func Write(w interface {
	Write([]byte) (int, error)
}, bpm float64, notes []Note) error {
	var evs []event
	for _, n := range notes {
		on := int(n.Beat * ticksPerQuarter)
		off := int((n.Beat + n.Len) * ticksPerQuarter)
		evs = append(evs, event{on, []byte{0x90, byte(n.Pitch & 0x7f), byte(n.Vel & 0x7f)}})
		evs = append(evs, event{off, []byte{0x80, byte(n.Pitch & 0x7f), 0}})
	}
	// at equal ticks, note-off (0x80) before note-on (0x90)
	sort.SliceStable(evs, func(i, j int) bool {
		if evs[i].tick != evs[j].tick {
			return evs[i].tick < evs[j].tick
		}
		return evs[i].data[0] < evs[j].data[0]
	})

	usPerQ := int(60000000.0 / bpm)
	var track []byte
	track = append(track, vlq(0)...)
	track = append(track, 0xFF, 0x51, 0x03, byte(usPerQ>>16), byte(usPerQ>>8), byte(usPerQ)) // tempo
	last := 0
	for _, e := range evs {
		track = append(track, vlq(e.tick-last)...)
		track = append(track, e.data...)
		last = e.tick
	}
	track = append(track, vlq(0)...)
	track = append(track, 0xFF, 0x2F, 0x00) // end of track

	be := func(v any) { _ = binary.Write(w, binary.BigEndian, v) }
	if _, err := w.Write([]byte("MThd")); err != nil {
		return err
	}
	be(uint32(6))
	be(uint16(0)) // format 0
	be(uint16(1)) // 1 track
	be(uint16(ticksPerQuarter))
	if _, err := w.Write([]byte("MTrk")); err != nil {
		return err
	}
	be(uint32(len(track)))
	_, err := w.Write(track)
	return err
}
