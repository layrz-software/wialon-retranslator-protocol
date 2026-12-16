package wialonretr

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

// Encode serializes p into a full frame including the 4-byte little-endian
// length header. It fails with ErrInvalidPacket when a string contains a NUL
// byte, a block name is empty or longer than MaxBlockNameLen, the time is outside 0..2^32-1 unix seconds, a block has no value, or
// the frame would not fit the 32-bit length fields.
func (p *Packet) Encode() ([]byte, error) {
	if bytes.IndexByte([]byte(p.UID), 0) >= 0 {
		return nil, fmt.Errorf("%w: NUL in uid", ErrInvalidPacket)
	}
	if sec := p.Time.Unix(); sec < 0 || sec > math.MaxUint32 {
		return nil, fmt.Errorf("%w: time %v out of range", ErrInvalidPacket, p.Time)
	}

	buf := make([]byte, headerLen, 64) // header patched at the end
	buf = append(buf, p.UID...)
	buf = append(buf, 0)
	buf = binary.BigEndian.AppendUint32(buf, uint32(p.Time.Unix())) //nolint:gosec // range 0..MaxUint32 checked above
	buf = binary.BigEndian.AppendUint32(buf, uint32(p.Flags))

	for _, b := range p.Blocks {
		var err error
		if buf, err = appendBlock(buf, b); err != nil {
			return nil, err
		}
	}

	body := int64(len(buf) - headerLen)
	if body > math.MaxUint32 {
		return nil, fmt.Errorf("%w: frame too large", ErrInvalidPacket)
	}
	binary.LittleEndian.PutUint32(buf, uint32(body))
	return buf, nil
}

// appendBlock appends the wire form of b to buf.
func appendBlock(buf []byte, b Block) ([]byte, error) {
	switch {
	case b.Name == "":
		return nil, fmt.Errorf("%w: empty block name", ErrInvalidPacket)
	case len(b.Name) > MaxBlockNameLen:
		return nil, fmt.Errorf("%w: block name %q is %d bytes, max %d", ErrInvalidPacket, b.Name, len(b.Name), MaxBlockNameLen)
	case strings.IndexByte(b.Name, 0) >= 0:
		return nil, fmt.Errorf("%w: NUL in block name %q", ErrInvalidPacket, b.Name)
	}
	typ, val, err := encodeValue(b.Value)
	if err != nil {
		return nil, fmt.Errorf("block %q: %w", b.Name, err)
	}
	size := uint64(blockPreambleLn) + uint64(len(b.Name)) + 1 + uint64(len(val))
	if size > math.MaxUint32 {
		return nil, fmt.Errorf("%w: block %q too large", ErrInvalidPacket, b.Name)
	}
	buf = binary.BigEndian.AppendUint16(buf, blockDelimiter)
	buf = binary.BigEndian.AppendUint32(buf, uint32(size))
	hidden := byte(0)
	if b.Hidden {
		hidden = 1
	}
	buf = append(buf, hidden, typ)
	buf = append(buf, b.Name...)
	buf = append(buf, 0)
	return append(buf, val...), nil
}

// encodeValue returns the data type byte and the value bytes of v.
func encodeValue(v Value) (byte, []byte, error) {
	switch v := v.(type) {
	case Text:
		if bytes.IndexByte([]byte(v), 0) >= 0 {
			return 0, nil, fmt.Errorf("%w: NUL in text value", ErrInvalidPacket)
		}
		return typeText, append([]byte(v), 0), nil
	case Binary:
		return typeBinary, []byte(v), nil
	case Int32:
		return typeInt32, binary.BigEndian.AppendUint32(nil, uint32(v)), nil //nolint:gosec // two's complement reinterpretation is the wire format
	case Double:
		return typeDouble, binary.LittleEndian.AppendUint64(nil, math.Float64bits(float64(v))), nil
	case Int64:
		return typeInt64, binary.BigEndian.AppendUint64(nil, uint64(v)), nil //nolint:gosec // two's complement reinterpretation is the wire format
	case Image:
		if int64(len(v.Data)) > math.MaxUint32 {
			return 0, nil, fmt.Errorf("%w: image too large", ErrInvalidPacket)
		}
		b := make([]byte, 8, imageHeaderLen+len(v.Data))             // zero title
		b = binary.LittleEndian.AppendUint32(b, uint32(len(v.Data))) //nolint:gosec // length checked against MaxUint32 above
		return typeImage, append(b, v.Data...), nil
	case PosInfo:
		b := make([]byte, 0, posInfoLen)
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(v.Lon))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(v.Lat))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(v.Alt))
		b = binary.BigEndian.AppendUint16(b, v.Speed)
		b = binary.BigEndian.AppendUint16(b, v.Course)
		return typeBinary, append(b, v.Sats), nil
	case nil:
		return 0, nil, fmt.Errorf("%w: nil value", ErrInvalidPacket)
	default:
		return 0, nil, fmt.Errorf("%w: unsupported value %T", ErrInvalidPacket, v)
	}
}
