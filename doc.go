// Package wialonretr implements the Wialon Retranslator binary protocol:
// stream framing, packet decoding and packet encoding. It is written from the
// official Gurtam specification (Wialon Retranslator v1.0,
// https://wialon.com/hw/materials/Wialon%20Retranslator.pdf), depends only on
// the standard library and has been validated against a real Wialon server in
// both directions.
//
// # Receiving
//
// Wrap a TCP connection in a bufio.Scanner that uses Framer.SplitFunc, decode
// every token with Decode and answer each valid packet with the single byte
// Ack:
//
//	sc := bufio.NewScanner(conn)
//	sc.Buffer(make([]byte, 0, 4096), wialonretr.DefaultMaxFrame)
//	sc.Split(wialonretr.NewFramer(wialonretr.DefaultMaxFrame).SplitFunc())
//	for sc.Scan() {
//		p, err := wialonretr.Decode(sc.Bytes())
//		if err != nil {
//			return err // errors.Is(err, wialonretr.ErrBadData)
//		}
//		// use p ...
//		conn.Write([]byte{wialonretr.Ack})
//	}
//
// # Sending
//
// Build a Packet with NewPacket and the Add* helpers, call Packet.Encode and
// write the result to a connection to a Wialon Retranslator listener. The
// server replies with Ack when it accepted the packet.
//
// # Wire format
//
// A frame is a 4-byte little-endian body length followed by the body:
//
//	frame  = length:u32le body
//	body   = uid:cstring time:u32be flags:u32be block*
//	block  = 0x0BBB:u16be size:u32be hidden:u8 type:u8 name:cstring value
//
// size counts the bytes after the size field. Value encodings by type:
//
//	1 text    bytes terminated by 0x00
//	2 binary  raw bytes (the "posinfo" block is 29 bytes, see PosInfo)
//	3 int32   big-endian
//	4 double  IEEE 754, little-endian
//	5 int64   big-endian
//	6 image   zero title:i64be size:u32le jpeg bytes (any block name when decoding;
//	          the PDF says size is big-endian, real Wialon sends little-endian and
//	          Decode accepts both)
//
// The receiver answers every valid packet with the single byte Ack (0x11).
//
// # Errors
//
// Every malformed-input error wraps ErrBadData, so errors.Is(err, ErrBadData)
// detects any of them, while the specific sentinels such as ErrTruncated or
// ErrBadDelimiter allow finer handling. Encode reports ErrInvalidPacket.
package wialonretr
