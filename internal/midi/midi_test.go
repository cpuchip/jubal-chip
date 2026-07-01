package midi

import (
	"bytes"
	"testing"
)

func TestWriteSMF(t *testing.T) {
	var b bytes.Buffer
	notes := []Note{{60, 96, 0, 1}, {64, 96, 1, 0.5}, {67, 96, 2, 2}}
	if err := Write(&b, 120, notes); err != nil {
		t.Fatal(err)
	}
	out := b.Bytes()
	if string(out[0:4]) != "MThd" {
		t.Fatalf("bad header chunk: %q", out[0:4])
	}
	if !bytes.Contains(out, []byte("MTrk")) {
		t.Fatal("no MTrk chunk")
	}
	// header (14) + track chunk header (8) + tempo (7ish) + 6 note events + eot
	if len(out) < 30 {
		t.Fatalf("SMF suspiciously short: %d bytes", len(out))
	}
}

func TestVLQ(t *testing.T) {
	cases := map[int]int{0: 1, 127: 1, 128: 2, 8192: 2, 0x0FFFFF: 3}
	for n, wantLen := range cases {
		if got := len(vlq(n)); got != wantLen {
			t.Errorf("vlq(%d) length = %d, want %d", n, got, wantLen)
		}
	}
}
