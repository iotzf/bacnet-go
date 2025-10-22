package bacnet

import (
	"encoding/binary"
	"fmt"
)

// ControlServiceResponse represents a control service response from a device
type ControlServiceResponse struct {
	InvokeID     uint8       // 调用ID
	ServiceType  uint8       // 服务类型
	DeviceID     uint32      // 设备ID
	ErrorClass   uint8       // 错误类 (如果有错误)
	ErrorCode    uint8       // 错误代码 (如果有错误)
	ResponseData interface{} // 响应数据 (如果有)
}

// ControlServiceResponseDecoder decodes control service response APDUs
type ControlServiceResponseDecoder struct {
	data []byte
	pos  int
}

// NewControlServiceResponseDecoder creates a new decoder for control service responses
func NewControlServiceResponseDecoder(data []byte) *ControlServiceResponseDecoder {
	return &ControlServiceResponseDecoder{
		data: data,
		pos:  0,
	}
}

// DecodeControlServiceResponse decodes a control service response from APDU data
func (d *ControlServiceResponseDecoder) DecodeControlServiceResponse() (*ControlServiceResponse, error) {
	response := &ControlServiceResponse{}

	if len(d.data) < 3 {
		return nil, fmt.Errorf("insufficient data for control service response")
	}

	// Check APDU type
	apduType := d.data[0]
	if apduType != 0x30 { // Complex ACK
		return nil, fmt.Errorf("invalid control service response APDU type: 0x%02x", apduType)
	}

	// Get invoke ID
	response.InvokeID = d.data[1]
	d.pos = 2

	// Get service choice
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for service choice")
	}
	response.ServiceType = d.data[d.pos]
	d.pos++

	// Decode device ID
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for device ID")
	}
	response.DeviceID = uint32(binary.BigEndian.Uint16(d.data[d.pos+2 : d.pos+4]))
	d.pos += 4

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

	// Decode additional response data based on service type
	switch response.ServiceType {
	case ServiceDeviceCommunicationControl:
		// No additional data for DeviceCommunicationControl
	case ServiceReinitializeDevice:
		// No additional data for ReinitializeDevice
	case ServiceConfirmedTextMessage:
		// Decode message response if present
		if d.pos < len(d.data) {
			response.ResponseData = d.decodeTextMessageResponse()
		}
	}

	return response, nil
}

// decodeTextMessageResponse decodes text message response data
func (d *ControlServiceResponseDecoder) decodeTextMessageResponse() interface{} {
	if d.pos >= len(d.data) {
		return nil
	}

	// Look for message response data
	if d.data[d.pos] == 0x4e { // Character string tag
		d.pos++
		if d.pos >= len(d.data) {
			return nil
		}
		length := int(d.data[d.pos])
		d.pos++
		if d.pos+length > len(d.data) {
			return nil
		}
		message := string(d.data[d.pos : d.pos+length])
		d.pos += length
		return message
	}

	return nil
}

// ParseControlServiceResponse parses a control service response from raw APDU data
func ParseControlServiceResponse(apduData []byte) (*ControlServiceResponse, error) {
	decoder := NewControlServiceResponseDecoder(apduData)
	return decoder.DecodeControlServiceResponse()
}

// String returns a human-readable representation of the control service response
func (c *ControlServiceResponse) String() string {
	result := fmt.Sprintf("Control Service Response:\n")
	result += fmt.Sprintf("  Invoke ID: %d\n", c.InvokeID)
	result += fmt.Sprintf("  Service Type: %d (%s)\n", c.ServiceType, getControlServiceName(c.ServiceType))
	result += fmt.Sprintf("  Device ID: %d\n", c.DeviceID)

	if c.ErrorClass != 0 || c.ErrorCode != 0 {
		result += fmt.Sprintf("  Error Class: %d\n", c.ErrorClass)
		result += fmt.Sprintf("  Error Code: %d\n", c.ErrorCode)
		result += fmt.Sprintf("  Error: %s\n", getErrorMessage(c.ErrorClass, c.ErrorCode))
		result += fmt.Sprintf("  Status: FAILED\n")
	} else {
		result += fmt.Sprintf("  Status: SUCCESS\n")
		if c.ResponseData != nil {
			result += fmt.Sprintf("  Response Data: %v\n", c.ResponseData)
		}
	}

	return result
}

// getControlServiceName returns the name of a control service
func getControlServiceName(serviceType uint8) string {
	switch serviceType {
	case ServiceDeviceCommunicationControl:
		return "DeviceCommunicationControl"
	case ServiceConfirmedPrivateTransfer:
		return "ConfirmedPrivateTransfer"
	case ServiceConfirmedTextMessage:
		return "ConfirmedTextMessage"
	case ServiceReinitializeDevice:
		return "ReinitializeDevice"
	default:
		return fmt.Sprintf("Unknown Service %d", serviceType)
	}
}
