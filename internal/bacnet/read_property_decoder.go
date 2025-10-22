package bacnet

import (
	"encoding/binary"
	"fmt"
)

// ReadPropertyResponse represents a ReadProperty response from a device
type ReadPropertyResponse struct {
	InvokeID      uint8       // 调用ID
	ObjectID      uint32      // 对象ID
	ObjectType    uint16      // 对象类型
	PropertyID    uint32      // 属性ID
	PropertyValue interface{} // 属性值
	ErrorClass    uint8       // 错误类 (如果有错误)
	ErrorCode     uint8       // 错误代码 (如果有错误)
}

// ReadPropertyResponseDecoder decodes ReadProperty response APDUs
type ReadPropertyResponseDecoder struct {
	data []byte
	pos  int
}

// NewReadPropertyResponseDecoder creates a new decoder for ReadProperty responses
func NewReadPropertyResponseDecoder(data []byte) *ReadPropertyResponseDecoder {
	return &ReadPropertyResponseDecoder{
		data: data,
		pos:  0,
	}
}

// DecodeReadPropertyResponse decodes a ReadProperty response from APDU data
func (d *ReadPropertyResponseDecoder) DecodeReadPropertyResponse() (*ReadPropertyResponse, error) {
	response := &ReadPropertyResponse{}

	if len(d.data) < 3 {
		return nil, fmt.Errorf("insufficient data for ReadProperty response")
	}

	// Check APDU type
	apduType := d.data[0]
	if apduType != 0x30 { // Complex ACK
		return nil, fmt.Errorf("invalid ReadProperty response APDU type: 0x%02x", apduType)
	}

	// Get invoke ID
	response.InvokeID = d.data[1]
	d.pos = 2

	// Check service choice
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for service choice")
	}
	serviceChoice := d.data[d.pos]
	if serviceChoice != ServiceReadProperty {
		return nil, fmt.Errorf("invalid service choice: 0x%02x", serviceChoice)
	}
	d.pos++

	// Decode object ID
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for object ID")
	}
	response.ObjectType = binary.BigEndian.Uint16(d.data[d.pos : d.pos+2])
	response.ObjectID = uint32(binary.BigEndian.Uint16(d.data[d.pos+2 : d.pos+4]))
	d.pos += 4

	// Decode property ID
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for property ID")
	}
	response.PropertyID = uint32(d.data[d.pos])
	d.pos++

	// Check if this is an error response
	if d.pos < len(d.data) && d.data[d.pos] == 0x91 { // Error tag
		d.pos++ // Skip error tag
		if d.pos+2 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for error information")
		}
		response.ErrorClass = d.data[d.pos]
		response.ErrorCode = d.data[d.pos+1]
		return response, nil
	}

	// Decode property value
	value, err := d.decodePropertyValue()
	if err != nil {
		return nil, fmt.Errorf("failed to decode property value: %v", err)
	}
	response.PropertyValue = value

	return response, nil
}

// decodePropertyValue decodes different BACnet property value types
func (d *ReadPropertyResponseDecoder) decodePropertyValue() (interface{}, error) {
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for property value")
	}

	// Look for opening tag
	if d.data[d.pos] == 0x4e { // Opening tag
		d.pos++
	}

	// Check if we have a value tag
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for value tag")
	}

	tag := d.data[d.pos]
	d.pos++

	switch tag {
	case 0x21: // Unsigned integer
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for unsigned integer")
		}
		value := binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
		d.pos += 4
		return value, nil

	case 0x22: // Signed integer
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for signed integer")
		}
		value := int32(binary.BigEndian.Uint32(d.data[d.pos : d.pos+4]))
		d.pos += 4
		return value, nil

	case 0x44: // Real (float)
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for real")
		}
		value := binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
		d.pos += 4
		return value, nil

	case 0x91: // Boolean
		if d.pos >= len(d.data) {
			return nil, fmt.Errorf("insufficient data for boolean")
		}
		value := d.data[d.pos] != 0
		d.pos++
		return value, nil

	case 0x4e: // Character string
		if d.pos >= len(d.data) {
			return nil, fmt.Errorf("insufficient data for string length")
		}
		length := int(d.data[d.pos])
		d.pos++
		if d.pos+length > len(d.data) {
			return nil, fmt.Errorf("insufficient data for string")
		}
		value := string(d.data[d.pos : d.pos+length])
		d.pos += length
		return value, nil

	case 0x55: // Enumerated
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for enumerated")
		}
		value := binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
		d.pos += 4
		return value, nil

	case 0x75: // Date
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for date")
		}
		year := d.data[d.pos]
		month := d.data[d.pos+1]
		day := d.data[d.pos+2]
		weekday := d.data[d.pos+3]
		d.pos += 4
		return fmt.Sprintf("%d-%02d-%02d (Weekday: %d)", year, month, day, weekday), nil

	case 0x76: // Time
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for time")
		}
		hour := d.data[d.pos]
		minute := d.data[d.pos+1]
		second := d.data[d.pos+2]
		hundredth := d.data[d.pos+3]
		d.pos += 4
		return fmt.Sprintf("%02d:%02d:%02d.%02d", hour, minute, second, hundredth), nil

	default:
		return nil, fmt.Errorf("unsupported value type: 0x%02x", tag)
	}
}

// ParseReadPropertyResponse parses a ReadProperty response from raw APDU data
func ParseReadPropertyResponse(apduData []byte) (*ReadPropertyResponse, error) {
	decoder := NewReadPropertyResponseDecoder(apduData)
	return decoder.DecodeReadPropertyResponse()
}

// String returns a human-readable representation of the ReadProperty response
func (r *ReadPropertyResponse) String() string {
	result := fmt.Sprintf("ReadProperty Response:\n")
	result += fmt.Sprintf("  Invoke ID: %d\n", r.InvokeID)
	result += fmt.Sprintf("  Object ID: %d (Type: %d)\n", r.ObjectID, r.ObjectType)
	result += fmt.Sprintf("  Property ID: %d\n", r.PropertyID)

	if r.ErrorClass != 0 || r.ErrorCode != 0 {
		result += fmt.Sprintf("  Error Class: %d\n", r.ErrorClass)
		result += fmt.Sprintf("  Error Code: %d\n", r.ErrorCode)
		result += fmt.Sprintf("  Error: %s\n", getErrorMessage(r.ErrorClass, r.ErrorCode))
	} else {
		result += fmt.Sprintf("  Property Value: %v\n", r.PropertyValue)
		result += fmt.Sprintf("  Value Type: %T\n", r.PropertyValue)
	}

	return result
}

// getErrorMessage returns a human-readable error message
func getErrorMessage(errorClass, errorCode uint8) string {
	switch errorClass {
	case 0:
		return "No Error"
	case 1:
		return "Device Error"
	case 2:
		return "Object Error"
	case 3:
		return "Property Error"
	case 4:
		return "Resource Error"
	case 5:
		return "Security Error"
	case 6:
		return "Communication Error"
	case 7:
		return "Configuration Error"
	default:
		return fmt.Sprintf("Unknown Error Class %d, Code %d", errorClass, errorCode)
	}
}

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
	default:
		return fmt.Sprintf("Object Type %d", objectType)
	}
}
