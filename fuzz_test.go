package wialonretr

import (
	"bytes"
	"testing"
)

// FuzzDecode checks Decode never panics and that whatever it accepts
// re-encodes to exactly the same bytes.
func FuzzDecode(f *testing.F) {
	for _, name := range fixtureNames {
		f.Add(fixture(f, name))
	}
	f.Add([]byte{})
	f.Add([]byte{1, 0, 0, 0, 0})
	f.Fuzz(func(t *testing.T, frame []byte) {
		p, err := Decode(frame)
		if err != nil {
			return
		}
		for _, b := range p.Blocks {
			// Decode is lenient on names, Encode is not: skip those.
			if b.Name == "" || len(b.Name) > MaxBlockNameLen {
				return
			}
		}
		out, err := p.Encode()
		if err != nil {
			t.Fatalf("decoded packet does not re-encode: %v", err)
		}
		if !bytes.Equal(out, frame) {
			t.Fatalf("re-encode mismatch\n got %x\nwant %x", out, frame)
		}
	})
}
