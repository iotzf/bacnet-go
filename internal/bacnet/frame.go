package bacnet

import (
	"bytes"
)

// BuildWhoIsFrame builds a complete BACnet/IP frame for Who-Is broadcast.
// Frame: BVLC + NPDU + APDU
func BuildWhoIsFrame() []byte {
	npdu := BuildNPDU()
	apdu := BuildWhoIsAPDU()
	payload := append(npdu, apdu...)
	bvlc := BuildBVLC(BVLCFuncOriginalBroadcastNPDU, len(payload))

	var buf bytes.Buffer
	buf.Write(bvlc)
	buf.Write(payload)
	return buf.Bytes()
}
