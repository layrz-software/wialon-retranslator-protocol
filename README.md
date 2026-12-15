# wialon-retranslator-protocol

[![Go Reference](https://pkg.go.dev/badge/github.com/layrz-software/wialon-retranslator-protocol.svg)](https://pkg.go.dev/github.com/layrz-software/wialon-retranslator-protocol)
[![CI](https://github.com/layrz-software/wialon-retranslator-protocol/actions/workflows/checks.yaml/badge.svg)](https://github.com/layrz-software/wialon-retranslator-protocol/actions/workflows/checks.yaml)

A pure Go implementation of the **Wialon Retranslator** binary protocol:
stream framing, packet decoding and packet encoding. It follows the official
Gurtam specification (Wialon Retranslator v1.0) and uses only the standard
library.

It has been **validated against a real Wialon server in both directions**: real
Wialon Retranslator traffic is decoded correctly, and packets encoded with this
library were accepted and recorded by Wialon.

## Install

```sh
go get github.com/layrz-software/wialon-retranslator-protocol
```

The module requires Go 1.27.5 or newer. The package name is `wialonretr`:

```go
import wialonretr "github.com/layrz-software/wialon-retranslator-protocol"
```

## Quick start

### Receive packets from a TCP stream

```go
sc := bufio.NewScanner(conn)
sc.Buffer(make([]byte, 0, 4096), wialonretr.DefaultMaxFrame)
sc.Split(wialonretr.NewFramer(wialonretr.DefaultMaxFrame).SplitFunc())

for sc.Scan() {
	p, err := wialonretr.Decode(sc.Bytes())
	if err != nil {
		log.Printf("bad packet: %v", err) // close the connection, do not ack
		return
	}
	log.Printf("unit %s at %s with %d blocks", p.UID, p.Time, len(p.Blocks))

	if _, err := conn.Write([]byte{wialonretr.Ack}); err != nil {
		return
	}
}
if err := sc.Err(); err != nil {
	log.Printf("stream error: %v", err)
}
```

### Send a packet

```go
p := wialonretr.NewPacket("my-unit-ident", time.Now()).
	AddPosition(wialonretr.PosInfo{Lat: 8.9824, Lon: -79.5199, Alt: 20, Speed: 42, Course: 90, Sats: 9}).
	AddDouble("pwr_ext", 12.5).
	AddText("note", "hello")

frame, err := p.Encode()
if err != nil {
	return err
}
if _, err := conn.Write(frame); err != nil {
	return err
}
ack := make([]byte, 1)
if _, err := io.ReadFull(conn, ack); err != nil || ack[0] != wialonretr.Ack {
	return fmt.Errorf("packet not acknowledged: %v", err)
}
```

### Read positions and parameters

```go
if pos, ok := p.Position(); ok {
	fmt.Println(pos.Lat, pos.Lon, pos.Speed, pos.Sats)
}

for _, b := range p.Blocks {
	switch v := b.Value.(type) {
	case wialonretr.Double:
		fmt.Println(b.Name, float64(v))
	case wialonretr.Int32:
		fmt.Println(b.Name, int32(v))
	case wialonretr.Text:
		fmt.Println(b.Name, string(v))
	}
}

if b, ok := p.Block("avl_inputs"); ok {
	fmt.Println("inputs bitmask:", b.Value)
}
```

## API overview

| Identifier | Purpose |
|------------|---------|
| `NewFramer(max)`, `Framer.Split`, `Framer.SplitFunc`, `Framer.BadData` | Split a byte stream into whole frames (`bufio.SplitFunc`) |
| `Decode(frame)` | Decode a full frame (header included) into a `*Packet` |
| `NewPacket(uid, t)`, `Packet.Encode()` | Build and serialize a packet |
| `Packet.Add`, `AddText`, `AddBinary`, `AddInt32`, `AddDouble`, `AddInt64`, `AddImage`, `AddPosition` | Chainable block builders |
| `Packet.Block(name)`, `Packet.Position()` | Look up blocks |
| `Packet`, `Block`, `Flags` | Data model |
| `Text`, `Binary`, `Int32`, `Double`, `Int64`, `Image`, `PosInfo` | Typed block values |
| `Ack`, `DefaultMaxFrame`, `MaxBlockNameLen` | Constants |
| `ErrBadData` and the specific `Err...` sentinels | Typed errors |

## Wire format

A frame is a length header followed by the body:

```
frame = length:u32le body
body  = uid:cstring time:u32be flags:u32be block*
block = 0x0BBB:u16be size:u32be hidden:u8 type:u8 name:cstring value
```

`size` counts the bytes after the size field. A `cstring` is a byte string
terminated by `0x00`.

| Field | Size | Byte order |
|-------|------|------------|
| Frame length | 4 bytes | little-endian |
| Controller identifier (uid) | NUL-terminated | ASCII |
| Registration time (unix seconds) | 4 bytes | big-endian |
| Bitmask | 4 bytes | big-endian |
| Block delimiter `0x0BBB` | 2 bytes | big-endian |
| Block size | 4 bytes | big-endian |
| Hidden attribute | 1 byte | `0` visible, `1` hidden |
| Data type | 1 byte | see below |
| Block name | NUL-terminated | at most 38 bytes |

The receiver answers every valid packet with the single byte `0x11` (`Ack`).

## Data types

| Type | Go type | Wire encoding |
|------|---------|---------------|
| 1 text | `Text` | bytes terminated by `0x00` |
| 2 binary | `Binary` | raw bytes |
| 3 int32 | `Int32` | 4 bytes, big-endian |
| 4 double | `Double` | IEEE 754, 8 bytes, little-endian |
| 5 int64 | `Int64` | 8 bytes, big-endian |
| 6 image | `Image` | 8-byte zero title, 4-byte big-endian JPEG size, JPEG bytes |

The `posinfo` block is a type 2 value of 29 bytes decoded as `PosInfo`:
longitude, latitude and altitude as little-endian float64, speed (km/h) and
course (0-359) as big-endian uint16, and the satellite count as one byte.

An image block (type 6) is decoded whatever its name; `AddImage` names it
`image`.

## Fixed block names

| Constant | Name | Meaning |
|----------|------|---------|
| `PosInfoName` / `NamePosInfo` | `posinfo` | Position data |
| `NameImage` | `image` | JPEG image |
| `NameAVLInputs` | `avl_inputs` | Digital inputs |
| `NameAVLOutputs` | `avl_outputs` | Digital outputs |
| `NameAVLDriver` | `avl_driver` | Driver ID |

Any other block name is a custom parameter. Names are limited to
`MaxBlockNameLen` (38) bytes when encoding; decoding is lenient.

## Bitmask

| Constant | Value | Carries |
|----------|-------|---------|
| `FlagPosition` | `0x01` | Position data (`posinfo`) |
| `FlagDigitalInputs` | `0x02` | Digital inputs (`avl_inputs`) |
| `FlagDigitalOutput` | `0x04` | Digital outputs (`avl_outputs`) |
| `FlagAlarm` | `0x10` | Alarm |
| `FlagDriverID` | `0x20` | Driver ID (`avl_driver`) |

Unknown bits are preserved. `AddPosition` sets `FlagPosition` for you; other
flags are set by assigning `p.Flags`.

## Error handling

Every malformed-input error wraps `ErrBadData`:

```go
p, err := wialonretr.Decode(frame)
switch {
case err == nil:
	// use p
case errors.Is(err, wialonretr.ErrTruncated):
	// the frame ended early
case errors.Is(err, wialonretr.ErrBadData):
	// any other malformed input
}
```

The sentinels are `ErrTruncated`, `ErrBadLength`, `ErrFrameTooLarge`,
`ErrBadDelimiter`, `ErrUnknownType`, `ErrUnterminated`, `ErrBadSecurity`,
`ErrBadValue` and `ErrTrailingData`. `Packet.Encode` returns `ErrInvalidPacket`
(also matching `ErrBadData`) for packets that cannot be serialized, for example
a NUL byte in a string or an out-of-range time. After a framing error,
`Framer.BadData` returns the offending bytes, handy for saving a fixture.

## Development

```sh
make test    # go test -race ./...
make cover   # coverage profile, fails below 90%
make lint    # golangci-lint run ./... (v2, see .golangci.yml)
make fuzz    # FuzzDecode for 30 seconds
```

CI is generated with `layrz-deploy` (`make ci` regenerates it): lint and tests
on every pull request, a 90% coverage gate and a release workflow for `vX.Y.Z`
tags. Do not edit the generated files by hand.

`FuzzDecode` checks that `Decode` never panics and that everything it accepts
re-encodes to the same bytes. The `testdata/` fixtures are described in
[testdata/README.md](testdata/README.md).

## Specification

Official Gurtam document, Wialon Retranslator v1.0:
<https://wialon.com/hw/materials/Wialon%20Retranslator.pdf>

## License

[MIT](LICENSE) (c) 2026 Layrz Software
