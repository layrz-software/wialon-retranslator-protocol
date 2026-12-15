package main

import (
	"fmt"
	"log"
	"strings"

	wialonretr "github.com/layrz-software/wialon-retranslator-protocol"
)

// printPacket logs a human-readable summary of p received from remote.
func printPacket(remote string, p *wialonretr.Packet) {
	var b strings.Builder
	fmt.Fprintf(&b, "[%s] packet uid=%s time=%s flags=0x%08x blocks=%d\n",
		remote, p.UID, p.Time.UTC().Format("2006-01-02 15:04:05 UTC"), uint32(p.Flags), len(p.Blocks))

	if pos, ok := p.Position(); ok {
		fmt.Fprintf(&b, "  position: lat=%.7f lon=%.7f alt=%.1f speed=%d course=%d sats=%d\n",
			pos.Lat, pos.Lon, pos.Alt, pos.Speed, pos.Course, pos.Sats)
	}
	for _, blk := range p.Blocks {
		fmt.Fprintf(&b, "  block %-12s hidden=%-5t %s\n", blk.Name, blk.Hidden, describe(blk.Value))
	}
	log.Print(strings.TrimRight(b.String(), "\n"))
}

// describe renders a block value as "type = value". Images are reported by
// size only.
func describe(v wialonretr.Value) string {
	switch v := v.(type) {
	case wialonretr.Text:
		return fmt.Sprintf("text   = %q", string(v))
	case wialonretr.Binary:
		return fmt.Sprintf("binary = %x", []byte(v))
	case wialonretr.Int32:
		return fmt.Sprintf("int32  = %d", int32(v))
	case wialonretr.Double:
		return fmt.Sprintf("double = %v", float64(v))
	case wialonretr.Int64:
		return fmt.Sprintf("int64  = %d", int64(v))
	case wialonretr.Image:
		return fmt.Sprintf("image  = %d bytes (JPEG)", len(v.Data))
	case wialonretr.PosInfo:
		return fmt.Sprintf("posinfo = lat %.7f lon %.7f", v.Lat, v.Lon)
	default:
		return fmt.Sprintf("unknown = %v", v)
	}
}
