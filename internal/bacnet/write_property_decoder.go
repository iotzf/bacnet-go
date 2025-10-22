package bacnet

import (
	"encoding/binary"
	"fmt"
)

// WritePropertyResponse represents a WriteProperty response from a device
type WritePropertyResponse struct {
	InvokeID   uint8  // 调用ID
	ObjectID   uint32 // 对象ID
	ObjectType uint16 // 对象类型
	PropertyID uint32 // 属性ID
	ErrorClass uint8  // 错误类 (如果有错误)
	ErrorCode  uint8  // 错误代码 (如果有错误)
}

// WritePropertyResponseDecoder decodes WriteProperty response APDUs
type WritePropertyResponseDecoder struct {
	data []byte
	pos  int
}

// NewWritePropertyResponseDecoder creates a new decoder for WriteProperty responses
func NewWritePropertyResponseDecoder(data []byte) *WritePropertyResponseDecoder {
	return &WritePropertyResponseDecoder{
		data: data,
		pos:  0,
	}
}

// DecodeWritePropertyResponse decodes a WriteProperty response from APDU data
func (d *WritePropertyResponseDecoder) DecodeWritePropertyResponse() (*WritePropertyResponse, error) {
	response := &WritePropertyResponse{}

	if len(d.data) < 3 {
		return nil, fmt.Errorf("insufficient data for WriteProperty response")
	}

	// Check APDU type
	apduType := d.data[0]
	if apduType != 0x30 { // Complex ACK
		return nil, fmt.Errorf("invalid WriteProperty response APDU type: 0x%02x", apduType)
	}

	// Get invoke ID
	response.InvokeID = d.data[1]
	d.pos = 2

	// Check service choice
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for service choice")
	}
	serviceChoice := d.data[d.pos]
	if serviceChoice != ServiceWriteProperty {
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
	}

	return response, nil
}

// ParseWritePropertyResponse parses a WriteProperty response from raw APDU data
func ParseWritePropertyResponse(apduData []byte) (*WritePropertyResponse, error) {
	decoder := NewWritePropertyResponseDecoder(apduData)
	return decoder.DecodeWritePropertyResponse()
}

// String returns a human-readable representation of the WriteProperty response
func (w *WritePropertyResponse) String() string {
	result := fmt.Sprintf("WriteProperty Response:\n")
	result += fmt.Sprintf("  Invoke ID: %d\n", w.InvokeID)
	result += fmt.Sprintf("  Object ID: %d (Type: %s)\n", w.ObjectID, GetObjectTypeName(w.ObjectType))
	result += fmt.Sprintf("  Property ID: %d (%s)\n", w.PropertyID, GetPropertyName(w.PropertyID))

	if w.ErrorClass != 0 || w.ErrorCode != 0 {
		result += fmt.Sprintf("  Error Class: %d\n", w.ErrorClass)
		result += fmt.Sprintf("  Error Code: %d\n", w.ErrorCode)
		result += fmt.Sprintf("  Error: %s\n", getErrorMessage(w.ErrorClass, w.ErrorCode))
		result += fmt.Sprintf("  Status: FAILED\n")
	} else {
		result += fmt.Sprintf("  Status: SUCCESS\n")
	}

	return result
}
