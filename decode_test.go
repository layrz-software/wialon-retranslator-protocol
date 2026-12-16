package wialonretr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestDecodeFixtures(t *testing.T) {
	tests := []struct {
		fixture string
		uid     string
		unix    int64
		flags   Flags
		blocks  []Block
	}{
		{
			fixture: "spec_example",
			uid:     "353976013445485",
			unix:    1565613499,
			flags:   FlagPosition | FlagDigitalInputs,
			blocks: []Block{
				{Name: "posinfo", Hidden: true, Value: PosInfo{Lon: 49.1903648, Lat: 55.7305664, Alt: 106, Speed: 54, Course: 326, Sats: 11}},
				{Name: "pwr_ext", Value: Double(27.593)},
				{Name: "avl_inputs", Hidden: true, Value: Int32(1)},
			},
		},
		{
			fixture: "sample_basic",
			uid:     "test-unit-3",
			unix:    1700007200,
			flags:   7,
			blocks: []Block{
				{Name: "posinfo", Hidden: true, Value: PosInfo{Lon: 36.8, Lat: -1.25, Alt: 0, Speed: 0, Course: 170, Sats: 18}},
				{Name: "pwr_ext", Value: Double(26.149)},
				{Name: "pwr_int", Value: Double(4.361)},
			},
		},
		{
			fixture: "image_block",
			uid:     "353976013445485",
			unix:    1565613499,
			flags:   FlagPosition,
			blocks: []Block{
				{Name: "posinfo", Hidden: true, Value: PosInfo{Lon: 49.1903648, Lat: 55.7305664, Alt: 106, Speed: 54, Course: 326, Sats: 11}},
				{Name: "pwr_ext", Value: Double(27.593)},
				{Name: "image", Value: Image{Data: fakeJPEG}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			p, err := Decode(fixture(t, tt.fixture))
			if err != nil {
				t.Fatal(err)
			}
			if p.UID != tt.uid || p.Time.Unix() != tt.unix || p.Flags != tt.flags {
				t.Fatalf("header = %q %d %#x", p.UID, p.Time.Unix(), p.Flags)
			}
			if len(p.Blocks) != len(tt.blocks) {
				t.Fatalf("got %d blocks, want %d: %+v", len(p.Blocks), len(tt.blocks), p.Blocks)
			}
			for i, want := range tt.blocks {
				got := p.Blocks[i]
				if got.Name != want.Name || got.Hidden != want.Hidden || !sameValue(got.Value, want.Value) {
					t.Errorf("block %d = %+v, want %+v", i, got, want)
				}
			}
		})
	}
}

// TestDecodeSamples checks the larger device-style samples (many blocks, mixed
// types and hidden flags) decode cleanly and carry the expected identity.
func TestDecodeSamples(t *testing.T) {
	for _, tc := range []struct {
		name, uid string
		blocks    int
	}{
		{"sample_many_params", "000000000000001", 43},
		{"sample_avl_inputs", "000000000000002", 8},
	} {
		name := tc.name
		t.Run(name, func(t *testing.T) {
			p, err := Decode(fixture(t, name))
			if err != nil {
				t.Fatal(err)
			}
			if p.UID != tc.uid || len(p.Blocks) != tc.blocks {
				t.Fatalf("uid=%q blocks=%d, want %q and %d", p.UID, len(p.Blocks), tc.uid, tc.blocks)
			}
			if pi, ok := p.Position(); !ok || pi.Lat == 0 && pi.Lon == 0 {
				t.Fatalf("missing position: %+v %v", pi, ok)
			}
		})
	}
}

func TestDecodeErrors(t *testing.T) {
	good := fixture(t, "spec_example")
	mutate := func(f func(b []byte) []byte) []byte { return f(append([]byte{}, good...)) }
	tests := []struct {
		name  string
		frame []byte
		want  error
	}{
		{"short header", []byte{1, 0}, ErrTruncated},
		{"length mismatch", mutate(func(b []byte) []byte { b[0]++; return b }), ErrBadLength},
		{"missing bytes", good[:len(good)-1], ErrBadLength},
		{"header only", []byte{0, 0, 0, 0}, ErrTruncated},
		{"unterminated uid", []byte{9, 0, 0, 0, 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}, ErrUnterminated},
		{"bad delimiter", mutate(func(b []byte) []byte { b[4+16+8] = 0xAA; return b }), ErrBadDelimiter},
		{"unknown type", mutate(func(b []byte) []byte { b[4+16+8+6+1] = 9; return b }), ErrUnknownType},
		{"bad hidden byte", mutate(func(b []byte) []byte { b[4+16+8+6] = 2; return b }), ErrBadSecurity},
		{"block size past end", mutate(func(b []byte) []byte { b[4+16+8+5] = 0xFF; return b }), ErrTruncated},
		{"truncated trailing block", tamperLen(good[:len(good)-3]), ErrTruncated},
		{"short posinfo", shortPosInfo(), ErrBadValue},
		{"unterminated text", textFrame("t", []byte("abc")), ErrUnterminated},
		{"text with trailing bytes", textFrame("t", []byte("a\x00b")), ErrTrailingData},
		{"image non-zero title", imageFrame("image", 1, fakeJPEG, lenU32(len(fakeJPEG))), ErrBadValue},
		{"image size too big", imageFrame("image", 0, fakeJPEG, lenU32(len(fakeJPEG)+1)), ErrBadValue},
		{"image size too small", imageFrame("image", 0, fakeJPEG, lenU32(len(fakeJPEG)-1)), ErrBadValue},
		{"image shorter than header", blockFrame(append([]byte{0, 6}, []byte("image\x00\x00\x00")...)), ErrBadValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode(tt.frame)
			if !errors.Is(err, tt.want) || !errors.Is(err, ErrBadData) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

// tamperLen rewrites the header of body-truncated data so only the body is wrong.
func tamperLen(b []byte) []byte {
	b[0] = lenByte(len(b) - headerLen)
	return b
}

// frameWith builds a frame with a header and the given body.
func frameWith(body []byte) []byte {
	return append([]byte{lenByte(len(body)), 0, 0, 0}, body...)
}

// blockFrame builds a one-block frame with raw block content (after the size field).
func blockFrame(content []byte) []byte {
	body := []byte("u\x00\x00\x00\x00\x01\x00\x00\x00\x00")
	body = append(body, 0x0B, 0xBB, 0, 0, 0, lenByte(len(content)))
	return frameWith(append(body, content...))
}

func textFrame(name string, val []byte) []byte {
	return blockFrame(append(append([]byte{0, 1}, append([]byte(name), 0)...), val...))
}

// fakeJPEG is a tiny fake JPEG that contains the block delimiter bytes 0B BB.
var fakeJPEG = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x0B, 0xBB, 0x01, 0x02, 0xFF, 0xD9}

// imageFrame builds a one-block frame with a type 6 value; lastTitleByte sets
// the final byte of the title and size is written verbatim.
func imageFrame(name string, lastTitleByte byte, data []byte, size uint32) []byte {
	val := make([]byte, 8)
	val[7] = lastTitleByte
	val = binary.LittleEndian.AppendUint32(val, size)
	val = append(val, data...)
	content := append([]byte{0, 6}, append([]byte(name), 0)...)
	return blockFrame(append(content, val...))
}

func shortPosInfo() []byte {
	return blockFrame(append([]byte{1, 2}, []byte("posinfo\x00abc")...))
}

// bigEndianImageFrame is imageFrame with a big-endian size field, as in the PDF.
func bigEndianImageFrame(data []byte, size uint32) []byte {
	val := binary.BigEndian.AppendUint32(make([]byte, 8), size)
	val = append(val, data...)
	return blockFrame(append(append([]byte{0, 6}, []byte("image\x00")...), val...))
}

// TestDecodeImageSizeEndianness checks little-endian is canonical, big-endian
// is accepted as a fallback and a size matching neither is rejected.
func TestDecodeImageSizeEndianness(t *testing.T) {
	p, err := Decode(bigEndianImageFrame(fakeJPEG, lenU32(len(fakeJPEG))))
	if err != nil {
		t.Fatalf("big-endian fallback: %v", err)
	}
	if got, ok := p.Blocks[0].Value.(Image); !ok || !bytes.Equal(got.Data, fakeJPEG) {
		t.Fatalf("got %+v", p.Blocks[0].Value)
	}
	// Little-endian is canonical: the size bytes are 11 00 00 00 (not 00 00 00 11).
	p, err = Decode(imageFrame("image", 0, fakeJPEG, lenU32(len(fakeJPEG))))
	if err != nil || !bytes.Equal(p.Blocks[0].Value.(Image).Data, fakeJPEG) {
		t.Fatalf("little-endian: %v", err)
	}
	if _, err := Decode(bigEndianImageFrame(fakeJPEG, 0x01020304)); !errors.Is(err, ErrBadValue) {
		t.Fatalf("size matching neither: %v", err)
	}
}

// TestDecodeImageAnyName checks type 6 decodes whatever the block name is and
// that type 2 stays accepted (as Binary) on the "image" block.
func TestDecodeImageAnyName(t *testing.T) {
	p, err := Decode(imageFrame("photo", 0, fakeJPEG, lenU32(len(fakeJPEG))))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := p.Blocks[0].Value.(Image); !ok || !bytes.Equal(got.Data, fakeJPEG) {
		t.Fatalf("value = %#v", p.Blocks[0].Value)
	}
	p, err = Decode(blockFrame(append([]byte{0, 2}, append([]byte("image\x00"), fakeJPEG...)...)))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := p.Blocks[0].Value.(Binary); !ok || !bytes.Equal(got, fakeJPEG) {
		t.Fatalf("value = %#v", p.Blocks[0].Value)
	}
}

// TestDecodeLongBlockName checks Decode stays lenient on name length.
func TestDecodeLongBlockName(t *testing.T) {
	name := strings.Repeat("n", MaxBlockNameLen+1)
	if _, err := Decode(textFrame(name, []byte("x\x00"))); err != nil {
		t.Fatal(err)
	}
}

// lenU32 converts a small test length to a uint32, failing loudly on overflow.
func lenU32(n int) uint32 {
	if n < 0 || n > math.MaxUint32 {
		panic("test length does not fit in a uint32")
	}
	return uint32(n)
}

// lenByte converts a small test length to a byte, failing loudly on overflow.
func lenByte(n int) byte {
	if n < 0 || n > 255 {
		panic("test length does not fit in a byte")
	}
	return byte(n)
}

// TestDecodeFixedSizeValueErrors checks numeric types reject wrong value sizes.
func TestDecodeFixedSizeValueErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		typ  byte
		val  []byte
	}{
		{"int32 too short", 3, []byte{1, 2, 3}},
		{"int32 too long", 3, []byte{1, 2, 3, 4, 5}},
		{"double too short", 4, make([]byte, 7)},
		{"int64 too long", 5, make([]byte, 9)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := append([]byte{0, tc.typ}, []byte("n\x00")...)
			_, err := Decode(blockFrame(append(content, tc.val...)))
			if !errors.Is(err, ErrBadValue) || !errors.Is(err, ErrBadData) {
				t.Fatalf("err = %v, want ErrBadValue", err)
			}
		})
	}
}
