package bacnet

// NPDU control flags
const (
	NpduControlNetworkLayerMessage  = 0x80
	NpduControlDestinationSpecified = 0x20
	NpduControlSourceSpecified      = 0x08
	NpduControlPriorityNormal       = 0x00 // 0b00 in low bits
)

// BuildNPDU builds a minimal NPDU for APDU-only messages (no routing), normal priority.
// Version is always 0x01 for BACnet.
func BuildNPDU() []byte {
	return []byte{0x01, NpduControlPriorityNormal}
}
