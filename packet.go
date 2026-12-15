package wialonretr

import "time"

// Ack is the single byte a receiver sends back after a valid packet.
const Ack byte = 0x11

// Flags is the packet bitmask announcing which kinds of data it carries.
// The values follow the Wialon Retranslator specification; unknown bits are preserved as-is.
type Flags uint32

// Defined bitmask bits.
const (
	FlagPosition      Flags = 0x01
	FlagDigitalInputs Flags = 0x02
	FlagDigitalOutput Flags = 0x04
	FlagAlarm         Flags = 0x10
	FlagDriverID      Flags = 0x20
)

// Fixed block names defined by the spec.
const (
	// PosInfoName is the name of the position data block.
	PosInfoName = "posinfo"
	// NamePosInfo is an alias of PosInfoName.
	NamePosInfo = PosInfoName
	// NameImage is the name of the JPEG image block.
	NameImage = "image"
	// NameAVLInputs is the name of the digital inputs block.
	NameAVLInputs = "avl_inputs"
	// NameAVLOutputs is the name of the digital outputs block.
	NameAVLOutputs = "avl_outputs"
	// NameAVLDriver is the name of the driver ID block.
	NameAVLDriver = "avl_driver"
)

// MaxBlockNameLen is the longest block name the spec allows (38 bytes).
// Encode enforces it; Decode accepts longer names.
const MaxBlockNameLen = 38

// Packet is one decoded Wialon Retranslator data packet.
type Packet struct {
	// UID is the controller identifier (ASCII, no NUL bytes).
	UID string
	// Time is the registration time (UTC, whole seconds, 0..2^32-1 unix).
	Time time.Time
	// Flags is the raw bitmask.
	Flags Flags
	// Blocks are the data blocks in wire order.
	Blocks []Block
}

// Block is a named, typed data block.
type Block struct {
	// Name is the block name (no NUL bytes).
	Name string
	// Hidden is the security attribute: true when the value must not be shown.
	Hidden bool
	// Value is the typed payload.
	Value Value
}

// NewPacket returns an empty packet for the controller uid registered at t.
func NewPacket(uid string, t time.Time) *Packet {
	return &Packet{UID: uid, Time: t.UTC().Truncate(time.Second)}
}

// Add appends b and returns p for chaining.
func (p *Packet) Add(b Block) *Packet {
	p.Blocks = append(p.Blocks, b)
	return p
}

// AddText appends a visible text block.
func (p *Packet) AddText(name, v string) *Packet { return p.Add(Block{Name: name, Value: Text(v)}) }

// AddBinary appends a visible binary block.
func (p *Packet) AddBinary(name string, v []byte) *Packet {
	return p.Add(Block{Name: name, Value: Binary(v)})
}

// AddInt32 appends a visible int32 block.
func (p *Packet) AddInt32(name string, v int32) *Packet {
	return p.Add(Block{Name: name, Value: Int32(v)})
}

// AddDouble appends a visible double block.
func (p *Packet) AddDouble(name string, v float64) *Packet {
	return p.Add(Block{Name: name, Value: Double(v)})
}

// AddInt64 appends a visible int64 block.
func (p *Packet) AddInt64(name string, v int64) *Packet {
	return p.Add(Block{Name: name, Value: Int64(v)})
}

// AddImage appends a visible "image" block holding the JPEG bytes.
func (p *Packet) AddImage(jpeg []byte) *Packet {
	return p.Add(Block{Name: NameImage, Value: Image{Data: jpeg}})
}

// AddPosition appends the hidden "posinfo" block and sets FlagPosition.
func (p *Packet) AddPosition(pi PosInfo) *Packet {
	p.Flags |= FlagPosition
	return p.Add(Block{Name: PosInfoName, Hidden: true, Value: pi})
}

// Block returns the first block called name.
func (p *Packet) Block(name string) (Block, bool) {
	for _, b := range p.Blocks {
		if b.Name == name {
			return b, true
		}
	}
	return Block{}, false
}

// Position returns the decoded "posinfo" block, if present.
func (p *Packet) Position() (PosInfo, bool) {
	b, ok := p.Block(PosInfoName)
	if !ok {
		return PosInfo{}, false
	}
	pi, ok := b.Value.(PosInfo)
	return pi, ok
}
