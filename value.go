package wialonretr

// Data type bytes as they appear on the wire.
const (
	typeText   byte = 1
	typeBinary byte = 2
	typeInt32  byte = 3
	typeDouble byte = 4
	typeInt64  byte = 5
	typeImage  byte = 6
)

// Value is the typed payload of a Block. The implementations are Text,
// Binary, Int32, Double, Int64, Image and PosInfo.
type Value interface {
	isValue()
}

// Text is a data type 1 value (NUL-terminated on the wire).
type Text string

// Binary is a data type 2 value (raw bytes).
type Binary []byte

// Int32 is a data type 3 value (big-endian on the wire).
type Int32 int32

// Double is a data type 4 value (little-endian IEEE 754 on the wire).
type Double float64

// Int64 is a data type 5 value (big-endian on the wire).
type Int64 int64

// Image is a data type 6 value, a JPEG image. On the wire it is an 8-byte zero
// title (Long), the 4-byte little-endian JPEG size (Integer) and the JPEG bytes. The official
// PDF says the size is big-endian, but real Wialon sends little-endian; Decode
// accepts both, Encode writes little-endian.
type Image struct {
	// Data is the raw JPEG file.
	Data []byte
}

// PosInfo is the value of the binary "posinfo" block (29 bytes on the wire):
// longitude, latitude and altitude as little-endian float64, then speed (km/h)
// and course (0-359) as big-endian unsigned 16-bit integers and the satellite
// count as one byte.
type PosInfo struct {
	Lon    float64
	Lat    float64
	Alt    float64
	Speed  uint16
	Course uint16
	Sats   uint8
}

func (Text) isValue()    {}
func (Binary) isValue()  {}
func (Int32) isValue()   {}
func (Double) isValue()  {}
func (Int64) isValue()   {}
func (Image) isValue()   {}
func (PosInfo) isValue() {}

// posInfoLen is the wire size of a PosInfo value.
const posInfoLen = 8*3 + 2 + 2 + 1

// imageHeaderLen is the wire size of the image title plus the JPEG size field.
const imageHeaderLen = 8 + 4
