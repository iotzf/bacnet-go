package bacnet

import (
	"encoding/binary"
)

// Control Service Choices
const (
	ServiceDeviceCommunicationControl = 0x11
	ServiceConfirmedPrivateTransfer   = 0x12
	ServiceConfirmedTextMessage       = 0x13
	ServiceReinitializeDevice         = 0x14
)

// Device Communication Control Enable/Disable
const (
	DeviceCommEnable            = 0
	DeviceCommDisable           = 1
	DeviceCommDisableInitiation = 2
)

// Device Communication Control Duration
const (
	DurationInfinite = 0xffff
)

// BuildDeviceCommunicationControlAPDU builds a DeviceCommunicationControl request APDU
func BuildDeviceCommunicationControlAPDU(deviceID uint32, enable bool, duration uint16) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + Enable(1) + Duration(2)
	apdu := make([]byte, 9)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceDeviceCommunicationControl

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Enable/Disable
	if enable {
		apdu[7] = DeviceCommEnable
	} else {
		apdu[7] = DeviceCommDisable
	}

	// Duration
	binary.BigEndian.PutUint16(apdu[8:10], duration)

	return apdu
}

// BuildReinitializeDeviceAPDU builds a ReinitializeDevice request APDU
func BuildReinitializeDeviceAPDU(deviceID uint32, reinitType uint8, password string) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + ReinitType(1) + Password
	apdu := make([]byte, 8)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceReinitializeDevice

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Reinitialize type
	apdu[7] = reinitType

	// Add password if provided
	if password != "" {
		passwordBytes := encodePropertyValue(password)
		apdu = append(apdu, passwordBytes...)
	}

	return apdu
}

// Reinitialize Types
const (
	ReinitColdStart          = 0
	ReinitWarmStart          = 1
	ReinitWarmStartWithState = 2
	ReinitColdStartWithState = 3
)

// BuildConfirmedTextMessageAPDU builds a ConfirmedTextMessage request APDU
func BuildConfirmedTextMessageAPDU(deviceID uint32, messageClass uint8, messagePriority uint8, message string) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + MessageClass(1) + MessagePriority(1) + Message
	apdu := make([]byte, 8)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceConfirmedTextMessage

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Message class and priority
	apdu[7] = messageClass
	apdu[8] = messagePriority

	// Add message
	messageBytes := encodePropertyValue(message)
	apdu = append(apdu, messageBytes...)

	return apdu
}

// Message Classes
const (
	MessageClassNone         = 0
	MessageClassNumeric      = 1
	MessageClassAlphanumeric = 2
	MessageClassBitPattern   = 3
	MessageClassAcknowledge  = 4
)

// Message Priorities
const (
	MessagePriorityNormal   = 0
	MessagePriorityUrgent   = 1
	MessagePriorityCritical = 2
)
