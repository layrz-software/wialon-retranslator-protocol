package wialonretr

// protoError is a sentinel protocol error. Every protoError matches ErrBadData
// under errors.Is, so callers can test for "any malformed input" with one check.
type protoError string

// Error implements error.
func (e protoError) Error() string { return "wialonretr: " + string(e) }

// Is reports whether target is the generic ErrBadData sentinel.
func (e protoError) Is(target error) bool { return target == ErrBadData }

// Sentinel errors returned (wrapped) by the framer, Decode and Encode.
// All of them satisfy errors.Is(err, ErrBadData).
var (
	// ErrBadData matches every malformed-input error of this package.
	ErrBadData error = protoError("bad data")
	// ErrTruncated means the input ended before a field or block was complete.
	ErrTruncated error = protoError("truncated data")
	// ErrBadLength means the frame length header is zero or disagrees with the data.
	ErrBadLength error = protoError("invalid frame length")
	// ErrFrameTooLarge means the frame exceeds the configured maximum size.
	ErrFrameTooLarge error = protoError("frame too large")
	// ErrBadDelimiter means a block did not start with 0x0BBB.
	ErrBadDelimiter error = protoError("bad block delimiter")
	// ErrUnknownType means a block carries an unknown data type byte.
	ErrUnknownType error = protoError("unknown data type")
	// ErrUnterminated means a string is missing its 0x00 terminator.
	ErrUnterminated error = protoError("unterminated string")
	// ErrBadSecurity means the hidden attribute byte is neither 0 nor 1.
	ErrBadSecurity error = protoError("invalid hidden attribute")
	// ErrBadValue means a block value has the wrong size for its type.
	ErrBadValue error = protoError("invalid block value")
	// ErrTrailingData means unexpected bytes follow a value that has a fixed shape.
	ErrTrailingData error = protoError("trailing data")
	// ErrInvalidPacket means a Packet cannot be encoded (NUL in a string, time out of range, ...).
	ErrInvalidPacket error = protoError("invalid packet")
)
