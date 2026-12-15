package wialonretr_test

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"time"

	wialonretr "github.com/layrz-software/wialon-retranslator-protocol"
)

// specFrame is the example packet from the official specification.
const specFrame = "74000000333533393736303133343435343835005D515DBB000000030BBB00000027" +
	"0102706F73696E666F00A027AFDF5D9848403AC7253383DD4B400000000000805A4000360146" +
	"0B0BBB0000001200047077725F657874002B8716D9CE973B400BBB00000011010361766C5F69" +
	"6E707574730000000001"

func ExampleDecode() {
	frame, _ := hex.DecodeString(specFrame)
	p, err := wialonretr.Decode(frame)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("uid:", p.UID)
	fmt.Println("time:", p.Time.Format(time.RFC3339))
	if pos, ok := p.Position(); ok {
		fmt.Printf("position: %.7f, %.7f speed=%d km/h\n", pos.Lat, pos.Lon, pos.Speed)
	}
	if b, ok := p.Block("pwr_ext"); ok {
		fmt.Println("pwr_ext:", float64(b.Value.(wialonretr.Double)))
	}
	// Output:
	// uid: 353976013445485
	// time: 2019-08-12T12:38:19Z
	// position: 55.7305664, 49.1903648 speed=54 km/h
	// pwr_ext: 27.593
}

func ExamplePacket_Encode() {
	p := wialonretr.NewPacket("test-unit", time.Unix(1700000000, 0)).
		AddPosition(wialonretr.PosInfo{Lon: 20, Lat: 10, Speed: 42, Course: 90, Sats: 9}).
		AddDouble("pwr_ext", 12.5)
	frame, err := p.Encode()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("%d bytes\n", len(frame))
	back, _ := wialonretr.Decode(frame)
	fmt.Println(back.UID, back.Flags == wialonretr.FlagPosition, len(back.Blocks))
	// Output:
	// 91 bytes
	// test-unit true 2
}

func ExampleNewFramer() {
	frame, _ := hex.DecodeString(specFrame)
	stream := bytes.Repeat(frame, 2) // two packets back to back on one connection

	sc := bufio.NewScanner(bytes.NewReader(stream))
	sc.Buffer(make([]byte, 0, 4096), wialonretr.DefaultMaxFrame)
	sc.Split(wialonretr.NewFramer(wialonretr.DefaultMaxFrame).SplitFunc())
	for sc.Scan() {
		p, err := wialonretr.Decode(sc.Bytes())
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Printf("packet from %s with %d blocks, reply 0x%02X\n", p.UID, len(p.Blocks), wialonretr.Ack)
	}
	// Output:
	// packet from 353976013445485 with 3 blocks, reply 0x11
	// packet from 353976013445485 with 3 blocks, reply 0x11
}
