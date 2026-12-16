# Changelog

All notable changes to this project are documented in this file. The format is
based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the
project adheres to [Semantic Versioning](https://semver.org/).

## [1.0.2] - 2026-12-15

### Fixed

- Image blocks (type 6) now use a little-endian JPEG size, as real Wialon
  servers send, instead of the big-endian size shown in the official PDF.
  `Decode` still accepts a big-endian size when only it matches the data, and
  `Encode` writes little-endian.

## [1.0.1] - 2026-12-15

### Added

- Example TCP server under `example/` (its own Go module) that acks and prints
  received packets.

### Changed

- README restructured (description, requirements, documentation, company and
  contact sections).
- Copyright holder changed to Layrz, Inc.

## [1.0.0] - 2026-12-15

### Added

- `Framer`: `bufio.SplitFunc` that splits a TCP stream into whole frames, with a
  configurable maximum frame size.
- `Decode`: decodes a frame into a `Packet` with typed block values
  (`Text`, `Binary`, `Int32`, `Double`, `Int64`, `Image`, `PosInfo`).
- `Packet.Encode` plus the `NewPacket` and `Add*` builders to produce frames.
- Typed errors that all match `ErrBadData` under `errors.Is`.
- Fixed block name constants, bitmask `Flags`, `Ack` and `MaxBlockNameLen`.
- Round-trip tests, fixtures and a `FuzzDecode` fuzz target.
- Validated against a real Wialon server in both directions.
