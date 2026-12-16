package wialonretr

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"time"
)

const (
	blockDelimiter  = 0x0BBB
	blockHeaderLen  = 2 + 4 // delimiter + size
	minBodyLen      = 1 + 4 + 4
	blockPreambleLn = 2 // hidden + type
)

// Decode decodes a full frame, including the 4-byte little-endian length
// header, as produced by Framer or Packet.Encode. The header length must
// match the data exactly. The returned packet owns its memory (binary values
// are copied), so frame may be reused afterwards.
//
// Errors wrap one of the sentinel errors and satisfy errors.Is(err, ErrBadData).
func Decode(frame []byte) (*Packet, error) {
	if len(frame) < headerLen {
		return nil, fmt.Errorf("%w: frame of %d bytes", ErrTruncated, len(frame))
	}
	n := binary.LittleEndian.Uint32(frame)
	if int64(n) != int64(len(frame)-headerLen) {
		return nil, fmt.Errorf("%w: header says %d body bytes, got %d", ErrBadLength, n, len(frame)-headerLen)
	}
	body := frame[headerLen:]
	if len(body) < minBodyLen {
		return nil, fmt.Errorf("%w: body of %d bytes", ErrTruncated, len(body))
	}

	i := bytes.IndexByte(body, 0)
	if i < 0 {
		return nil, fmt.Errorf("%w: controller id", ErrUnterminated)
	}
	p := &Packet{UID: string(body[:i])}
	rest := body[i+1:]
	if len(rest) < 8 {
		return nil, fmt.Errorf("%w: time and bitmask", ErrTruncated)
	}
	p.Time = time.Unix(int64(binary.BigEndian.Uint32(rest)), 0).UTC()
	p.Flags = Flags(binary.BigEndian.Uint32(rest[4:]))
	rest = rest[8:]

	for len(rest) > 0 {
		if len(rest) < blockHeaderLen {
			return nil, fmt.Errorf("%w: block header", ErrTruncated)
		}
		if d := binary.BigEndian.Uint16(rest); d != blockDelimiter {
			return nil, fmt.Errorf("%w: 0x%04X", ErrBadDelimiter, d)
		}
		size := uint64(binary.BigEndian.Uint32(rest[2:]))
		rest = rest[blockHeaderLen:]
		if size > uint64(len(rest)) {
			return nil, fmt.Errorf("%w: block of %d bytes, %d left", ErrTruncated, size, len(rest))
		}
		b, err := decodeBlock(rest[:size])
		if err != nil {
			return nil, err
		}
		p.Blocks = append(p.Blocks, b)
		rest = rest[size:]
	}
	return p, nil
}

// decodeBlock decodes the bytes after a block's size field.
func decodeBlock(b []byte) (Block, error) {
	if len(b) < blockPreambleLn {
		return Block{}, fmt.Errorf("%w: block preamble", ErrTruncated)
	}
	var blk Block
	switch b[0] {
	case 0:
	case 1:
		blk.Hidden = true
	default:
		return Block{}, fmt.Errorf("%w: %d", ErrBadSecurity, b[0])
	}
	typ := b[1]
	rest := b[blockPreambleLn:]
	i := bytes.IndexByte(rest, 0)
	if i < 0 {
		return Block{}, fmt.Errorf("%w: block name", ErrUnterminated)
	}
	blk.Name = string(rest[:i])
	v, err := decodeValue(typ, blk.Name, rest[i+1:])
	if err != nil {
		return Block{}, fmt.Errorf("block %q: %w", blk.Name, err)
	}
	blk.Value = v
	return blk, nil
}

// decodeValue decodes the value bytes of a block of the given data type.
func decodeValue(typ byte, name string, v []byte) (Value, error) {
	switch typ {
	case typeText:
		i := bytes.IndexByte(v, 0)
		switch {
		case i < 0:
			return nil, fmt.Errorf("%w: text value", ErrUnterminated)
		case i != len(v)-1:
			return nil, fmt.Errorf("%w: bytes after text terminator", ErrTrailingData)
		}
		return Text(v[:i]), nil
	case typeBinary:
		if name == PosInfoName {
			return decodePosInfo(v)
		}
		return Binary(bytes.Clone(v)), nil
	case typeInt32:
		if len(v) != 4 {
			return nil, fmt.Errorf("%w: int32 of %d bytes", ErrBadValue, len(v))
		}
		return Int32(int32(binary.BigEndian.Uint32(v))), nil //nolint:gosec // two's complement reinterpretation is the wire format
	case typeDouble:
		if len(v) != 8 {
			return nil, fmt.Errorf("%w: double of %d bytes", ErrBadValue, len(v))
		}
		return Double(math.Float64frombits(binary.LittleEndian.Uint64(v))), nil
	case typeInt64:
		if len(v) != 8 {
			return nil, fmt.Errorf("%w: int64 of %d bytes", ErrBadValue, len(v))
		}
		return Int64(int64(binary.BigEndian.Uint64(v))), nil //nolint:gosec // two's complement reinterpretation is the wire format
	case typeImage:
		return decodeImage(v)
	default:
		return nil, fmt.Errorf("%w: %d", ErrUnknownType, typ)
	}
}

// decodeImage decodes a type 6 value: zero title, JPEG size, JPEG bytes. Real
// Wialon senders write the size as little-endian although the official PDF says
// big-endian, so little-endian is tried first and big-endian is accepted as a
// fallback when only it matches the bytes present.
func decodeImage(v []byte) (Value, error) {
	if len(v) < imageHeaderLen {
		return nil, fmt.Errorf("%w: image of %d bytes", ErrBadValue, len(v))
	}
	if binary.BigEndian.Uint64(v) != 0 {
		return nil, fmt.Errorf("%w: image title is not zero", ErrBadValue)
	}
	size := binary.LittleEndian.Uint32(v[8:])
	data := v[imageHeaderLen:]
	if uint64(size) != uint64(len(data)) {
		if be := binary.BigEndian.Uint32(v[8:]); uint64(be) != uint64(len(data)) {
			return nil, fmt.Errorf("%w: image size %d, %d bytes present", ErrBadValue, size, len(data))
		}
	}
	return Image{Data: bytes.Clone(data)}, nil
}

func decodePosInfo(v []byte) (Value, error) {
	if len(v) != posInfoLen {
		return nil, fmt.Errorf("%w: posinfo of %d bytes, want %d", ErrBadValue, len(v), posInfoLen)
	}
	return PosInfo{
		Lon:    math.Float64frombits(binary.LittleEndian.Uint64(v)),
		Lat:    math.Float64frombits(binary.LittleEndian.Uint64(v[8:])),
		Alt:    math.Float64frombits(binary.LittleEndian.Uint64(v[16:])),
		Speed:  binary.BigEndian.Uint16(v[24:]),
		Course: binary.BigEndian.Uint16(v[26:]),
		Sats:   v[28],
	}, nil
}
