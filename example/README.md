# Example TCP server

A minimal server that receives Wialon Retranslator packets, acknowledges each
one with `0x11` and prints a summary. It uses only the standard library and the
parent module (through a `replace` directive), and it is its own Go module so
it does not affect the library's tests, coverage or lint.

## Run

```sh
cd example
go run . -port 20163
```

Flags:

| Flag    | Default | Description                              |
|---------|---------|------------------------------------------|
| `-port` | `20163` | TCP port to listen on.                   |
| `-host` | (all)   | Address to listen on, e.g. `127.0.0.1`.  |

Stop it with Ctrl-C. Open connections are closed.

## What it prints

For every connection it logs connect and disconnect. For every valid packet it
sends the ack and prints the remote address, UID, time (UTC), flags (hex), the
position when present, and each block as name, hidden flag, type and value
(images only show their size):

```text
[127.0.0.1:50412] packet uid=353976013445485 time=2019-08-12 12:38:19 UTC flags=0x00000003 blocks=3
  position: lat=55.7305664 lon=49.1903648 alt=106.0 speed=54 course=326 sats=11
  block posinfo      hidden=true  posinfo = lat 55.7305664 lon 49.1903648
  block pwr_ext      hidden=false double = 27.593
  block avl_inputs   hidden=true  int32  = 1
```

On a malformed packet it prints the error and the frame in hex, then closes the
connection without an ack. A framing error (bad length, oversized or truncated
frame) is printed and closes the connection too.

## Point a Wialon retranslator at it

In Wialon, create a retranslator with protocol "Wialon Retranslator", set the
server address to the host running this example and the port you chose
(default `20163`), and select the units to send. Make sure the port is reachable
from the Wialon server (firewall, port forwarding or a tunnel).

## Quick local check

Send the specification example packet and look at the reply, which must be the
single ack byte `11`:

```sh
xxd -r -p ../testdata/spec_example.hex | nc -w 1 localhost 20163 | xxd
```

`-w 1` makes `nc` exit after one second idle, because the server keeps the
connection open waiting for more packets.

Expected output:

```text
00000000: 11                                       .
```
