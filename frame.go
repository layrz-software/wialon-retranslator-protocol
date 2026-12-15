package wialonretr

import (
	"bufio"
	"encoding/binary"
	"fmt"
)

const (
	headerLen = 4
	// DefaultMaxFrame is a sensible maximum frame size (header included): 1 MiB.
	DefaultMaxFrame = 1 << 20
)

// Framer splits a byte stream into whole frames (4-byte header included).
type Framer struct {
	maxFrame int
	badData  []byte
}

// NewFramer returns a Framer rejecting frames larger than maxFrame bytes
// (header included). A bufio.Scanner using it needs sc.Buffer with a maximum
// of at least maxFrame.
func NewFramer(maxFrame int) *Framer {
	return &Framer{maxFrame: maxFrame}
}

// Split implements bufio.SplitFunc. It waits for more data while the header or
// body is incomplete, and fails with ErrBadLength for a zero length,
// ErrFrameTooLarge for an oversized one and ErrTruncated for a stream that
// ends mid-frame. Returned tokens are full frames, ready for Decode.
func (f *Framer) Split(data []byte, atEOF bool) (int, []byte, error) {
	if len(data) == 0 {
		return 0, nil, nil
	}
	if len(data) < headerLen {
		if atEOF {
			return 0, nil, f.fail(data, fmt.Errorf("%w: %d header bytes", ErrTruncated, len(data)))
		}
		return 0, nil, nil
	}
	n := int64(binary.LittleEndian.Uint32(data))
	if n == 0 {
		return 0, nil, f.fail(data, fmt.Errorf("%w: zero body length", ErrBadLength))
	}
	total := n + headerLen
	if total > int64(f.maxFrame) {
		return 0, nil, f.fail(data, fmt.Errorf("%w: %d bytes, max %d", ErrFrameTooLarge, total, f.maxFrame))
	}
	if int64(len(data)) < total {
		if atEOF {
			return 0, nil, f.fail(data, fmt.Errorf("%w: have %d of %d bytes", ErrTruncated, len(data), total))
		}
		return 0, nil, nil
	}
	return int(total), data[:total], nil
}

// SplitFunc returns Split as a bufio.SplitFunc.
func (f *Framer) SplitFunc() bufio.SplitFunc { return f.Split }

// BadData returns the buffered bytes that caused the last framing error.
func (f *Framer) BadData() []byte { return f.badData }

func (f *Framer) fail(data []byte, err error) error {
	f.badData = data
	return err
}
