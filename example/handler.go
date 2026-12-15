package main

import (
	"bufio"
	"encoding/hex"
	"log"
	"net"

	wialonretr "github.com/layrz-software/wialon-retranslator-protocol"
)

// handle reads frames from conn until the peer disconnects or sends something
// invalid. Each valid packet is acknowledged and printed; an invalid one is
// reported and the connection is closed without an acknowledgement, so the
// sender keeps the packet and retries it.
func handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()

	remote := conn.RemoteAddr().String()
	log.Printf("[%s] connected", remote)
	defer log.Printf("[%s] disconnected", remote)

	framer := wialonretr.NewFramer(wialonretr.DefaultMaxFrame)
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 4096), wialonretr.DefaultMaxFrame)
	sc.Split(framer.SplitFunc())

	for sc.Scan() {
		frame := sc.Bytes()
		p, err := wialonretr.Decode(frame)
		if err != nil {
			log.Printf("[%s] decode error: %v\n  frame: %s", remote, err, hex.EncodeToString(frame))
			return
		}
		if _, err := conn.Write([]byte{wialonretr.Ack}); err != nil {
			log.Printf("[%s] ack failed: %v", remote, err)
			return
		}
		printPacket(remote, p)
	}
	if err := sc.Err(); err != nil {
		log.Printf("[%s] stream error: %v\n  data: %s", remote, err, hex.EncodeToString(framer.BadData()))
	}
}
