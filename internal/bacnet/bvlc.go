package bacnet

import (
	"encoding/binary"
)

// BVLC function codes
const (
	BVLCFuncOriginalBroadcastNPDU = 0x0b
)

// BuildBVLC builds a BVLC header for BACnet/IP with the given payload length and function.
// BVLC header: Type(0x81) Function(1 byte) Length(2 bytes)
func BuildBVLC(function byte, payloadLen int) []byte {
	b := make([]byte, 4)
	b[0] = 0x81
	b[1] = function
	binary.BigEndian.PutUint16(b[2:], uint16(payloadLen+4))
	return b
}
