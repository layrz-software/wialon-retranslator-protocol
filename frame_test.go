package wialonretr

import (
	"bufio"
	"bytes"
	"errors"
	"testing"
	"testing/iotest"
)

func scanFrames(in []byte, max int) ([][]byte, *Framer, error) {
	f := NewFramer(max)
	sc := bufio.NewScanner(iotest.OneByteReader(bytes.NewReader(in)))
	sc.Buffer(make([]byte, 16), max)
	sc.Split(f.SplitFunc())
	var out [][]byte
	for sc.Scan() {
		out = append(out, bytes.Clone(sc.Bytes()))
	}
	return out, f, sc.Err()
}

func TestFramer(t *testing.T) {
	frame := fixture(t, "spec_example")
	two := append(bytes.Clone(frame), frame...)
	tests := []struct {
		name    string
		in      []byte
		max     int
		frames  int
		wantErr error
	}{
		{"one frame", frame, DefaultMaxFrame, 1, nil},
		{"two frames back to back", two, DefaultMaxFrame, 2, nil},
		{"empty stream", nil, DefaultMaxFrame, 0, nil},
		{"zero length", []byte{0, 0, 0, 0, 1, 2, 3}, DefaultMaxFrame, 0, ErrBadLength},
		{"oversized", []byte{0xFF, 0xFF, 0xFF, 0x7F, 1}, DefaultMaxFrame, 0, ErrFrameTooLarge},
		{"exceeds configured max", frame, 50, 0, ErrFrameTooLarge},
		{"exactly max", frame, len(frame), 1, nil},
		{"header only waits then EOF", []byte{5, 0, 0, 0}, DefaultMaxFrame, 0, ErrTruncated},
		{"partial header at EOF", []byte{5, 0}, DefaultMaxFrame, 0, ErrTruncated},
		{"partial body at EOF", frame[:30], DefaultMaxFrame, 0, ErrTruncated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, f, err := scanFrames(tt.in, tt.max)
			if !errors.Is(err, tt.wantErr) && (tt.wantErr != nil || err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && (!errors.Is(err, ErrBadData) || len(f.BadData()) == 0) {
				t.Fatalf("err %v should be ErrBadData with bad data kept", err)
			}
			if len(got) != tt.frames {
				t.Fatalf("got %d frames, want %d", len(got), tt.frames)
			}
			for _, g := range got {
				if !bytes.Equal(g, frame) {
					t.Fatal("frame differs from input")
				}
			}
		})
	}
}

// TestFramerWaitsOnBareHeader is the regression for the upstream splitter that
// emitted a 4-byte token when exactly the header was buffered.
func TestFramerWaitsOnBareHeader(t *testing.T) {
	f := NewFramer(DefaultMaxFrame)
	adv, tok, err := f.Split([]byte{5, 0, 0, 0}, false)
	if adv != 0 || tok != nil || err != nil {
		t.Fatalf("got %d %v %v, want request for more data", adv, tok, err)
	}
}
