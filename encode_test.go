package wialonretr

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

// samePacket compares packets, treating NaN doubles as equal to themselves.
func samePacket(a, b *Packet) bool {
	if a.UID != b.UID || !a.Time.Equal(b.Time) || a.Flags != b.Flags || len(a.Blocks) != len(b.Blocks) {
		return false
	}
	for i := range a.Blocks {
		x, y := a.Blocks[i], b.Blocks[i]
		if x.Name != y.Name || x.Hidden != y.Hidden || !sameValue(x.Value, y.Value) {
			return false
		}
	}
	return true
}

func sameValue(a, b Value) bool {
	if x, ok := a.(Double); ok {
		y, ok := b.(Double)
		return ok && math.Float64bits(float64(x)) == math.Float64bits(float64(y))
	}
	return reflect.DeepEqual(a, b)
}

// TestRoundTripFixtures proves decode then encode reproduces every sample byte for byte.
func TestRoundTripFixtures(t *testing.T) {
	for _, name := range fixtureNames {
		t.Run(name, func(t *testing.T) {
			frame := fixture(t, name)
			p, err := Decode(frame)
			if err != nil {
				t.Fatal(err)
			}
			got, err := p.Encode()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, frame) {
				t.Fatalf("re-encoded frame differs\n got %x\nwant %x", got, frame)
			}
		})
	}
}

func TestEncodeDecodeConstructed(t *testing.T) {
	ts := time.Unix(1700000000, 0)
	tests := []struct {
		name string
		p    *Packet
	}{
		{"empty", NewPacket("1", ts)},
		{"all types", NewPacket("359000111222333", ts).
			AddPosition(PosInfo{Lon: -99.1332, Lat: 19.4326, Alt: 2240, Speed: 65535, Course: 359, Sats: 12}).
			AddText("driver", "Ana").
			AddText("empty", "").
			AddBinary("raw", []byte{0, 1, 0x0B, 0xBB, 0xFF}).
			AddInt32("neg32", math.MinInt32).
			AddDouble("volts", 12.34).
			AddInt64("big", math.MaxInt64).
			AddImage(fakeJPEG).
			AddImage([]byte{}).
			Add(Block{Name: "avl_inputs", Hidden: true, Value: Int32(5)})},
		{"max time", NewPacket("x", time.Unix(math.MaxUint32, 0)).AddInt64("a", -1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			frame, err := tt.p.Encode()
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(frame)
			if err != nil {
				t.Fatal(err)
			}
			if !samePacket(got, tt.p) {
				t.Fatalf("round trip mismatch\n got %+v\nwant %+v", got, tt.p)
			}
		})
	}
}

func TestEncodeErrors(t *testing.T) {
	tests := []struct {
		name string
		p    *Packet
	}{
		{"NUL in uid", NewPacket("a\x00b", time.Unix(1, 0))},
		{"negative time", &Packet{UID: "a", Time: time.Unix(-1, 0)}},
		{"time beyond u32", &Packet{UID: "a", Time: time.Unix(math.MaxUint32+1, 0)}},
		{"NUL in block name", NewPacket("a", time.Unix(1, 0)).AddInt32("n\x00", 1)},
		{"NUL in text", NewPacket("a", time.Unix(1, 0)).AddText("n", "x\x00")},
		{"empty block name", NewPacket("a", time.Unix(1, 0)).AddInt32("", 1)},
		{"block name of 39 bytes", NewPacket("a", time.Unix(1, 0)).AddInt32(strings.Repeat("n", MaxBlockNameLen+1), 1)},
		{"nil value", NewPacket("a", time.Unix(1, 0)).Add(Block{Name: "n"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.p.Encode(); !errors.Is(err, ErrInvalidPacket) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestEncodeBlockNameMaxLen(t *testing.T) {
	p := NewPacket("a", time.Unix(1, 0)).AddInt32(strings.Repeat("n", MaxBlockNameLen), 1)
	if _, err := p.Encode(); err != nil {
		t.Fatal(err)
	}
}

func TestPacketHelpers(t *testing.T) {
	p := NewPacket("u", time.Unix(5, 0)).AddPosition(PosInfo{Sats: 3}).AddText("a", "b")
	if p.Flags&FlagPosition == 0 {
		t.Fatal("AddPosition must set FlagPosition")
	}
	if pi, ok := p.Position(); !ok || pi.Sats != 3 {
		t.Fatalf("Position() = %+v %v", pi, ok)
	}
	img := NewPacket("u", time.Unix(5, 0)).AddImage([]byte{1})
	if b, ok := img.Block(NameImage); !ok || b.Hidden {
		t.Fatalf("AddImage block = %+v %v", b, ok)
	}
	if _, ok := p.Block("missing"); ok {
		t.Fatal("unexpected block")
	}
}

// TestPositionWrongType checks Position ignores a "posinfo" block that is not a PosInfo.
func TestPositionWrongType(t *testing.T) {
	p := NewPacket("u", time.Unix(5, 0)).AddText(PosInfoName, "not a position")
	if _, ok := p.Position(); ok {
		t.Fatal("Position() must report false for a non-PosInfo value")
	}
	if _, ok := NewPacket("u", time.Unix(5, 0)).Position(); ok {
		t.Fatal("Position() must report false without a posinfo block")
	}
}

// TestEncodeUnsupportedValue checks Encode rejects Value types it does not know.
func TestEncodeUnsupportedValue(t *testing.T) {
	p := NewPacket("u", time.Unix(5, 0)).Add(Block{Name: "n", Value: foreignValue{}})
	if _, err := p.Encode(); !errors.Is(err, ErrInvalidPacket) {
		t.Fatalf("err = %v", err)
	}
}

// foreignValue is a Value implementation unknown to Encode.
type foreignValue struct{ Text }
