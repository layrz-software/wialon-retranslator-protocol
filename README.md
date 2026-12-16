# Wialon Retranslator Protocol

[![Go Reference](https://pkg.go.dev/badge/github.com/layrz-software/wialon-retranslator-protocol.svg)](https://pkg.go.dev/github.com/layrz-software/wialon-retranslator-protocol)

## Description

A stdlib-only Go encoder, decoder and TCP stream framer for the Wialon Retranslator protocol (Gurtam spec v1.0). It has been validated against a real Wialon server in both directions: real Wialon Retranslator traffic is decoded correctly, and packets encoded with this library were accepted and recorded by Wialon.

## Requirements

Go 1.27.5 or higher. There are no third-party dependencies.

## Usage

### Install

```sh
go get github.com/layrz-software/wialon-retranslator-protocol
```

The module requires Go 1.27.5 or newer. The package name is `wialonretr`:

```go
import wialonretr "github.com/layrz-software/wialon-retranslator-protocol"
```

### Quick start

#### Receive packets from a TCP stream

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

#### Send a packet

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

#### Read positions and parameters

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

A runnable TCP server that prints every packet it receives is in
[`example/`](example/).

### API overview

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

### Wire format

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

### Data types

| Type | Go type | Wire encoding |
|------|---------|---------------|
| 1 text | `Text` | bytes terminated by `0x00` |
| 2 binary | `Binary` | raw bytes |
| 3 int32 | `Int32` | 4 bytes, big-endian |
| 4 double | `Double` | IEEE 754, 8 bytes, little-endian |
| 5 int64 | `Int64` | 8 bytes, big-endian |
| 6 image | `Image` | 8-byte zero title, 4-byte little-endian JPEG size, JPEG bytes (the official PDF says big-endian but real Wialon sends little-endian; decoding accepts both) |

The `posinfo` block is a type 2 value of 29 bytes decoded as `PosInfo`:
longitude, latitude and altitude as little-endian float64, speed (km/h) and
course (0-359) as big-endian uint16, and the satellite count as one byte.

An image block (type 6) is decoded whatever its name; `AddImage` names it
`image`.

### Fixed block names

| Constant | Name | Meaning |
|----------|------|---------|
| `PosInfoName` / `NamePosInfo` | `posinfo` | Position data |
| `NameImage` | `image` | JPEG image |
| `NameAVLInputs` | `avl_inputs` | Digital inputs |
| `NameAVLOutputs` | `avl_outputs` | Digital outputs |
| `NameAVLDriver` | `avl_driver` | Driver ID |

Any other block name is a custom parameter. Names are limited to
`MaxBlockNameLen` (38) bytes when encoding; decoding is lenient.

### Bitmask

| Constant | Value | Carries |
|----------|-------|---------|
| `FlagPosition` | `0x01` | Position data (`posinfo`) |
| `FlagDigitalInputs` | `0x02` | Digital inputs (`avl_inputs`) |
| `FlagDigitalOutput` | `0x04` | Digital outputs (`avl_outputs`) |
| `FlagAlarm` | `0x10` | Alarm |
| `FlagDriverID` | `0x20` | Driver ID (`avl_driver`) |

Unknown bits are preserved. `AddPosition` sets `FlagPosition` for you; other
flags are set by assigning `p.Flags`.

### Error handling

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

## Documentation

The API reference is available on [pkg.go.dev](https://pkg.go.dev/github.com/layrz-software/wialon-retranslator-protocol).

The protocol specification is the official Gurtam document, Wialon Retranslator v1.0:
<https://wialon.com/hw/materials/Wialon%20Retranslator.pdf>

## Who are we? / Want to work with us?

**Layrz, Inc.** is leading the next industrial revolution. We build Layrz, a modular, plug & play IoT platform that helps companies and industries monitor, automate and control their operations in real time, from sensors and alerts to decisions, across Latin America, the United States and Europe.

Want to build with us? Contact us at [sales@layrz.com](mailto:sales@layrz.com) or via WhatsApp at [+(507)-6979-3073](https://wa.me/50769793073?text=From%20wialon-retranslator-protocol%20repository.%20Hello).

## License

This project is under MIT License, for more information, check out the `LICENSE`

Copyright © 2026 Layrz, Inc.
