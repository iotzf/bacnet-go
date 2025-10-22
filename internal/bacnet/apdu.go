package bacnet

// APDU PDU Types
const (
	ApduTypeUnconfirmedReq = 0x10
)

// Unconfirmed service choice
const (
	UnconfirmedWhoIs = 0x08
)

// BuildWhoIsAPDU builds an Unconfirmed-Request APDU for Who-Is without limits.
// APDU: PDUType(1 byte) + ServiceChoice(1 byte)
func BuildWhoIsAPDU() []byte {
	return []byte{ApduTypeUnconfirmedReq, UnconfirmedWhoIs}
}
