package bacnet

import (
	"encoding/binary"
	"fmt"
)

// Object Access Service Choices
const (
	ServiceReadProperty  = 0x0c
	ServiceWriteProperty = 0x0f
)

// Property IDs
const (
	PropObjectName                 = 77
	PropObjectType                 = 75
	PropPresentValue               = 85
	PropDescription                = 28
	PropDeviceType                 = 74
	PropFirmwareRevision           = 44
	PropApplicationSoftwareVersion = 12
	PropVendorName                 = 121
	PropVendorIdentifier           = 120
	PropModelName                  = 70
	PropObjectList                 = 76
	PropUnits                      = 117
	PropStatusFlags                = 111
	PropReliability                = 103
	PropFileSize                   = 140
	PropFileAccessMethod           = 72
)

// Object Types
const (
	ObjectTypeDevice       = 8
	ObjectTypeAnalogInput  = 0
	ObjectTypeAnalogOutput = 1
	ObjectTypeBinaryInput  = 3
	ObjectTypeBinaryOutput = 4
	ObjectTypeFile         = 10
)

// GetPropertyName returns the name of a property ID
func GetPropertyName(propertyID uint32) string {
	switch propertyID {
	case PropObjectName:
		return "Object Name"
	case PropObjectType:
		return "Object Type"
	case PropPresentValue:
		return "Present Value"
	case PropDescription:
		return "Description"
	case PropDeviceType:
		return "Device Type"
	case PropFirmwareRevision:
		return "Firmware Revision"
	case PropApplicationSoftwareVersion:
		return "Application Software Version"
	case PropVendorName:
		return "Vendor Name"
	case PropVendorIdentifier:
		return "Vendor Identifier"
	case PropModelName:
		return "Model Name"
	case PropObjectList:
		return "Object List"
	case PropUnits:
		return "Units"
	case PropStatusFlags:
		return "Status Flags"
	case PropReliability:
		return "Reliability"
	case PropFileSize:
		return "File Size"
	case PropFileAccessMethod:
		return "File Access Method"
	default:
		return fmt.Sprintf("Property %d", propertyID)
	}
}

// GetObjectTypeName returns the name of an object type
func GetObjectTypeName(objectType uint16) string {
	switch objectType {
	case ObjectTypeDevice:
		return "Device"
	case ObjectTypeAnalogInput:
		return "Analog Input"
	case ObjectTypeAnalogOutput:
		return "Analog Output"
	case ObjectTypeBinaryInput:
		return "Binary Input"
	case ObjectTypeBinaryOutput:
		return "Binary Output"
	case ObjectTypeFile:
		return "File"
	default:
		return fmt.Sprintf("Object Type %d", objectType)
	}
}

// BuildReadPropertyAPDU builds a ReadProperty request APDU
func BuildReadPropertyAPDU(objectID uint32, objectType uint16, propertyID uint32) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + ObjectID(4) + PropertyID(1)
	apdu := make([]byte, 8)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceReadProperty

	// Object ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], objectType)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(objectID))

	// Property ID
	apdu[7] = byte(propertyID)

	return apdu
}

// BuildWritePropertyAPDU builds a WriteProperty request APDU
func BuildWritePropertyAPDU(objectID uint32, objectType uint16, propertyID uint32, value interface{}) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + ObjectID(4) + PropertyID(1) + Value
	apdu := make([]byte, 8)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceWriteProperty

	// Object ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], objectType)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(objectID))

	// Property ID
	apdu[7] = byte(propertyID)

	// Add value based on type
	valueBytes := encodePropertyValue(value)
	apdu = append(apdu, valueBytes...)

	return apdu
}

// encodePropertyValue encodes different property value types
func encodePropertyValue(value interface{}) []byte {
	switch v := value.(type) {
	case string:
		// String: Opening tag(1) + Length(1) + String + Closing tag(1)
		result := make([]byte, 3+len(v))
		result[0] = 0x4e // Opening tag for character string
		result[1] = byte(len(v))
		copy(result[2:2+len(v)], v)
		result[2+len(v)] = 0x4f // Closing tag
		return result
	case float32:
		// Real: Opening tag(1) + Value(4)
		result := make([]byte, 5)
		result[0] = 0x44 // Opening tag for real
		binary.BigEndian.PutUint32(result[1:], uint32(v))
		return result
	case uint32:
		// Unsigned: Opening tag(1) + Value(4)
		result := make([]byte, 5)
		result[0] = 0x21 // Opening tag for unsigned
		binary.BigEndian.PutUint32(result[1:], v)
		return result
	case bool:
		// Boolean: Opening tag(1) + Value(1)
		result := make([]byte, 2)
		result[0] = 0x91 // Opening tag for boolean
		if v {
			result[1] = 0x01
		} else {
			result[1] = 0x00
		}
		return result
	default:
		// Default to unsigned integer
		return encodePropertyValue(uint32(0))
	}
}
